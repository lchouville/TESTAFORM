package api_test

// Integration tests: they run the real router against a MySQL 8 loaded with
// database/schema.sql, seed.sql and demo.sql. They are skipped unless
// TEST_DB_HOST is set; use backend/run-tests.sh (or `docker compose` style
// run, see documents/dev/recettes.html) to start a throwaway database.

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/lchouville/testaform/backend/internal/api"
	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/db"
	"github.com/lchouville/testaform/backend/internal/scoring"
)

const (
	origin   = "http://front.test"
	password = "Main2026" // demo.sql accounts

	admin      = "marc.lefebvre@ligue.example"
	delegate   = "sophie.martin@acrouen.example" // AC Rouen
	delegate2  = "julien.roux@college-moulin.example"
	accountant = "claire.petit@ligue.example"
)

var (
	conn   *sql.DB
	router http.Handler
)

func TestMain(m *testing.M) {
	if os.Getenv("TEST_DB_HOST") == "" {
		fmt.Println("TEST_DB_HOST not set: skipping API integration tests")
		os.Exit(0)
	}
	// db.Connect reads DB_*; map the TEST_DB_* variables onto them.
	for _, k := range []string{"HOST", "PORT", "USER", "PASSWORD", "NAME"} {
		os.Setenv("DB_"+k, os.Getenv("TEST_DB_"+k))
	}
	var err error
	if conn, err = db.Connect(); err != nil {
		fmt.Println("cannot connect to the test database:", err)
		os.Exit(1)
	}
	router = api.NewHandler(conn, origin, auth.CookieOptions{Secure: false})
	code := m.Run()
	conn.Close()
	os.Exit(code)
}

// client sends requests as one user (or anonymously when logged out).
type client struct {
	t      *testing.T
	cookie *http.Cookie
}

func anonymous(t *testing.T) *client { return &client{t: t} }

func login(t *testing.T, email string) *client {
	t.Helper()
	c := anonymous(t)
	rec := c.send("POST", "/api/login", map[string]string{"email": email, "password": password})
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s: %d %s", email, rec.Code, rec.Body)
	}
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == auth.SessionCookie {
			c.cookie = ck
		}
	}
	if c.cookie == nil {
		t.Fatalf("login %s: no session cookie", email)
	}
	return c
}

func (c *client) send(method, path string, body any) *httptest.ResponseRecorder {
	c.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if raw, ok := body.(string); ok {
			buf.WriteString(raw)
		} else if err := json.NewEncoder(&buf).Encode(body); err != nil {
			c.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// expect sends a request and fails unless the status matches.
func (c *client) expect(want int, method, path string, body any) *httptest.ResponseRecorder {
	c.t.Helper()
	rec := c.send(method, path, body)
	if rec.Code != want {
		c.t.Fatalf("%s %s: status %d, want %d (%s)", method, path, rec.Code, want, strings.TrimSpace(rec.Body.String()))
	}
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
	return v
}

func errorOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	return decode[map[string]string](t, rec)["error"]
}

type row = map[string]any

// idByName finds the id of the item called name in a list endpoint.
func idByName(t *testing.T, c *client, path, name string) string {
	t.Helper()
	for _, r := range decode[[]row](t, c.expect(200, "GET", path, nil)) {
		if r["name"] == name {
			return r["id"].(string)
		}
	}
	t.Fatalf("%s: no item named %q", path, name)
	return ""
}

func sessionBody(name string) row {
	return row{"name": name, "date": "2026-12-01", "location": "Stade test", "category": "group", "status": "draft"}
}

// ---------------------------------------------------------------- auth

func TestLoginAndSessionLifecycle(t *testing.T) {
	c := login(t, admin)

	me := decode[row](t, c.expect(200, "GET", "/api/me", nil))
	if me["email"] != admin || me["role"] != "league_admin" {
		t.Errorf("me = %v", me)
	}
	if _, leaked := me["password_hash"]; leaked {
		t.Error("/api/me must not expose the password hash")
	}

	c.expect(204, "POST", "/api/logout", nil)
	// The revoked token must not work any more.
	c.expect(401, "GET", "/api/me", nil)
}

func TestLoginRejections(t *testing.T) {
	a := anonymous(t)
	cases := map[string]struct {
		body any
		want int
	}{
		"wrong password":  {row{"email": admin, "password": "nope"}, 401},
		"unknown account": {row{"email": "ghost@ligue.example", "password": password}, 401},
		"empty password":  {row{"email": admin, "password": ""}, 400},
		"bad email":       {row{"email": "not-an-email", "password": password}, 400},
		"malformed json":  {`{"email":`, 400},
	}
	for name, c := range cases {
		if rec := a.send("POST", "/api/login", c.body); rec.Code != c.want {
			t.Errorf("%s: status %d, want %d", name, rec.Code, c.want)
		}
	}
}

func TestLoginIsCaseAndSpaceInsensitiveOnEmail(t *testing.T) {
	rec := anonymous(t).send("POST", "/api/login", row{"email": "  " + strings.ToUpper(admin) + " ", "password": password})
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestSessionCookieIsHardened(t *testing.T) {
	rec := anonymous(t).send("POST", "/api/login", row{"email": admin, "password": password})
	ck := rec.Result().Cookies()[0]
	if !ck.HttpOnly || ck.SameSite != http.SameSiteStrictMode {
		t.Errorf("cookie flags: %+v", ck)
	}
}

func TestUnauthenticatedRequestsAreRejected(t *testing.T) {
	a := anonymous(t)
	for _, p := range []string{"/api/me", "/api/dashboard", "/api/sessions", "/api/participants", "/api/tests", "/api/settings"} {
		a.expect(401, "GET", p, nil)
	}
}

func TestStateChangingRequestsRequireJSON(t *testing.T) {
	c := login(t, admin)
	req := httptest.NewRequest("POST", "/api/sessions", strings.NewReader("name=x"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(c.cookie)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("status %d, want 415", rec.Code)
	}
}

func TestSecurityHeadersOnAPI(t *testing.T) {
	rec := anonymous(t).send("GET", "/api/me", nil)
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("missing security headers")
	}
}

// --------------------------------------------------------------- roles

func TestRoleMatrix(t *testing.T) {
	clients := map[string]*client{
		"admin": login(t, admin), "delegate": login(t, delegate), "accountant": login(t, accountant),
	}
	// GET routes: expected status per role.
	gets := []struct {
		path                        string
		admin, delegate, accountant int
	}{
		{"/api/dashboard", 200, 200, 403},
		{"/api/sessions", 200, 200, 200},
		{"/api/participants", 200, 200, 200},
		{"/api/groups", 200, 200, 200},
		{"/api/tests", 200, 200, 403},
		{"/api/organizations", 200, 403, 403},
		{"/api/qualities", 200, 403, 403},
		{"/api/grid-options", 200, 403, 403},
		{"/api/settings", 200, 200, 200},
		{"/api/contact-messages", 200, 403, 403},
	}
	for _, g := range gets {
		clients["admin"].expect(g.admin, "GET", g.path, nil)
		clients["delegate"].expect(g.delegate, "GET", g.path, nil)
		clients["accountant"].expect(g.accountant, "GET", g.path, nil)
	}

	// Writes the accountant can never do, and the ones reserved to the admin.
	clients["accountant"].expect(403, "POST", "/api/sessions", sessionBody("x"))
	clients["accountant"].expect(403, "POST", "/api/participants", row{})
	clients["delegate"].expect(403, "POST", "/api/tests", row{})
	clients["delegate"].expect(403, "PUT", "/api/settings", row{})
	clients["delegate"].expect(403, "DELETE", "/api/tests/whatever", nil)
}

// ------------------------------------------------------------ sessions

func TestSessionValidation(t *testing.T) {
	c := login(t, admin)
	org := idByName(t, c, "/api/organizations", "AC Rouen")

	bad := map[string]func(row){
		"empty name":        func(b row) { b["name"] = "  " },
		"long name":         func(b row) { b["name"] = strings.Repeat("a", 151) },
		"bad date":          func(b row) { b["date"] = "01/12/2026" },
		"year out of range": func(b row) { b["date"] = "1999-01-01" },
		"bad category":      func(b row) { b["category"] = "party" },
		"bad status":        func(b row) { b["status"] = "archived" },
		"unknown org":       func(b row) { b["organization_id"] = "does-not-exist" },
	}
	for name, mutate := range bad {
		b := sessionBody("Valid")
		b["organization_id"] = org
		mutate(b)
		if rec := c.send("POST", "/api/sessions", b); rec.Code != 400 {
			t.Errorf("%s: status %d, want 400", name, rec.Code)
		}
	}

	b := sessionBody("Valid")
	b["organization_id"] = org
	b["extra"] = "unknown field"
	c.expect(400, "POST", "/api/sessions", b)
}

func TestSessionCRUDAsAdmin(t *testing.T) {
	c := login(t, admin)
	org := idByName(t, c, "/api/organizations", "AC Rouen")

	b := sessionBody("  Session de test API  ")
	b["organization_id"] = org
	id := decode[map[string]string](t, c.expect(201, "POST", "/api/sessions", b))["id"]

	got := decode[row](t, c.expect(200, "GET", "/api/sessions/"+id, nil))
	if got["name"] != "Session de test API" || got["organization_id"] != org || got["date"] != "2026-12-01" {
		t.Errorf("created session = %v", got)
	}

	b["name"], b["status"] = "Renommée", "in_progress"
	c.expect(200, "PUT", "/api/sessions/"+id, b)
	got = decode[row](t, c.expect(200, "GET", "/api/sessions/"+id, nil))
	if got["name"] != "Renommée" || got["status"] != "in_progress" {
		t.Errorf("updated session = %v", got)
	}

	c.expect(204, "DELETE", "/api/sessions/"+id, nil)
	c.expect(404, "GET", "/api/sessions/"+id, nil)
	c.expect(404, "DELETE", "/api/sessions/"+id, nil)
}

func TestDelegateSessionsStayInTheirStructure(t *testing.T) {
	d := login(t, delegate)   // AC Rouen
	d2 := login(t, delegate2) // Collège Jean Moulin
	a := login(t, admin)

	// The organization sent by a delegate is ignored: it is always theirs.
	otherOrg := idByName(t, a, "/api/organizations", "Collège Jean Moulin")
	b := sessionBody("Session déléguée")
	b["organization_id"] = otherOrg
	id := decode[map[string]string](t, d.expect(201, "POST", "/api/sessions", b))["id"]
	defer a.send("DELETE", "/api/sessions/"+id, nil)

	mine := decode[row](t, d.expect(200, "GET", "/api/sessions/"+id, nil))
	if mine["organization_id"] == otherOrg {
		t.Error("delegate was able to create a session in another structure")
	}

	// The other structure's delegate sees neither read nor write access.
	d2.expect(404, "GET", "/api/sessions/"+id, nil)
	d2.expect(404, "PUT", "/api/sessions/"+id, b)
	d2.expect(404, "DELETE", "/api/sessions/"+id, nil)
	for _, s := range decode[[]row](t, d2.expect(200, "GET", "/api/sessions", nil)) {
		if s["id"] == id {
			t.Error("session leaked into another structure's list")
		}
	}
}

func TestSessionWithResultsCannotBeDeleted(t *testing.T) {
	a := login(t, admin)
	id := idByName(t, a, "/api/sessions", "Détection U14") // closed, has results in demo.sql
	rec := a.expect(409, "DELETE", "/api/sessions/"+id, nil)
	if errorOf(t, rec) == "" {
		t.Error("expected an explanatory error message")
	}
	a.expect(200, "GET", "/api/sessions/"+id, nil)
}

// A finished session is read-only: the session itself and its participants
// cannot be edited or deleted any more (results, groups and imports are
// already refused, see the tests above).
func TestClosedSessionIsReadOnly(t *testing.T) {
	a := login(t, admin)
	org := idByName(t, a, "/api/organizations", "AC Rouen")
	closed := idByName(t, a, "/api/sessions", "Détection U14")

	b := sessionBody("Renommée")
	b["organization_id"] = org
	rec := a.expect(409, "PUT", "/api/sessions/"+closed, b)
	if errorOf(t, rec) != "Cette session est terminée : elle n'est plus modifiable" {
		t.Errorf("error = %q", errorOf(t, rec))
	}

	var pid string
	for _, p := range decode[[]row](t, a.expect(200, "GET", "/api/participants", nil)) {
		if p["last_name"] == "Bertrand" {
			pid = p["id"].(string)
		}
	}
	if pid == "" {
		t.Fatal("demo participant not found")
	}
	a.expect(409, "PUT", "/api/participants/"+pid, participantBody(closed))
	a.expect(409, "DELETE", "/api/participants/"+pid, nil)
	a.expect(200, "GET", "/api/participants/"+pid, nil)

	// Closing a session is still possible; it is locked afterwards.
	id := decode[map[string]string](t, a.expect(201, "POST", "/api/sessions", func() row { n := sessionBody("A clore"); n["organization_id"] = org; return n }()))["id"]
	b["status"] = "closed"
	a.expect(200, "PUT", "/api/sessions/"+id, b)
	a.expect(409, "PUT", "/api/sessions/"+id, b)
}

// -------------------------------------------------------- participants

func participantBody(sessionID string) row {
	return row{"session_id": sessionID, "first_name": "Ada", "last_name": "Test", "birth_date": "2010-05-04",
		"sex": "F", "height_cm": 150.0, "weight_kg": 40.0, "email": "ada@test.example"}
}

func TestParticipantValidation(t *testing.T) {
	a := login(t, admin)
	session := idByName(t, a, "/api/sessions", "Bilan de rentrée") // draft

	bad := map[string]func(row){
		"no session":      func(b row) { b["session_id"] = "" },
		"no first name":   func(b row) { b["first_name"] = " " },
		"future birth":    func(b row) { b["birth_date"] = "2999-01-01" },
		"bad birth":       func(b row) { b["birth_date"] = "nope" },
		"bad sex":         func(b row) { b["sex"] = "X" },
		"height too low":  func(b row) { b["height_cm"] = 10.0 },
		"weight too high": func(b row) { b["weight_kg"] = 500.0 },
		"bad email":       func(b row) { b["email"] = "no-at-sign" },
		"unknown session": func(b row) { b["session_id"] = "does-not-exist" },
	}
	for name, mutate := range bad {
		b := participantBody(session)
		mutate(b)
		if rec := a.send("POST", "/api/participants", b); rec.Code != 400 {
			t.Errorf("%s: status %d, want 400", name, rec.Code)
		}
	}
}

func TestParticipantCRUD(t *testing.T) {
	a := login(t, admin)
	session := idByName(t, a, "/api/sessions", "Bilan de rentrée")

	id := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", participantBody(session)))["id"]

	got := decode[row](t, a.expect(200, "GET", "/api/participants/"+id, nil))
	if got["first_name"] != "Ada" || got["sex"] != "F" {
		t.Errorf("participant = %v", got)
	}

	b := participantBody(session)
	b["first_name"] = "Grace"
	a.expect(200, "PUT", "/api/participants/"+id, b)
	if got := decode[row](t, a.expect(200, "GET", "/api/participants/"+id, nil)); got["first_name"] != "Grace" {
		t.Errorf("after update: %v", got)
	}

	a.expect(204, "DELETE", "/api/participants/"+id, nil)
	a.expect(404, "GET", "/api/participants/"+id, nil)
}

func TestNoParticipantInClosedSession(t *testing.T) {
	a := login(t, admin)
	closed := idByName(t, a, "/api/sessions", "Détection U14")
	rec := a.expect(400, "POST", "/api/participants", participantBody(closed))
	if errorOf(t, rec) != "Cette session est terminée" {
		t.Errorf("error = %q", errorOf(t, rec))
	}
}

func TestDelegateCannotTouchOtherStructureParticipants(t *testing.T) {
	a := login(t, admin)
	d := login(t, delegate) // AC Rouen
	moulin := idByName(t, a, "/api/sessions", "Classe de 5e B")

	d.expect(400, "POST", "/api/participants", participantBody(moulin)) // session invisible to them

	id := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", participantBody(moulin)))["id"]
	defer a.send("DELETE", "/api/participants/"+id, nil)
	d.expect(404, "GET", "/api/participants/"+id, nil)
	d.expect(404, "PUT", "/api/participants/"+id, participantBody(moulin))
	d.expect(404, "DELETE", "/api/participants/"+id, nil)
}

// --------------------------------------------------------------- tests

func testBody(name, quality string) row {
	return row{"name": name, "quality_id": quality, "unit": "sec", "direction": "lower_is_better"}
}

func TestTestCatalogCRUD(t *testing.T) {
	a := login(t, admin)
	quality := decode[[]row](t, a.expect(200, "GET", "/api/qualities", nil))[0]["id"].(string)

	if len(decode[[]row](t, a.expect(200, "GET", "/api/tests", nil))) == 0 {
		t.Error("the seeded catalog should not be empty")
	}

	bad := map[string]func(row){
		"no name":         func(b row) { b["name"] = "" },
		"bad unit":        func(b row) { b["unit"] = "parsec" },
		"bad direction":   func(b row) { b["direction"] = "sideways" },
		"bad video url":   func(b row) { b["video_url"] = "ftp://x" },
		"no quality":      func(b row) { b["quality_id"] = "" },
		"unknown quality": func(b row) { b["quality_id"] = "does-not-exist" },
	}
	for name, mutate := range bad {
		b := testBody("Test API", quality)
		mutate(b)
		if rec := a.send("POST", "/api/tests", b); rec.Code != 400 {
			t.Errorf("%s: status %d, want 400", name, rec.Code)
		}
	}

	id := decode[map[string]string](t, a.expect(201, "POST", "/api/tests", testBody("Test API", quality)))["id"]
	got := decode[row](t, a.expect(200, "GET", "/api/tests/"+id, nil))
	if got["name"] != "Test API" || got["direction"] != "lower_is_better" {
		t.Errorf("test = %v", got)
	}

	b := testBody("Test API v2", quality)
	b["video_url"] = "https://example.org/v.mp4"
	a.expect(200, "PUT", "/api/tests/"+id, b)
	a.expect(204, "DELETE", "/api/tests/"+id, nil)
	a.expect(404, "GET", "/api/tests/"+id, nil)
}

func TestTestWithResultsCannotBeDeleted(t *testing.T) {
	a := login(t, admin)
	id := idByName(t, a, "/api/tests", "Course navette") // has results in demo.sql
	a.expect(409, "DELETE", "/api/tests/"+id, nil)
}

func TestScoringGrids(t *testing.T) {
	a := login(t, admin)
	quality := decode[[]row](t, a.expect(200, "GET", "/api/qualities", nil))[0]["id"].(string)
	opts := decode[struct {
		Levels   []row    `json:"levels"`
		AgeBands []string `json:"age_bands"`
	}](t, a.expect(200, "GET", "/api/grid-options", nil))
	if len(opts.Levels) != 4 || len(opts.AgeBands) != 5 {
		t.Fatalf("grid options: %d levels, %d age bands", len(opts.Levels), len(opts.AgeBands))
	}

	testID := decode[map[string]string](t, a.expect(201, "POST", "/api/tests", testBody("Test barème", quality)))["id"]
	defer a.send("DELETE", "/api/tests/"+testID, nil)

	grid := row{"sex": "F", "age_band": "11-18", "level_id": opts.Levels[0]["id"], "threshold": 12.5}
	id := decode[map[string]string](t, a.expect(201, "POST", "/api/tests/"+testID+"/grids", grid))["id"]

	// Same sex + age band + level: refused.
	a.expect(409, "POST", "/api/tests/"+testID+"/grids", grid)

	// The comparator follows the test's direction (lower_is_better -> <=).
	detail := decode[struct{ Grids []row }](t, a.expect(200, "GET", "/api/tests/"+testID, nil))
	if len(detail.Grids) != 1 || detail.Grids[0]["comparator"] != "<=" || detail.Grids[0]["threshold"] != 12.5 {
		t.Errorf("grids = %v", detail.Grids)
	}

	for name, mutate := range map[string]func(row){
		"bad sex":       func(g row) { g["sex"] = "Z" },
		"negative":      func(g row) { g["threshold"] = -1.0 },
		"unknown level": func(g row) { g["level_id"] = "does-not-exist" },
		"unknown band":  func(g row) { g["age_band"] = "0-1" },
	} {
		g := row{"sex": "M", "age_band": "19-39", "level_id": opts.Levels[1]["id"], "threshold": 1.0}
		mutate(g)
		if rec := a.send("POST", "/api/tests/"+testID+"/grids", g); rec.Code != 400 {
			t.Errorf("%s: status %d, want 400", name, rec.Code)
		}
	}

	grid["threshold"] = 13.0
	a.expect(200, "PUT", "/api/grids/"+id, grid)
	a.expect(204, "DELETE", "/api/grids/"+id, nil)
	a.expect(404, "DELETE", "/api/grids/"+id, nil)
}

// ----------------------------------------------------------- dashboard

func TestDashboardIsScopedToTheDelegate(t *testing.T) {
	a := decode[row](t, login(t, admin).expect(200, "GET", "/api/dashboard", nil))
	d := decode[row](t, login(t, delegate).expect(200, "GET", "/api/dashboard", nil))
	if len(a) == 0 || len(d) == 0 {
		t.Fatalf("empty dashboards: %v / %v", a, d)
	}
}

// -------------------------------------------------------------- groups

// newGroup creates a group in the structure org and returns its id.
func newGroup(t *testing.T, c *client, org, name string) string {
	t.Helper()
	return decode[map[string]string](t, c.expect(201, "POST", "/api/groups", row{"name": name, "organization_id": org}))["id"]
}

func TestGroupCRUDAndParticipantAssignment(t *testing.T) {
	a := login(t, admin)
	org := idByName(t, a, "/api/organizations", "AC Rouen")

	for name, body := range map[string]any{
		"empty name": row{"name": "  ", "organization_id": org},
		"long name":  row{"name": strings.Repeat("a", 101), "organization_id": org},
		"unknown":    row{"name": "x", "organization_id": org, "color": "red"},
		"no org":     row{"name": "x"},
	} {
		if rec := a.send("POST", "/api/groups", body); rec.Code != 400 {
			t.Errorf("%s: status %d, want 400", name, rec.Code)
		}
	}

	gid := newGroup(t, a, org, " 5e B ")
	a.expect(409, "POST", "/api/groups", row{"name": "5e b", "organization_id": org}) // same name, any case

	b := participantBody("")
	b["organization_id"], b["group_id"] = org, gid
	pid := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", b))["id"]
	defer a.send("DELETE", "/api/participants/"+pid, nil)

	if got := decode[row](t, a.expect(200, "GET", "/api/participants/"+pid, nil)); got["group_id"] != gid {
		t.Errorf("participant group_id = %v, want %s", got["group_id"], gid)
	}
	var found row
	for _, g := range decode[[]row](t, a.expect(200, "GET", "/api/groups", nil)) {
		if g["id"] == gid {
			found = g
		}
	}
	if found["name"] != "5e B" || found["participants"] != 1.0 || found["organization"] != "AC Rouen" || found["sessions"] != 0.0 {
		t.Errorf("group row = %v", found)
	}
	for _, p := range decode[[]row](t, a.expect(200, "GET", "/api/participants", nil)) {
		if p["id"] == pid && p["group"] != "5e B" {
			t.Errorf("participant list group = %v", p["group"])
		}
	}

	// Rename, then delete: the participant stays, without a group.
	a.expect(200, "PUT", "/api/groups/"+gid, row{"name": "5e C"})
	a.expect(204, "DELETE", "/api/groups/"+gid, nil)
	if got := decode[row](t, a.expect(200, "GET", "/api/participants/"+pid, nil)); got["group_id"] != "" {
		t.Errorf("group_id after deletion = %v, want empty", got["group_id"])
	}
	a.expect(404, "DELETE", "/api/groups/"+gid, nil)
}

func TestParticipantGroupMustBelongToItsStructure(t *testing.T) {
	a := login(t, admin)
	rouen := idByName(t, a, "/api/organizations", "AC Rouen")
	college := idByName(t, a, "/api/organizations", "Collège Jean Moulin")
	gid := newGroup(t, a, college, "Autre structure")
	defer a.send("DELETE", "/api/groups/"+gid, nil)

	b := participantBody("")
	b["organization_id"], b["group_id"] = rouen, gid
	a.expect(400, "POST", "/api/participants", b)
	b["group_id"] = "does-not-exist"
	a.expect(400, "POST", "/api/participants", b)
}

func TestGroupsAreScoped(t *testing.T) {
	a := login(t, admin)
	d := login(t, delegate)
	d2 := login(t, delegate2) // Collège Jean Moulin
	rouen := idByName(t, a, "/api/organizations", "AC Rouen")

	gid := newGroup(t, a, rouen, "Privé")
	defer a.send("DELETE", "/api/groups/"+gid, nil)

	has := func(c *client) bool {
		for _, r := range decode[[]row](t, c.expect(200, "GET", "/api/groups", nil)) {
			if r["id"] == gid {
				return true
			}
		}
		return false
	}
	if !has(a) || !has(d) {
		t.Error("the admin and the delegate of AC Rouen must see the group")
	}
	if has(d2) {
		t.Error("a group leaked into another structure's list")
	}
	d2.expect(404, "PUT", "/api/groups/"+gid, row{"name": "Intrus"})
	d2.expect(404, "DELETE", "/api/groups/"+gid, nil)
	d2.expect(404, "GET", "/api/groups/"+gid+"/members", nil)
	// A delegate always creates in their own structure.
	own := decode[map[string]string](t, d2.expect(201, "POST", "/api/groups", row{"name": "Les 5e", "organization_id": rouen}))["id"]
	defer a.send("DELETE", "/api/groups/"+own, nil)
	for _, g := range decode[[]row](t, d2.expect(200, "GET", "/api/groups", nil)) {
		if g["id"] == own && g["organization"] != "Collège Jean Moulin" {
			t.Errorf("delegate group created in %v", g["organization"])
		}
	}
	login(t, accountant).expect(403, "POST", "/api/groups", row{"name": "x"})
}

// One group assigned to two sessions: its members take part in both, and
// results stay per session.
func TestGroupAssignedToSeveralSessions(t *testing.T) {
	a := login(t, admin)
	rouen := idByName(t, a, "/api/organizations", "AC Rouen")
	s1 := idByName(t, a, "/api/sessions", "Bilan de rentrée")           // draft
	s2 := idByName(t, a, "/api/sessions", "Bilan de mi-saison — hiver") // in progress
	closed := idByName(t, a, "/api/sessions", "Détection U14")
	gid := newGroup(t, a, rouen, "Équipe réutilisable")
	defer a.send("DELETE", "/api/groups/"+gid, nil)

	b := participantBody("")
	b["organization_id"], b["group_id"], b["last_name"] = rouen, gid, "Membre"
	pid := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", b))["id"]
	defer a.send("DELETE", "/api/participants/"+pid, nil)

	a.expect(204, "PUT", "/api/sessions/"+s1+"/groups", row{"group_ids": []string{gid}})
	a.expect(204, "PUT", "/api/sessions/"+s2+"/groups", row{"group_ids": []string{gid}})
	defer a.send("PUT", "/api/sessions/"+s1+"/groups", row{"group_ids": []string{}})
	defer a.send("PUT", "/api/sessions/"+s2+"/groups", row{"group_ids": []string{}})

	inSession := func(session string) bool {
		for _, p := range decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+session+"/participants", nil)) {
			if p["id"] == pid {
				return true
			}
		}
		return false
	}
	if !inSession(s1) || !inSession(s2) {
		t.Error("the group member must take part in both sessions")
	}
	if g := decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+s1+"/groups", nil)); len(g) != 1 || g[0]["name"] != "Équipe réutilisable" || g[0]["sessions"] != 2.0 {
		t.Errorf("session groups = %v", g)
	}

	// A person added to the group later joins the open sessions too.
	b["last_name"] = "Tardif"
	late := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", b))["id"]
	defer a.send("DELETE", "/api/participants/"+late, nil)
	a.expect(204, "PUT", "/api/groups/"+gid+"/members", row{"participant_ids": []string{pid, late}})
	for _, p := range decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+s2+"/participants", nil)) {
		if p["id"] == late {
			goto joined
		}
	}
	t.Error("a new member must join the sessions of the group")
joined:

	// Removing the group from a session takes its members out (no results yet).
	a.expect(204, "PUT", "/api/sessions/"+s1+"/groups", row{"group_ids": []string{}})
	if inSession(s1) || !inSession(s2) {
		t.Error("removing the group from s1 must only affect s1")
	}

	// Guards: finished session, other structure, unknown group.
	a.expect(400, "PUT", "/api/sessions/"+closed+"/groups", row{"group_ids": []string{gid}})
	a.expect(400, "PUT", "/api/sessions/"+s1+"/groups", row{"group_ids": []string{"nope"}})
	login(t, delegate2).expect(404, "PUT", "/api/sessions/"+s1+"/groups", row{"group_ids": []string{}})
	login(t, accountant).expect(403, "PUT", "/api/sessions/"+s1+"/groups", row{"group_ids": []string{}})
}

// Moving a session to another structure drops the groups and participants
// of the old one: they do not belong to the new structure.
func TestChangingSessionStructureDropsOldGroupsAndParticipants(t *testing.T) {
	a := login(t, admin)
	rouen := idByName(t, a, "/api/organizations", "AC Rouen")
	college := idByName(t, a, "/api/organizations", "Collège Jean Moulin")
	b := sessionBody("Changement de structure")
	b["organization_id"], b["category"] = rouen, "group"
	sid := decode[map[string]string](t, a.expect(201, "POST", "/api/sessions", b))["id"]
	defer a.send("DELETE", "/api/sessions/"+sid, nil)

	gid := newGroup(t, a, rouen, "Groupe ancienne structure")
	defer a.send("DELETE", "/api/groups/"+gid, nil)
	pb := participantBody("")
	pb["organization_id"], pb["group_id"] = rouen, gid
	pid := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", pb))["id"]
	defer a.send("DELETE", "/api/participants/"+pid, nil)
	a.expect(204, "PUT", "/api/sessions/"+sid+"/groups", row{"group_ids": []string{gid}})
	if n := len(decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+sid+"/participants", nil))); n != 1 {
		t.Fatalf("participants before = %d, want 1", n)
	}

	// Same structure: nothing is dropped.
	a.expect(200, "PUT", "/api/sessions/"+sid, b)
	if n := len(decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+sid+"/groups", nil))); n != 1 {
		t.Fatalf("groups after a save in the same structure = %d, want 1", n)
	}

	b["organization_id"] = college
	a.expect(200, "PUT", "/api/sessions/"+sid, b)
	if n := len(decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+sid+"/groups", nil))); n != 0 {
		t.Errorf("groups after the change = %d, want 0", n)
	}
	if n := len(decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+sid+"/participants", nil))); n != 0 {
		t.Errorf("participants after the change = %d, want 0", n)
	}
	// The person is still in their structure.
	a.expect(200, "GET", "/api/participants/"+pid, nil)
}

// A person is added to and removed from a session on their own.
func TestAddAndRemoveSessionParticipant(t *testing.T) {
	a := login(t, admin)
	rouen := idByName(t, a, "/api/organizations", "AC Rouen")
	s := idByName(t, a, "/api/sessions", "Bilan de rentrée")
	closed := idByName(t, a, "/api/sessions", "Détection U14")

	b := participantBody("")
	b["organization_id"] = rouen
	pid := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", b))["id"]
	defer a.send("DELETE", "/api/participants/"+pid, nil)

	count := func() int {
		return len(decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+s+"/participants", nil)))
	}
	before := count()
	a.expect(204, "POST", "/api/sessions/"+s+"/participants", row{"participant_id": pid})
	a.expect(204, "POST", "/api/sessions/"+s+"/participants", row{"participant_id": pid}) // idempotent
	if count() != before+1 {
		t.Errorf("count = %d, want %d", count(), before+1)
	}
	a.expect(400, "POST", "/api/sessions/"+s+"/participants", row{"participant_id": "nope"})
	a.expect(400, "POST", "/api/sessions/"+closed+"/participants", row{"participant_id": pid})

	a.expect(204, "DELETE", "/api/sessions/"+s+"/participants/"+pid, nil)
	a.expect(404, "DELETE", "/api/sessions/"+s+"/participants/"+pid, nil)
	if count() != before {
		t.Errorf("count after removal = %d, want %d", count(), before)
	}
}

func TestSessionTestsChoice(t *testing.T) {
	a := login(t, admin)
	navette := idByName(t, a, "/api/tests", "Course navette") // has results in "Détection U14"
	other := ""
	for _, tt := range decode[[]row](t, a.expect(200, "GET", "/api/tests", nil)) {
		if tt["id"] != navette {
			other = tt["id"].(string)
			break
		}
	}

	org := idByName(t, a, "/api/organizations", "AC Rouen")
	withOrg := func(b row) row { b["organization_id"] = org; return b }
	body := withOrg(sessionBody("Session avec tests"))
	body["test_ids"] = []string{navette, navette, other} // duplicates are ignored
	sid := decode[map[string]string](t, a.expect(201, "POST", "/api/sessions", body))["id"]
	defer a.send("DELETE", "/api/sessions/"+sid, nil)

	got := decode[row](t, a.expect(200, "GET", "/api/sessions/"+sid, nil))
	if ids, _ := got["test_ids"].([]any); len(ids) != 2 {
		t.Errorf("test_ids = %v, want 2", got["test_ids"])
	}
	for _, s := range decode[[]row](t, a.expect(200, "GET", "/api/sessions", nil)) {
		if s["id"] == sid && s["tests"] != 2.0 {
			t.Errorf("tests count = %v, want 2", s["tests"])
		}
	}

	// Without test_ids, an update leaves the choice alone; [] clears it.
	a.expect(200, "PUT", "/api/sessions/"+sid, withOrg(sessionBody("Session avec tests")))
	got = decode[row](t, a.expect(200, "GET", "/api/sessions/"+sid, nil))
	if ids, _ := got["test_ids"].([]any); len(ids) != 2 {
		t.Errorf("test_ids after update without field = %v, want 2", got["test_ids"])
	}
	body = withOrg(sessionBody("Session avec tests"))
	body["test_ids"] = []string{}
	a.expect(200, "PUT", "/api/sessions/"+sid, body)
	got = decode[row](t, a.expect(200, "GET", "/api/sessions/"+sid, nil))
	if ids, _ := got["test_ids"].([]any); len(ids) != 0 {
		t.Errorf("test_ids after clearing = %v, want none", got["test_ids"])
	}

	body["test_ids"] = []string{"does-not-exist"}
	a.expect(400, "PUT", "/api/sessions/"+sid, body)
}

func TestTestWithResultsCannotBeRemovedFromSession(t *testing.T) {
	a := login(t, admin)
	// In progress with one result (a closed session cannot be edited at all).
	session := idByName(t, a, "/api/sessions", "Bilan de mi-saison — hiver")

	current := decode[row](t, a.expect(200, "GET", "/api/sessions/"+session, nil))
	body := sessionBody("Bilan de mi-saison — hiver")
	body["date"], body["status"], body["category"] = current["date"], current["status"], current["category"]
	body["organization_id"] = current["organization_id"]
	body["test_ids"] = []string{}
	if msg := errorOf(t, a.expect(400, "PUT", "/api/sessions/"+session, body)); msg == "" || strings.Contains(msg, "terminée") {
		t.Errorf("message = %q", msg)
	}
}

func TestDelegateCannotChooseTestsOfOtherStructure(t *testing.T) {
	d := login(t, delegate)
	a := login(t, admin)
	other := idByName(t, a, "/api/sessions", "Classe de 5e B")
	b := sessionBody("x")
	b["test_ids"] = []string{}
	d.expect(404, "PUT", "/api/sessions/"+other, b)
}

func importRow(last, first, birth, sex string) row {
	return row{"last_name": last, "first_name": first, "birth_date": birth, "sex": sex, "height_cm": "1,52", "weight_kg": "41,5"}
}

func TestImportParticipants(t *testing.T) {
	a := login(t, admin)
	session := idByName(t, a, "/api/sessions", "Bilan de rentrée") // draft
	path := "/api/sessions/" + session + "/participants/import"

	ok := importRow("Importé", "Alice", "12/03/2012", "Féminin")
	ok["group"] = "6e Import"
	ok["licensed"] = "oui"
	rows := []row{
		ok,
		importRow("Importé", "Bruno", "2011-05-02", "M"),
		importRow("Importé", "Alice", "2012-03-12", "F"),    // same person as the first row
		importRow("", "Sans nom", "2012-03-12", "F"),        // missing last name
		importRow("Importé", "Date", "pas une date", "F"),   // unreadable date
		importRow("Importé", "Sexe", "2012-03-12", "autre"), // unknown sex
	}

	// Preview: nothing is written.
	preview := decode[row](t, a.expect(200, "POST", path, row{"rows": rows, "dry_run": true}))
	if preview["created"] != 2.0 || preview["skipped"] != 1.0 || preview["errors"] != 3.0 {
		t.Errorf("preview = %v", preview)
	}
	if groups := decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+session+"/groups", nil)); len(groups) != 0 {
		t.Errorf("preview created groups: %v", groups)
	}

	// Real import.
	rep := decode[row](t, a.expect(200, "POST", path, row{"rows": rows}))
	if rep["created"] != 2.0 || rep["skipped"] != 1.0 || rep["errors"] != 3.0 {
		t.Errorf("report = %v", rep)
	}
	var alice string
	for _, p := range decode[[]row](t, a.expect(200, "GET", "/api/participants", nil)) {
		if p["last_name"] == "Importé" && p["first_name"] == "Alice" {
			alice = p["id"].(string)
			if p["group"] != "6e Import" {
				t.Errorf("group = %v", p["group"])
			}
		}
	}
	if alice == "" {
		t.Fatal("imported participant not found")
	}
	got := decode[row](t, a.expect(200, "GET", "/api/participants/"+alice, nil))
	if got["height_cm"] != 152.0 || got["birth_date"] != "2012-03-12" || got["sex"] != "F" {
		t.Errorf("normalized participant = %v", got)
	}

	// Again: everything valid is now a duplicate, unless asked to update.
	rep = decode[row](t, a.expect(200, "POST", path, row{"rows": rows[:2]}))
	if rep["created"] != 0.0 || rep["skipped"] != 2.0 {
		t.Errorf("second import = %v", rep)
	}
	changed := importRow("Importé", "Alice", "2012-03-12", "F")
	changed["weight_kg"] = "45"
	rep = decode[row](t, a.expect(200, "POST", path, row{"rows": []row{changed}, "on_duplicate": "update"}))
	if rep["updated"] != 1.0 {
		t.Errorf("update import = %v", rep)
	}
	if got := decode[row](t, a.expect(200, "GET", "/api/participants/"+alice, nil)); got["weight_kg"] != 45.0 {
		t.Errorf("weight after update = %v", got["weight_kg"])
	}

	// Clean up the imported participants and the group.
	for _, p := range decode[[]row](t, a.expect(200, "GET", "/api/participants", nil)) {
		if p["last_name"] == "Importé" {
			a.send("DELETE", "/api/participants/"+p["id"].(string), nil)
		}
	}
	for _, g := range decode[[]row](t, a.expect(200, "GET", "/api/sessions/"+session+"/groups", nil)) {
		a.send("DELETE", "/api/groups/"+g["id"].(string), nil)
	}
}

func TestImportRefusals(t *testing.T) {
	a := login(t, admin)
	closed := idByName(t, a, "/api/sessions", "Détection U14")
	draft := idByName(t, a, "/api/sessions", "Bilan de rentrée")
	one := []row{importRow("X", "Y", "2012-01-01", "F")}

	a.expect(400, "POST", "/api/sessions/"+closed+"/participants/import", row{"rows": one})
	a.expect(400, "POST", "/api/sessions/"+draft+"/participants/import", row{"rows": []row{}})
	a.expect(400, "POST", "/api/sessions/"+draft+"/participants/import", row{"rows": one, "on_duplicate": "nope"})
	a.expect(404, "POST", "/api/sessions/does-not-exist/participants/import", row{"rows": one})

	// A delegate cannot import into another structure's session.
	d := login(t, delegate)
	other := idByName(t, a, "/api/sessions", "Classe de 5e B")
	d.expect(404, "POST", "/api/sessions/"+other+"/participants/import", row{"rows": one})
	anonymous(t).expect(401, "POST", "/api/sessions/"+draft+"/participants/import", row{"rows": one})
}

func TestGroupMembers(t *testing.T) {
	a := login(t, admin)
	rouen := idByName(t, a, "/api/organizations", "AC Rouen")
	college := idByName(t, a, "/api/organizations", "Collège Jean Moulin")
	g1, g2 := newGroup(t, a, rouen, "Équipe A"), newGroup(t, a, rouen, "Équipe B")
	defer a.send("DELETE", "/api/groups/"+g1, nil)
	defer a.send("DELETE", "/api/groups/"+g2, nil)

	create := func(org, name string) string {
		b := participantBody("")
		b["organization_id"], b["last_name"] = org, name
		id := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", b))["id"]
		t.Cleanup(func() { a.send("DELETE", "/api/participants/"+id, nil) })
		return id
	}
	ids := []string{create(rouen, "MembreP1"), create(rouen, "MembreP2")}
	foreign := create(college, "Etranger")

	members := func(group string) (in int, groupOf map[string]string) {
		groupOf = map[string]string{}
		for _, m := range decode[[]row](t, a.expect(200, "GET", "/api/groups/"+group+"/members", nil)) {
			groupOf[m["id"].(string)] = m["group"].(string)
			if m["member"] == true {
				in++
			}
		}
		return in, groupOf
	}

	a.expect(204, "PUT", "/api/groups/"+g1+"/members", row{"participant_ids": ids})
	if n, groupOf := members(g1); n != 2 || groupOf[ids[0]] != "Équipe A" {
		t.Errorf("after add: %d members, groups %v", n, groupOf)
	}
	if _, groupOf := members(g1); groupOf[foreign] != "" || len(groupOf) < 2 {
		t.Errorf("members list must only hold the structure's participants: %v", groupOf)
	}

	// Moving one to the other group takes it away from the first.
	a.expect(204, "PUT", "/api/groups/"+g2+"/members", row{"participant_ids": ids[:1]})
	if n, _ := members(g1); n != 1 {
		t.Errorf("group A has %d members after a move, want 1", n)
	}
	a.expect(204, "PUT", "/api/groups/"+g2+"/members", row{"participant_ids": []string{}})
	if n, _ := members(g2); n != 0 {
		t.Errorf("group B has %d members, want 0", n)
	}

	a.expect(400, "PUT", "/api/groups/"+g1+"/members", row{"participant_ids": []string{foreign}})
	if n, _ := members(g1); n != 1 {
		t.Errorf("a refused update must change nothing, group A has %d members", n)
	}
	login(t, delegate2).expect(404, "PUT", "/api/groups/"+g1+"/members", row{"participant_ids": []string{}})
}

func TestResultEntryComputesTheLevel(t *testing.T) {
	a := login(t, admin)
	session := idByName(t, a, "/api/sessions", "Bilan de rentrée") // draft, 2026-10-24
	navette := idByName(t, a, "/api/tests", "Course navette")
	cur := decode[row](t, a.expect(200, "GET", "/api/sessions/"+session, nil))
	setTests := func(ids []string) {
		b := sessionBody(cur["name"].(string))
		b["date"], b["organization_id"], b["category"], b["status"] = cur["date"], cur["organization_id"], cur["category"], cur["status"]
		b["test_ids"] = ids
		a.expect(200, "PUT", "/api/sessions/"+session, b)
	}
	setTests([]string{navette})
	defer setTests([]string{})

	b := participantBody(session)
	b["sex"], b["birth_date"] = "M", "2012-03-01" // 14 on the session date: band 11-18
	pid := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", b))["id"]
	defer a.send("DELETE", "/api/participants/"+pid, nil)
	path := "/api/sessions/" + session + "/results"

	level := func(rec row) float64 {
		l, _ := rec["level"].(map[string]any)
		if l == nil {
			return 0
		}
		return l["order"].(float64)
	}

	// 1240 m is between the thresholds 1200 and 1600: level 3.
	saved := decode[row](t, a.expect(200, "PUT", path, row{"participant_id": pid, "test_id": navette, "performance": 1240}))
	if level(saved) != 3 {
		t.Errorf("level for 1240 = %v, want 3", saved["level"])
	}
	// Overwriting keeps a single result and recomputes the level.
	saved = decode[row](t, a.expect(200, "PUT", path, row{"participant_id": pid, "test_id": navette, "performance": 1700}))
	if level(saved) != 4 {
		t.Errorf("level for 1700 = %v, want 4", saved["level"])
	}

	sheet := decode[row](t, a.expect(200, "GET", "/api/sessions/"+session+"/entry", nil))
	if tests, _ := sheet["tests"].([]any); len(tests) != 1 {
		t.Errorf("sheet tests = %v", sheet["tests"])
	}
	results, _ := sheet["results"].([]any)
	if len(results) != 1 || level(results[0].(map[string]any)) != 4 || results[0].(map[string]any)["performance"] != 1700.0 {
		t.Errorf("sheet results = %v", results)
	}

	// A null performance removes the result.
	a.expect(200, "PUT", path, row{"participant_id": pid, "test_id": navette, "performance": nil})
	sheet = decode[row](t, a.expect(200, "GET", "/api/sessions/"+session+"/entry", nil))
	if results, _ := sheet["results"].([]any); len(results) != 0 {
		t.Errorf("results after removal = %v", results)
	}
}

func TestResultEntryRefusals(t *testing.T) {
	a := login(t, admin)
	session := idByName(t, a, "/api/sessions", "Bilan de rentrée")
	closed := idByName(t, a, "/api/sessions", "Détection U14")
	navette := idByName(t, a, "/api/tests", "Course navette")
	pid := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", participantBody(session)))["id"]
	defer a.send("DELETE", "/api/participants/"+pid, nil)
	path := "/api/sessions/" + session + "/results"

	// The test is not among the session's tests.
	a.expect(400, "PUT", path, row{"participant_id": pid, "test_id": navette, "performance": 10})
	// Closed session.
	a.expect(400, "PUT", "/api/sessions/"+closed+"/results", row{"participant_id": pid, "test_id": navette, "performance": 10})
	// Unknown session, unknown field.
	a.expect(404, "PUT", "/api/sessions/nope/results", row{"participant_id": pid, "test_id": navette, "performance": 10})
	a.expect(400, "PUT", path, row{"participant_id": pid, "test_id": navette, "performance": 10, "level": 4})

	// A delegate cannot read or write another structure's session.
	d := login(t, delegate)
	other := idByName(t, a, "/api/sessions", "Classe de 5e B")
	d.expect(404, "GET", "/api/sessions/"+other+"/entry", nil)
	d.expect(404, "PUT", "/api/sessions/"+other+"/results", row{"participant_id": pid, "test_id": navette, "performance": 10})
	anonymous(t).expect(401, "GET", "/api/sessions/"+session+"/entry", nil)
	login(t, accountant).expect(403, "GET", "/api/sessions/"+session+"/entry", nil)
}

func TestPublicProgressNeedsNoSession(t *testing.T) {
	res := decode[row](t, anonymous(t).expect(200, "GET", "/api/progress", nil))
	if _, ok := res["tested_participants"]; !ok || len(res) != 3 {
		t.Fatalf("unexpected payload: %v", res)
	}
}

// ParticipantStars reads result.level_id (demo.sql sets none): give one
// participant levels 4 and 4 (max level 4 -> 5 stars), a rejected level-1
// result must not count; levels are reset afterwards.
func TestParticipantStars(t *testing.T) {
	var id, sessionID string
	if err := conn.QueryRow(`SELECT participant_id, session_id FROM result GROUP BY participant_id, session_id HAVING COUNT(*) >= 3 LIMIT 1`).Scan(&id, &sessionID); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := scoring.ParticipantStars(conn, id, sessionID); err != nil || ok {
		t.Fatalf("no level yet: ok=%v err=%v, want no score", ok, err)
	}
	t.Cleanup(func() {
		conn.Exec(`UPDATE result SET level_id = NULL, status = 'validated' WHERE participant_id = ?`, id)
	})
	conn.Exec(`UPDATE result SET level_id = (SELECT id FROM level WHERE level_order = 4) WHERE participant_id = ? AND session_id = ? LIMIT 2`, id, sessionID)
	conn.Exec(`UPDATE result SET level_id = (SELECT id FROM level WHERE level_order = 1), status = 'rejected'
		WHERE participant_id = ? AND level_id IS NULL LIMIT 1`, id)
	if stars, ok, err := scoring.ParticipantStars(conn, id, sessionID); err != nil || !ok || stars != 5 {
		t.Errorf("got (%d,%v,%v), want 5 stars", stars, ok, err)
	}
}

func TestParticipantAccessToken(t *testing.T) {
	a := login(t, admin)
	session := idByName(t, a, "/api/sessions", "Bilan de rentrée")
	id := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", participantBody(session)))["id"]

	first := decode[map[string]string](t, a.expect(200, "POST", "/api/participants/"+id+"/access-token", nil))
	if len(first["token"]) != 64 || first["url"] != origin+"/#/p/"+first["token"] {
		t.Fatalf("unexpected token payload: %v", first)
	}
	// The link works without any session and exposes the identity only.
	got := decode[row](t, anonymous(t).expect(200, "GET", "/api/p/"+first["token"], nil))
	if got["first_name"] != "Ada" || got["session"] != "Bilan de rentrée" || len(got) != 3 {
		t.Errorf("public payload: %v", got)
	}

	// Regenerating revokes the old link.
	second := decode[map[string]string](t, a.expect(200, "POST", "/api/participants/"+id+"/access-token", nil))
	anonymous(t).expect(404, "GET", "/api/p/"+first["token"], nil)
	anonymous(t).expect(200, "GET", "/api/p/"+second["token"], nil)
	anonymous(t).expect(404, "GET", "/api/p/unknown", nil)

	// Staff only, and a delegate cannot touch another structure's participant.
	anonymous(t).expect(401, "POST", "/api/participants/"+id+"/access-token", nil)
	login(t, accountant).expect(403, "POST", "/api/participants/"+id+"/access-token", nil)
	refused := 0
	for _, email := range []string{delegate, delegate2} {
		if login(t, email).send("POST", "/api/participants/"+id+"/access-token", nil).Code == 404 {
			refused++
		}
	}
	if refused == 0 {
		t.Error("no delegate was refused on a foreign participant")
	}
}

func TestParticipantSheet(t *testing.T) {
	a := login(t, admin)
	session := idByName(t, a, "/api/sessions", "Bilan de rentrée")
	navette := idByName(t, a, "/api/tests", "Course navette")
	cur := decode[row](t, a.expect(200, "GET", "/api/sessions/"+session, nil))
	b := sessionBody(cur["name"].(string))
	b["date"], b["organization_id"], b["category"], b["status"] = cur["date"], cur["organization_id"], cur["category"], cur["status"]
	b["test_ids"] = []string{navette}
	a.expect(200, "PUT", "/api/sessions/"+session, b)
	defer func() { b["test_ids"] = []string{}; a.send("PUT", "/api/sessions/"+session, b) }()

	pb := participantBody(session)
	pb["sex"], pb["birth_date"] = "M", "2012-03-01"
	pid := decode[map[string]string](t, a.expect(201, "POST", "/api/participants", pb))["id"]
	defer a.send("DELETE", "/api/participants/"+pid, nil)
	a.expect(200, "PUT", "/api/sessions/"+session+"/results", row{"participant_id": pid, "test_id": navette, "performance": 1700})

	check := func(sheet row) {
		t.Helper()
		qs, _ := sheet["qualities"].([]any)
		if len(qs) != 1 {
			t.Fatalf("qualities = %v", sheet["qualities"])
		}
		q := qs[0].(map[string]any)
		tests := q["tests"].([]any)
		first := tests[0].(map[string]any)
		if q["level"].(map[string]any)["order"] != 4.0 || first["performance"] != 1700.0 || first["name"] != "Course navette" {
			t.Errorf("quality = %v", q)
		}
		if _, ok := first["recommendation"]; !ok {
			t.Error("missing recommendation")
		}
		if _, leaked := sheet["participant"].(map[string]any)["email"]; leaked {
			t.Error("email must not be public")
		}
	}
	check(decode[row](t, a.expect(200, "GET", "/api/participants/"+pid+"/sheet", nil)))

	// Public link: the token is stored hashed.
	h := sha256.Sum256([]byte("token-de-test-fiche"))
	if _, err := conn.Exec(`UPDATE participant SET access_token_hash = ? WHERE id = ?`, hex.EncodeToString(h[:]), pid); err != nil {
		t.Fatal(err)
	}
	check(decode[row](t, anonymous(t).expect(200, "GET", "/api/p/token-de-test-fiche/sheet", nil)))
	anonymous(t).expect(404, "GET", "/api/p/inconnu/sheet", nil)

	var n int
	conn.QueryRow(`SELECT COUNT(*) FROM result_sheet WHERE participant_id = ?`, pid).Scan(&n)
	if n != 1 {
		t.Errorf("result_sheet rows = %d, want 1", n)
	}

	login(t, delegate2).expect(404, "GET", "/api/participants/"+pid+"/sheet", nil)
	anonymous(t).expect(401, "GET", "/api/participants/"+pid+"/sheet", nil)
	login(t, accountant).expect(403, "GET", "/api/participants/"+pid+"/sheet", nil)
}

// The history is reached with the participant's secret link and links the
// results of the same person (name + birth date) across sessions, oldest
// first, per test.
func TestParticipantHistory(t *testing.T) {
	// demo.sql gives Léo Bertrand ("Détection U14") this fixed token.
	const token = "demo-participant-token"
	h := decode[struct {
		Tests []struct {
			Name      string `json:"name"`
			Unit      string `json:"unit"`
			Direction string `json:"direction"`
			Points    []struct {
				Date        string  `json:"date"`
				Session     string  `json:"session"`
				Performance float64 `json:"performance"`
			} `json:"points"`
		} `json:"tests"`
	}](t, anonymous(t).expect(200, "GET", "/api/p/"+token+"/history", nil))

	found := false
	for _, ts := range h.Tests {
		if ts.Name != "Course navette" {
			continue
		}
		found = true
		if len(ts.Points) != 3 || ts.Unit == "" || ts.Direction != "higher_is_better" {
			t.Fatalf("course navette = %+v", ts)
		}
		for i := 1; i < len(ts.Points); i++ {
			if ts.Points[i].Date <= ts.Points[i-1].Date {
				t.Errorf("points not in chronological order: %+v", ts.Points)
			}
		}
		if ts.Points[2].Performance != 1240 || ts.Points[2].Session != "Détection U14" {
			t.Errorf("latest point = %+v", ts.Points[2])
		}
	}
	if !found {
		t.Error("course navette missing from the history")
	}

	// The link is the only credential: unknown token, generic 404.
	anonymous(t).expect(404, "GET", "/api/p/unknown/history", nil)
}

// The participants list carries the session id, so a session page can show
// its own participants.
func TestParticipantListHasSessionID(t *testing.T) {
	a := login(t, admin)
	session := idByName(t, a, "/api/sessions", "Détection U14")
	n := 0
	for _, p := range decode[[]row](t, a.expect(200, "GET", "/api/participants", nil)) {
		if p["session"] == "Détection U14" {
			n++
			if p["session_id"] != session {
				t.Errorf("session_id = %v, want %s", p["session_id"], session)
			}
		}
	}
	if n == 0 {
		t.Error("no participant found in the demo session")
	}
}

// ------------------------------------------------------------- exports

func TestExportSessionResults(t *testing.T) {
	a := login(t, admin)
	session := idByName(t, a, "/api/sessions", "Détection U14")

	csvRec := a.expect(200, "GET", "/api/sessions/"+session+"/export.csv", nil)
	if ct := csvRec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("csv content type = %q", ct)
	}
	if cd := csvRec.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment; filename=") || !strings.HasSuffix(cd, ".csv\"") {
		t.Errorf("csv disposition = %q", cd)
	}
	body := csvRec.Body.String()
	for _, want := range []string{"Nom;Prénom", "Bertrand", "Course navette"} {
		if !strings.Contains(body, want) {
			t.Errorf("csv lacks %q", want)
		}
	}
	for _, leak := range []string{"@", "access_token"} {
		if strings.Contains(body, leak) {
			t.Errorf("csv must not contain %q (e-mails, tokens)", leak)
		}
	}

	xlsx := a.expect(200, "GET", "/api/sessions/"+session+"/export.xlsx", nil)
	if !strings.HasPrefix(xlsx.Body.String(), "PK") || !strings.Contains(xlsx.Header().Get("Content-Type"), "spreadsheetml") {
		t.Error("xlsx is not a spreadsheet zip")
	}

	login(t, accountant).expect(200, "GET", "/api/sessions/"+session+"/export.csv", nil)
	login(t, delegate).expect(200, "GET", "/api/sessions/"+session+"/export.csv", nil)
	login(t, delegate2).expect(404, "GET", "/api/sessions/"+session+"/export.csv", nil)
	login(t, delegate2).expect(404, "GET", "/api/sessions/"+session+"/export.xlsx", nil)
	a.expect(404, "GET", "/api/sessions/nope/export.csv", nil)
	anonymous(t).expect(401, "GET", "/api/sessions/"+session+"/export.csv", nil)
}

func TestExportParticipantSheetPDF(t *testing.T) {
	a := login(t, admin)
	var pid string
	for _, p := range decode[[]row](t, a.expect(200, "GET", "/api/participants", nil)) {
		if p["last_name"] == "Bertrand" {
			pid = p["id"].(string)
		}
	}
	rec := a.expect(200, "GET", "/api/participants/"+pid+"/sheet.pdf", nil)
	if rec.Header().Get("Content-Type") != "application/pdf" || !strings.HasPrefix(rec.Body.String(), "%PDF-") {
		t.Error("not a PDF")
	}
	if !strings.Contains(rec.Body.String(), "Bertrand") {
		t.Error("PDF lacks the participant name")
	}
	login(t, delegate2).expect(404, "GET", "/api/participants/"+pid+"/sheet.pdf", nil)
	login(t, accountant).expect(403, "GET", "/api/participants/"+pid+"/sheet.pdf", nil)

	// The personal link works without an account; an unknown one is a generic 404.
	pub := anonymous(t).expect(200, "GET", "/api/p/demo-participant-token/sheet.pdf", nil)
	if !strings.HasPrefix(pub.Body.String(), "%PDF-") {
		t.Error("public PDF is not a PDF")
	}
	anonymous(t).expect(404, "GET", "/api/p/unknown-token/sheet.pdf", nil)
}

// -------------------------------------------------- list exports / imports

func TestExportLists(t *testing.T) {
	a, d, d2, acc := login(t, admin), login(t, delegate), login(t, delegate2), login(t, accountant)
	const csvType = "text/csv"

	body := func(c *client, want int, path string) string {
		rec := c.expect(want, "GET", path, nil)
		if want == 200 && !strings.HasPrefix(rec.Header().Get("Content-Type"), csvType) && strings.HasSuffix(path, ".csv") {
			t.Errorf("%s content type = %q", path, rec.Header().Get("Content-Type"))
		}
		return rec.Body.String()
	}

	// participants: staff only, scoped to the structure; no token in the file.
	all := body(a, 200, "/api/participants/export.csv")
	for _, want := range []string{"Nom;Prénom;Date de naissance", "Bertrand", "Garnier"} {
		if !strings.Contains(all, want) {
			t.Errorf("participants csv lacks %q", want)
		}
	}
	if own := body(d, 200, "/api/participants/export.csv"); !strings.Contains(own, "Bertrand") || strings.Contains(own, "Garnier") {
		t.Error("delegate export must hold only their structure's participants")
	}
	body(acc, 403, "/api/participants/export.csv")
	if strings.Contains(all, "access_token") {
		t.Error("tokens must not be exported")
	}

	// sessions: any role that sees sessions, scoped.
	if s := body(a, 200, "/api/sessions/export.csv"); !strings.Contains(s, "Détection U14") || !strings.Contains(s, "Course navette") {
		t.Errorf("sessions csv = %q", s)
	}
	body(acc, 200, "/api/sessions/export.csv")
	if s := body(d2, 200, "/api/sessions/export.csv"); strings.Contains(s, "Détection U14") {
		t.Error("a session leaked into another structure's export")
	}

	// tests and grids: league admin and delegates, never the accountant.
	if s := body(a, 200, "/api/tests/export.csv"); !strings.Contains(s, "Course navette") || !strings.Contains(s, "Endurance") {
		t.Errorf("tests csv = %q", s[:min(len(s), 200)])
	}
	if s := body(d, 200, "/api/grids/export.csv"); !strings.Contains(s, "Course navette") || !strings.Contains(s, "Seuil") {
		t.Errorf("grids csv = %q", s[:min(len(s), 200)])
	}
	body(acc, 403, "/api/tests/export.csv")
	body(acc, 403, "/api/grids/export.csv")

	for _, p := range []string{"participants", "sessions", "tests", "grids"} {
		rec := a.expect(200, "GET", "/api/"+p+"/export.xlsx", nil)
		if !strings.HasPrefix(rec.Body.String(), "PK") {
			t.Errorf("%s xlsx is not a zip", p)
		}
		anonymous(t).expect(401, "GET", "/api/"+p+"/export.csv", nil)
	}
}

type importResult struct {
	Created, Updated, Skipped, Errors int
	Lines                             []struct {
		Index   int
		Status  string
		Message string
	}
}

func runImport(t *testing.T, c *client, path string, rows []map[string]string, dry bool, onDup string) importResult {
	t.Helper()
	return decode[importResult](t, c.expect(200, "POST", path, row{"rows": rows, "dry_run": dry, "on_duplicate": onDup}))
}

func TestImportTests(t *testing.T) {
	a := login(t, admin)
	quality := decode[[]row](t, a.expect(200, "GET", "/api/qualities", nil))[0]["name"].(string)
	name := "Test importé"
	count := func() int { return len(decode[[]row](t, a.expect(200, "GET", "/api/tests", nil))) }
	before := count()
	good := map[string]string{"name": name, "quality": quality, "unit": "sec", "direction": "lower_is_better", "description": "Desc"}
	rows := []map[string]string{
		good,
		{"name": "Sans qualité", "quality": "Inconnue", "unit": "sec", "direction": "lower_is_better"},
		{"name": "Mauvaise unité", "quality": quality, "unit": "parsec", "direction": "lower_is_better"},
		{"name": "Mauvais sens", "quality": quality, "unit": "sec", "direction": "sideways"},
		{"name": "Course navette", "quality": quality, "unit": "m", "direction": "higher_is_better"},
	}

	dry := runImport(t, a, "/api/tests/import", rows, true, "skip")
	if dry.Created != 1 || dry.Errors != 3 || dry.Skipped != 1 || count() != before {
		t.Fatalf("dry run = %+v, tests %d -> %d (must change nothing)", dry, before, count())
	}
	real := runImport(t, a, "/api/tests/import", rows, false, "skip")
	if real.Created != 1 || count() != before+1 {
		t.Fatalf("import = %+v", real)
	}
	id := idByName(t, a, "/api/tests", name)
	defer a.send("DELETE", "/api/tests/"+id, nil)

	// French labels are accepted, and a second pass updates only when asked.
	fr := []map[string]string{{"name": name, "quality": quality, "unit": "sec", "direction": "Plus petit = meilleur", "description": "Nouvelle"}}
	if r := runImport(t, a, "/api/tests/import", fr, false, "skip"); r.Skipped != 1 {
		t.Errorf("skip = %+v", r)
	}
	if r := runImport(t, a, "/api/tests/import", fr, false, "update"); r.Updated != 1 {
		t.Errorf("update = %+v", r)
	}
	if got := decode[row](t, a.expect(200, "GET", "/api/tests/"+id, nil)); got["description"] != "Nouvelle" {
		t.Errorf("description = %v", got["description"])
	}

	login(t, delegate).expect(403, "POST", "/api/tests/import", row{"rows": rows})
	a.expect(400, "POST", "/api/tests/import", row{"rows": []map[string]string{}})
}

func TestImportGrids(t *testing.T) {
	a := login(t, admin)
	quality := decode[[]row](t, a.expect(200, "GET", "/api/qualities", nil))[0]["id"].(string)
	b := row{"name": "Test barème import", "quality_id": quality, "unit": "nbre", "direction": "higher_is_better"}
	tid := decode[map[string]string](t, a.expect(201, "POST", "/api/tests", b))["id"]
	defer a.send("DELETE", "/api/tests/"+tid, nil)

	opts := decode[row](t, a.expect(200, "GET", "/api/grid-options", nil))
	levels := opts["levels"].([]any)
	level := levels[0].(map[string]any)
	band := opts["age_bands"].([]any)[0].(string)
	g := func(over map[string]string) map[string]string {
		m := map[string]string{"test": "Test barème import", "sex": "Masculin", "age_band": band, "level": level["label"].(string), "threshold": "12,5", "recommendations": "Bravo"}
		for k, v := range over {
			m[k] = v
		}
		return m
	}
	rows := []map[string]string{
		g(nil),
		g(map[string]string{"test": "Inconnu"}),
		g(map[string]string{"sex": "?"}),
		g(map[string]string{"age_band": "99-99"}),
		g(map[string]string{"level": "Niveau fantôme"}),
		g(map[string]string{"threshold": "beaucoup"}),
		g(map[string]string{"sex": "F", "level": "1"}), // level by its order number
	}
	if dry := runImport(t, a, "/api/grids/import", rows, true, "skip"); dry.Created != 2 || dry.Errors != 5 {
		t.Fatalf("dry run = %+v", dry)
	}
	if got := decode[row](t, a.expect(200, "GET", "/api/tests/"+tid, nil)); len(got["grids"].([]any)) != 0 {
		t.Fatal("a dry run must not store anything")
	}
	runImport(t, a, "/api/grids/import", rows, false, "skip")
	grids := decode[row](t, a.expect(200, "GET", "/api/tests/"+tid, nil))["grids"].([]any)
	if len(grids) != 2 || grids[0].(map[string]any)["comparator"] != ">=" {
		t.Fatalf("grids = %v", grids)
	}

	if r := runImport(t, a, "/api/grids/import", rows[:1], false, "skip"); r.Skipped != 1 {
		t.Errorf("second pass = %+v", r)
	}
	again := []map[string]string{g(map[string]string{"threshold": "20"})}
	if r := runImport(t, a, "/api/grids/import", again, false, "update"); r.Updated != 1 {
		t.Errorf("update = %+v", r)
	}
	found := false
	for _, x := range decode[row](t, a.expect(200, "GET", "/api/tests/"+tid, nil))["grids"].([]any) {
		if x.(map[string]any)["sex"] == "M" && x.(map[string]any)["threshold"] == 20.0 {
			found = true
		}
	}
	if !found {
		t.Error("threshold was not updated")
	}
	login(t, delegate).expect(403, "POST", "/api/grids/import", row{"rows": rows})
}

func TestImportSessions(t *testing.T) {
	a := login(t, admin)
	good := map[string]string{
		"name": "Session importée", "date": "12/03/2027", "location": "Stade", "category": "Événementiel",
		"status": "Planifiée", "structure": "AC Rouen", "tests": "Course navette; Pompes",
	}
	with := func(over map[string]string) map[string]string {
		m := map[string]string{}
		for k, v := range good {
			m[k] = v
		}
		for k, v := range over {
			m[k] = v
		}
		return m
	}
	rows := []map[string]string{
		good,
		with(map[string]string{"name": "Structure inconnue", "structure": "Nulle part"}),
		with(map[string]string{"name": "Test inconnu", "tests": "Saut sur la lune"}),
		with(map[string]string{"name": "Mauvaise date", "date": "demain"}),
		with(map[string]string{"name": "Mauvaise catégorie", "category": "mystère"}),
		with(map[string]string{"name": "Sans structure", "structure": ""}),
	}
	if dry := runImport(t, a, "/api/sessions/import", rows, true, "skip"); dry.Created != 1 || dry.Errors != 5 {
		t.Fatalf("dry run = %+v %v", dry, dry.Lines)
	}
	runImport(t, a, "/api/sessions/import", rows, false, "skip")
	id := idByName(t, a, "/api/sessions", "Session importée")
	defer a.send("DELETE", "/api/sessions/"+id, nil)
	got := decode[row](t, a.expect(200, "GET", "/api/sessions/"+id, nil))
	if got["date"] != "2027-03-12" || got["category"] != "event" || got["status"] != "draft" || len(got["test_ids"].([]any)) != 2 {
		t.Errorf("session = %v", got)
	}

	if r := runImport(t, a, "/api/sessions/import", rows[:1], false, "skip"); r.Skipped != 1 {
		t.Errorf("second pass = %+v", r)
	}
	upd := []map[string]string{with(map[string]string{"location": "Gymnase", "tests": "Pompes"})}
	if r := runImport(t, a, "/api/sessions/import", upd, false, "update"); r.Updated != 1 {
		t.Errorf("update = %+v", r)
	}
	got = decode[row](t, a.expect(200, "GET", "/api/sessions/"+id, nil))
	if got["location"] != "Gymnase" || len(got["test_ids"].([]any)) != 1 {
		t.Errorf("after update = %v", got)
	}

	// A finished session cannot be changed by an import either.
	closedSession := decode[[]row](t, a.expect(200, "GET", "/api/sessions", nil))
	for _, s := range closedSession {
		if s["status"] == "closed" {
			c := map[string]string{"name": s["name"].(string), "date": s["date"].(string), "category": "Groupe", "structure": s["organization"].(string), "location": "Changé"}
			if r := runImport(t, a, "/api/sessions/import", []map[string]string{c}, false, "update"); r.Errors != 1 {
				t.Errorf("closed session update = %+v", r)
			}
			break
		}
	}

	// A delegate always imports into their own structure.
	d := login(t, delegate)
	own := []map[string]string{with(map[string]string{"name": "Session du délégué", "structure": ""})}
	if r := runImport(t, d, "/api/sessions/import", own, false, "skip"); r.Created != 1 {
		t.Fatalf("delegate import = %+v", r)
	}
	did := idByName(t, d, "/api/sessions", "Session du délégué")
	defer a.send("DELETE", "/api/sessions/"+did, nil)
	if org := decode[row](t, a.expect(200, "GET", "/api/sessions/"+did, nil))["organization_id"]; org != idByName(t, a, "/api/organizations", "AC Rouen") {
		t.Errorf("delegate session organization = %v", org)
	}
	login(t, accountant).expect(403, "POST", "/api/sessions/import", row{"rows": rows})
}

func TestImportParticipantsWithoutSession(t *testing.T) {
	a := login(t, admin)
	rouen := idByName(t, a, "/api/organizations", "AC Rouen")
	r := map[string]string{"last_name": "Sanssession", "first_name": "Zoé", "birth_date": "01/02/2012", "sex": "F", "height_cm": "150", "weight_kg": "40"}
	req := func(c *client, org string, dry bool) importResult {
		return decode[importResult](t, c.expect(200, "POST", "/api/participants/import", row{"organization_id": org, "rows": []map[string]string{r}, "dry_run": dry}))
	}
	a.expect(400, "POST", "/api/participants/import", row{"rows": []map[string]string{r}}) // no structure
	if got := req(a, rouen, true); got.Created != 1 {
		t.Fatalf("dry run = %+v", got)
	}
	if got := req(a, rouen, false); got.Created != 1 {
		t.Fatalf("import = %+v", got)
	}
	var pid string
	for _, p := range decode[[]row](t, a.expect(200, "GET", "/api/participants", nil)) {
		if p["last_name"] == "Sanssession" {
			pid = p["id"].(string)
			if p["session_count"] != 0.0 {
				t.Errorf("session_count = %v, want 0", p["session_count"])
			}
		}
	}
	if pid == "" {
		t.Fatal("participant not imported")
	}
	defer a.send("DELETE", "/api/participants/"+pid, nil)
	if got := req(a, rouen, false); got.Skipped != 1 {
		t.Errorf("second pass = %+v", got)
	}
	// A delegate uses their own structure, whatever organization_id says.
	login(t, delegate).expect(200, "POST", "/api/participants/import", row{"organization_id": "other", "rows": []map[string]string{r}, "dry_run": true})
	login(t, accountant).expect(403, "POST", "/api/participants/import", row{"rows": []map[string]string{r}})
}

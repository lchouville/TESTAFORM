package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestScope(t *testing.T) {
	cases := []struct {
		name        string
		user        User
		wantLimited bool
		wantOrg     string
	}{
		{"delegate is limited to their structure", User{Role: "delegate_user", OrganizationID: "org-1"}, true, "org-1"},
		{"delegate without structure matches nothing", User{Role: "delegate_user"}, true, ""},
		{"league admin sees everything", User{Role: "league_admin"}, false, ""},
		{"accountant sees everything", User{Role: "accountant_reader"}, false, ""},
	}
	for _, c := range cases {
		limited, org := c.user.Scope()
		if limited != c.wantLimited || org != c.wantOrg {
			t.Errorf("%s: got (%v, %q), want (%v, %q)", c.name, limited, org, c.wantLimited, c.wantOrg)
		}
	}
}

func TestHashToken(t *testing.T) {
	a, b := hashToken("token"), hashToken("token")
	if a != b {
		t.Error("hash must be deterministic")
	}
	if a == "token" || len(a) != 64 {
		t.Errorf("hash = %q, want 64 hex chars distinct from the token", a)
	}
	if hashToken("other") == a {
		t.Error("different tokens must hash differently")
	}
}

func TestEmailPattern(t *testing.T) {
	for _, e := range []string{"a@b.fr", "marc.lefebvre@ligue.example"} {
		if !emailPattern.MatchString(e) {
			t.Errorf("%q should be valid", e)
		}
	}
	for _, e := range []string{"", "a", "a@b", "@b.fr", "a b@c.fr", "a@b .fr"} {
		if emailPattern.MatchString(e) {
			t.Errorf("%q should be invalid", e)
		}
	}
}

func TestSessionCookieFlags(t *testing.T) {
	for _, secure := range []bool{true, false} {
		rec := httptest.NewRecorder()
		CookieOptions{Secure: secure}.SetSessionCookie(rec, "tok", time.Now().Add(time.Hour))
		c := rec.Result().Cookies()[0]
		if c.Name != SessionCookie || c.Value != "tok" {
			t.Fatalf("cookie = %+v", c)
		}
		if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Secure != secure || c.Path != "/api" {
			t.Errorf("secure=%v: flags wrong: %+v", secure, c)
		}
	}

	rec := httptest.NewRecorder()
	CookieOptions{}.ClearSessionCookie(rec)
	if c := rec.Result().Cookies()[0]; c.Value != "" || c.MaxAge >= 0 {
		t.Errorf("clear cookie = %+v", c)
	}
}

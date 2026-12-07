package httpx

import "net/http"

// Chain applies middlewares to h in order, so Chain(h, A, B) behaves like
// A(B(h)) — A runs first.
func Chain(h http.Handler, mw ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}

// SecurityHeaders sets response headers that reduce the blast radius of an
// XSS or content-sniffing issue even though this API only ever returns
// JSON:
//   - X-Content-Type-Options: stops a browser from guessing a response is
//     HTML/JS and executing it, whatever Content-Type we actually sent.
//   - Content-Security-Policy: default-src 'none' means that even if a
//     response were somehow rendered as HTML, no script/style/frame could
//     load or run.
//   - X-Frame-Options / Referrer-Policy: standard defense-in-depth, no
//     reason for this API to ever be framed or leak full referrers.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'")
		next.ServeHTTP(w, r)
	})
}

// CORS restricts cross-origin requests to the single configured frontend
// origin (ALLOWED_ORIGIN) instead of "*". We deliberately do not set
// Access-Control-Allow-Credentials: the frontend reaches the API on the
// same origin (nginx in Docker, the Vite proxy in dev), so the session
// cookie never has to travel on a cross-origin request.
func CORS(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && origin == allowedOrigin {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			}

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireJSON rejects any state-changing request whose Content-Type is not
// application/json.
//
// This is the backend's main CSRF defense for now: a plain HTML <form>
// (the classic CSRF vector) can only submit as application/x-www-form-urlencoded,
// multipart/form-data or text/plain — never application/json — so a forged
// cross-site form post never reaches a handler. A fetch() call that sets
// application/json explicitly triggers a CORS preflight, which CORS above
// already blocks for any origin other than ALLOWED_ORIGIN.
// The session cookie is also SameSite=Strict (see auth.SetSessionCookie),
// so this check is a second layer.
func RequireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			ct := r.Header.Get("Content-Type")
			if ct != "application/json" && ct != "application/json; charset=utf-8" {
				WriteJSONError(w, http.StatusUnsupportedMediaType, "content-type must be application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

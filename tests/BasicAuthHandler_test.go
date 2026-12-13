package tests

import (
	"net/http/httptest"
	"testing"

	"basic-auth-service/lib"
)

func Test_BasicAuthHandler(t *testing.T) {
	table := []struct {
		expectedUsername string
		expectedPassword string
		authorization    string
		assertCode       int
	}{
		{
			expectedUsername: "admin",
			expectedPassword: "password",
			authorization:    "Basic YWRtaW46cGFzc3dvcmQ=", // admin:password
			assertCode:       200,
		},
		{
			expectedUsername: "admin",
			expectedPassword: "admin",
			authorization:    "Basic YWRtaW46cGFzc3dvcmQ=", // admin:password
			assertCode:       401,
		},
		{
			expectedUsername: "admin",
			expectedPassword: "password",
			authorization:    "",
			assertCode:       401,
		},
	}

	for _, row := range table {
		target := lib.BasicAuthHandler(row.expectedUsername, row.expectedPassword, "", []string{"*"}, []string{"*"})

		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		if len(row.authorization) > 0 {
			r.Header.Set("Authorization", row.authorization)
		}

		target.ServeHTTP(w, r)

		if w.Code != row.assertCode {
			t.Errorf(`w.Code expected=%d actual=%d`, row.assertCode, w.Code)
		}
	}
}

func TestBasicAuthHandlerWithHtpasswdAndAllowLists(t *testing.T) {
	const htpasswd = "admin:$apr1$test$NsbglUik0srhV.acXzUY6/" // password
	handler := lib.BasicAuthHandler("admin", "fallback", htpasswd, []string{"*.example.org"}, []string{"/api/*"})

	for _, tc := range []struct {
		name, host, path, password string
		wantCode                   int
		wantUser                   string
	}{
		{"authenticated", "app.example.org", "/api/v1/items?q=1", "password", 200, "admin"},
		{"htpasswd takes precedence", "app.example.org", "/api/v1/items?q=1", "fallback", 401, ""},
		{"unprotected host", "example.net", "/api/v1/items", "", 200, ""},
		{"unprotected path", "app.example.org", "/public", "", 200, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", tc.path, nil)
			r.Host = tc.host
			if tc.password != "" {
				r.SetBasicAuth("admin", tc.password)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)

			if w.Code != tc.wantCode {
				t.Errorf("status = %d, want %d", w.Code, tc.wantCode)
			}
			if user := w.Header().Get("x-auth-username"); user != tc.wantUser {
				t.Errorf("x-auth-username = %q, want %q", user, tc.wantUser)
			}
		})
	}
}

var intResult int

func Benchmark_BasicAuthHandler(b *testing.B) {
	for n := 0; n < b.N; n++ {
		target := lib.BasicAuthHandler("admin", "password", "", []string{"*"}, []string{"*"})

		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Authorization", "Basic YWRtaW46cGFzc3dvcmQ=")

		target.ServeHTTP(w, r)
		intResult = w.Code
	}
}

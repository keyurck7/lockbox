package handlers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestStrictNoteRequests(t *testing.T) {
	secret := []byte("test-secret")
	router := Router(nil, secret)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "user-1"}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/notes", ""},
		{"POST", "/notes", "null"},
		{"POST", "/notes", "[]"},
		{"POST", "/notes", `{"title":"x","owner_id":"user-2"}`},
		{"POST", "/notes", `{"title":"x"} {"title":"y"}`},
		{"POST", "/notes", `{"title":"   "}`},
		{"POST", "/notes", `{"title":"x","content":"` + strings.Repeat("a", 130*1024) + `"}`},
		{"PUT", "/notes/1", "null"},
		{"GET", "/notes/0", ""},
		{"DELETE", "/notes/invalid", ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != 400 {
			t.Fatalf("%s %s: got %d, want 400", tc.method, tc.path, w.Code)
		}
	}
}

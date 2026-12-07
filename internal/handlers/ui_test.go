package handlers

import (
 "net/http/httptest"
 "strings"
 "testing"
)

func TestUIRoutes(t *testing.T) {
 r := Router(nil, []byte("test-secret"))
 for _, tc := range []struct{ path, mime, body string }{
  {"/", "text/html", "Lockbox"},
  {"/app.js", "application/javascript", "fetch("},
 } {
  w := httptest.NewRecorder()
  r.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
  if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), tc.mime) || !strings.Contains(w.Body.String(), tc.body) {
   t.Fatalf("unexpected UI response for %s: %d", tc.path, w.Code)
  }
  if w.Header().Get("Cache-Control") != "no-store" { t.Fatal("missing cache control") }
 }
 w := httptest.NewRecorder()
 r.ServeHTTP(w, httptest.NewRequest("GET", "/notes", nil))
 if w.Code != 401 { t.Fatalf("notes must still require JWT, got %d", w.Code) }
}

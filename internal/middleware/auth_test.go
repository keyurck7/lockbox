package middleware

import (
 "net/http/httptest"
 "testing"
 "time"

 "github.com/gin-gonic/gin"
 "github.com/golang-jwt/jwt/v5"
)

func TestAuthentication(t *testing.T) {
 gin.SetMode(gin.TestMode)
 secret := []byte("unit-test-secret")
 sign := func(method jwt.SigningMethod, sub string, exp *jwt.NumericDate, key any) string {
  token, err := jwt.NewWithClaims(method, jwt.RegisteredClaims{Subject: sub, ExpiresAt: exp}).SignedString(key)
  if err != nil { t.Fatal(err) }
  return token
 }
 valid := sign(jwt.SigningMethodHS256, "user-1", nil, secret)
 cases := []struct {
  name, header string
  status int
 }{
  {"valid without expiration", "Bearer "+valid, 200},
  {"lowercase scheme", "bearer "+valid, 200},
  {"missing", "", 401},
  {"bad scheme", "Basic "+valid, 401},
  {"wrong secret", "Bearer "+sign(jwt.SigningMethodHS256, "user-1", nil, []byte("wrong")), 401},
  {"expired", "Bearer "+sign(jwt.SigningMethodHS256, "user-1", jwt.NewNumericDate(time.Now().Add(-time.Hour)), secret), 401},
  {"unregistered subject", "Bearer "+sign(jwt.SigningMethodHS256, "user-3", nil, secret), 401},
  {"reserved account subject", "Bearer "+sign(jwt.SigningMethodHS256, "account:1", nil, secret), 401},
  {"empty subject", "Bearer "+sign(jwt.SigningMethodHS256, "", nil, secret), 401},
  {"wrong algorithm", "Bearer "+sign(jwt.SigningMethodHS512, "user-1", nil, secret), 401},
  {"unsigned", "Bearer "+sign(jwt.SigningMethodNone, "user-1", nil, jwt.UnsafeAllowNoneSignatureType), 401},
  {"malformed", "Bearer nonsense", 401},
 }
 r := gin.New()
 r.GET("/", Auth(secret), func(c *gin.Context) {
  if c.GetString(SubjectKey) != "user-1" { t.Error("wrong identity") }
  c.Status(200)
 })
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   req := httptest.NewRequest("GET", "/", nil)
   if tc.header != "" { req.Header.Set("Authorization", tc.header) }
   w := httptest.NewRecorder()
   r.ServeHTTP(w, req)
   if w.Code != tc.status { t.Fatalf("got %d want %d", w.Code, tc.status) }
  })
 }
}

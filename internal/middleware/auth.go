package middleware

import (
 "errors"
 "net/http"
 "strings"

 "github.com/gin-gonic/gin"
 "github.com/golang-jwt/jwt/v5"
)

const SubjectKey = "subject"

func Auth(secret []byte) gin.HandlerFunc {
 return func(c *gin.Context) {
  unauthorized := func() {
   c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or missing bearer token"})
  }
  fields := strings.Fields(c.GetHeader("Authorization"))
  if len(c.Request.Header.Values("Authorization")) != 1 || len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
   unauthorized()
   return
  }
  claims := &jwt.RegisteredClaims{}
  token, err := jwt.ParseWithClaims(fields[1], claims, func(t *jwt.Token) (any, error) {
   if t.Method != jwt.SigningMethodHS256 {
    return nil, errors.New("unexpected signing algorithm")
   }
   return secret, nil
  }, jwt.WithValidMethods([]string{"HS256"}))
  // exp is optional for the supplied challenge tokens.
  if err != nil || token == nil || !token.Valid || strings.TrimSpace(claims.Subject) == "" || strings.HasPrefix(claims.Subject, "account:") {
   unauthorized()
   return
  }
  c.Set(SubjectKey, claims.Subject)
  c.Next()
 }
}

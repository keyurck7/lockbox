package middleware

import (
 "errors"
 "net/http"
 "strings"

 "github.com/gin-gonic/gin"
 "github.com/golang-jwt/jwt/v5"
)

const SubjectKey = "subject"
const CookieName = "lockbox_jwt"

// The two identities are provisioned by the challenge, not by public signup.
type User struct {
 Subject string `json:"sub"`
 Name string `json:"name"`
 Email string `json:"email"`
}

func RegisteredUser(sub string) (User, bool) {
 switch sub {
 case "user-1": return User{sub,"Alice","alice@example.com"},true
 case "user-2": return User{sub,"Bob","bob@example.com"},true
 default: return User{},false
 }
}

func BearerToken(r *http.Request) (string, bool) {
 fields := strings.Fields(r.Header.Get("Authorization"))
 if len(r.Header.Values("Authorization")) != 1 || len(fields) != 2 || !strings.EqualFold(fields[0],"Bearer") {
  return "",false
 }
 return fields[1],true
}

func Verify(raw string, secret []byte) (User,error) {
 claims := &jwt.RegisteredClaims{}
 token,err := jwt.ParseWithClaims(raw,claims,func(t *jwt.Token)(any,error){
  if t.Method != jwt.SigningMethodHS256 { return nil,errors.New("unexpected signing algorithm") }
  return secret,nil
 },jwt.WithValidMethods([]string{"HS256"}))
 // exp is optional because the two challenge JWTs have no expiration.
 if err != nil || token == nil || !token.Valid { return User{},errors.New("invalid token") }
 user,ok := RegisteredUser(claims.Subject)
 if !ok { return User{},errors.New("unknown subject") }
 return user,nil
}

func Auth(secret []byte) gin.HandlerFunc {
 return func(c *gin.Context) {
  unauthorized := func(){ c.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{"error":"invalid or missing bearer token"}) }
  var raw string
  // An explicit bearer header always wins, even if it is invalid.
  if len(c.Request.Header.Values("Authorization")) > 0 {
   var ok bool
   raw,ok=BearerToken(c.Request)
   if !ok { unauthorized(); return }
  } else {
   var err error
   raw,err=c.Cookie(CookieName)
   if err!=nil || raw=="" { unauthorized(); return }
   if c.Request.Method!="GET" && c.GetHeader("X-Lockbox-Request")!="1" {
    c.AbortWithStatusJSON(403,gin.H{"error":"missing browser request header"});return
   }
  }
  user,err:=Verify(raw,secret)
  if err!=nil { unauthorized(); return }
  if expected:=c.GetHeader("X-Lockbox-Subject"); expected!="" && expected!=user.Subject { unauthorized(); return }
  c.Set(SubjectKey,user.Subject)
  c.Next()
 }
}

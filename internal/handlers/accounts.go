package handlers

import (
 "crypto/rand"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/mail"
 "strings"
 "time"

 "github.com/gin-gonic/gin"
 "github.com/keyurck7/lockbox/internal/middleware"
 "github.com/keyurck7/lockbox/internal/repository"
 "golang.org/x/crypto/bcrypt"
)

const cookieName = "lockbox_session"
const sessionLifetime = 24 * time.Hour

type Accounts struct{ store repository.AccountStore }

type credentials struct {
 Email string `json:"email"`
 Password string `json:"password"`
}

func readCredentials(c *gin.Context) (credentials, bool) {
 var in credentials
 c.Request.Body = http.MaxBytesReader(c.Writer,c.Request.Body,8192)
 d := json.NewDecoder(c.Request.Body)
 d.DisallowUnknownFields()
 if err := d.Decode(&in); err != nil { fail(c,400,"invalid credentials body"); return in,false }
 if err := d.Decode(new(any)); err != io.EOF { fail(c,400,"invalid credentials body"); return in,false }
 in.Email = strings.ToLower(strings.TrimSpace(in.Email))
 address,err := mail.ParseAddress(in.Email)
 if err != nil || address.Address != in.Email || len(in.Email)>254 || len(in.Password)<8 || len(in.Password)>72 {
  fail(c,400,"enter a valid email and a password of 8 to 72 bytes")
  return in,false
 }
 return in,true
}

// Same-origin JavaScript sends a custom header. Cross-origin forms cannot send it,
// and no CORS policy permits cross-origin preflight requests.
func browserWrite(c *gin.Context) {
 if c.GetHeader("X-Lockbox-Request") != "1" {
  c.AbortWithStatusJSON(403,gin.H{"error":"missing browser request header"})
  return
 }
 c.Next()
}

func hashSession(token string) string {
 sum := sha256.Sum256([]byte(token))
 return hex.EncodeToString(sum[:])
}

func sessionCookie(c *gin.Context, token string, maxAge int) {
 http.SetCookie(c.Writer,&http.Cookie{Name:cookieName,Value:token,Path:"/",HttpOnly:true,Secure:c.Request.TLS!=nil,SameSite:http.SameSiteStrictMode,MaxAge:maxAge})
}

func (h Accounts) startSession(c *gin.Context,a repository.Account,code int) {
 raw := make([]byte,32)
 if _,err := rand.Read(raw); err != nil { fail(c,500,"could not start session"); return }
 token := base64.RawURLEncoding.EncodeToString(raw)
 ctx,cancel := requestContext(c)
 defer cancel()
 if err := h.store.CreateSession(ctx,a.ID,hashSession(token),time.Now().Add(sessionLifetime)); err != nil { storeError(c,err); return }
 // Rotate the previous session on this browser.
 if old,err := c.Cookie(cookieName); err==nil && old!="" {
  if err := h.store.DeleteSession(ctx,hashSession(old)); err!=nil { storeError(c,err); return }
 }
 sessionCookie(c,token,int(sessionLifetime.Seconds()))
 c.JSON(code,gin.H{"email":a.Email})
}

func (h Accounts) signup(c *gin.Context) {
 in,ok := readCredentials(c); if !ok { return }
 hash,err := bcrypt.GenerateFromPassword([]byte(in.Password),bcrypt.DefaultCost)
 if err!=nil { fail(c,500,"could not create account"); return }
 ctx,cancel := requestContext(c); defer cancel()
 a,err := h.store.CreateAccount(ctx,in.Email,string(hash))
 if errors.Is(err,repository.ErrAccountExists) { fail(c,409,"email already registered"); return }
 if err!=nil { storeError(c,err); return }
 h.startSession(c,a,201)
}

// Use a dummy hash for unknown emails to avoid skipping password verification.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-account-password"),bcrypt.DefaultCost)

func (h Accounts) login(c *gin.Context) {
 in,ok := readCredentials(c); if !ok { return }
 ctx,cancel := requestContext(c); defer cancel()
 a,err := h.store.FindAccount(ctx,in.Email)
 if err!=nil && !errors.Is(err,repository.ErrAccountNotFound) { storeError(c,err); return }
 hash := dummyHash
 if err==nil { hash=[]byte(a.PasswordHash) }
 valid := bcrypt.CompareHashAndPassword(hash,[]byte(in.Password))==nil
 if err!=nil || !valid { fail(c,401,"invalid email or password"); return }
 h.startSession(c,a,200)
}

func (h Accounts) current(c *gin.Context) (repository.Account,bool) {
 token,err := c.Cookie(cookieName)
 if err!=nil || token=="" { c.AbortWithStatusJSON(401,gin.H{"error":"sign in required"}); return repository.Account{},false }
 ctx,cancel := requestContext(c); defer cancel()
 a,err := h.store.FindSession(ctx,hashSession(token))
 if errors.Is(err,repository.ErrAccountNotFound) { c.AbortWithStatusJSON(401,gin.H{"error":"session expired or invalid"}); return a,false }
 if err!=nil { c.Abort(); storeError(c,err); return a,false }
 return a,true
}

func (h Accounts) me(c *gin.Context) {
 a,ok := h.current(c); if ok { c.JSON(200,gin.H{"email":a.Email}) }
}

func (h Accounts) logout(c *gin.Context) {
 if token,err := c.Cookie(cookieName); err==nil && token!="" {
  ctx,cancel := requestContext(c); defer cancel()
  if err:=h.store.DeleteSession(ctx,hashSession(token)); err!=nil { storeError(c,err); return }
 }
 sessionCookie(c,"",-1)
 c.Status(204)
}

// Explicit Authorization headers always take priority; never fall back to a cookie
// when a supplied bearer token is invalid.
func (h Accounts) authOrJWT(secret []byte) gin.HandlerFunc {
 legacy := middleware.Auth(secret)
 return func(c *gin.Context) {
  _,cookieErr := c.Cookie(cookieName)
  if len(c.Request.Header.Values("Authorization"))>0 || cookieErr!=nil { legacy(c); return }
  if c.Request.Method!="GET" && c.GetHeader("X-Lockbox-Request")!="1" {
   c.AbortWithStatusJSON(403,gin.H{"error":"missing browser request header"}); return
  }
  a,ok:=h.current(c); if !ok { return }
  c.Set(middleware.SubjectKey,a.Subject())
  c.Next()
 }
}

func (h Accounts) routes(r *gin.Engine) {
 r.POST("/auth/signup",browserWrite,h.signup)
 r.POST("/auth/login",browserWrite,h.login)
 r.GET("/auth/me",h.me)
 r.POST("/auth/logout",browserWrite,h.logout)
}

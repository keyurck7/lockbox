package handlers

import (
 "net/http"

 "github.com/gin-gonic/gin"
 "github.com/keyurck7/lockbox/internal/middleware"
)

// The browser keeps the original verified JWT; no new identity or token is minted.
func setBrowserCookie(c *gin.Context, token string, maxAge int) {
 http.SetCookie(c.Writer,&http.Cookie{
  Name:middleware.CookieName,Value:token,Path:"/",HttpOnly:true,
  Secure:c.Request.TLS!=nil,SameSite:http.SameSiteStrictMode,MaxAge:maxAge,
 })
}

func browserWrite(c *gin.Context) {
 // Cross-origin forms cannot send this header; no CORS policy allows preflight.
 if c.GetHeader("X-Lockbox-Request")!="1" {
  c.AbortWithStatusJSON(403,gin.H{"error":"missing browser request header"});return
 }
 c.Next()
}

func registerSession(r *gin.Engine, secret []byte) {
 r.POST("/auth/login",browserWrite,func(c *gin.Context){
  raw,ok:=middleware.BearerToken(c.Request)
  if !ok { fail(c,401,"valid bearer token required");return }
  user,err:=middleware.Verify(raw,secret)
  if err!=nil { fail(c,401,"invalid bearer token or unregistered user");return }
  if expected:=c.GetHeader("X-Lockbox-Subject"); expected!="" && expected!=user.Subject { fail(c,401,"token does not belong to selected user");return }
  // Eight hours of browser convenience, not a change to the original JWT's expiry.
  setBrowserCookie(c,raw,8*60*60)
  c.JSON(200,user)
 })
 r.GET("/auth/me",middleware.Auth(secret),func(c *gin.Context){
  user,_:=middleware.RegisteredUser(subject(c))
  c.JSON(200,user)
 })
 r.POST("/auth/logout",browserWrite,func(c *gin.Context){
  setBrowserCookie(c,"",-1)
  c.Status(204)
 })
}

package handlers

import (
 "net/http"
 "net/http/httptest"
 "testing"

 "github.com/golang-jwt/jwt/v5"
 "github.com/keyurck7/lockbox/internal/middleware"
)

func TestJWTBrowserSession(t *testing.T) {
 secret:=[]byte("test-secret")
 r:=Router(nil,secret)
 token,err:=jwt.NewWithClaims(jwt.SigningMethodHS256,jwt.RegisteredClaims{Subject:"user-1"}).SignedString(secret)
 if err!=nil { t.Fatal(err) }
 send:=func(method,path,bearer,expected string,header bool,cookie *http.Cookie)*httptest.ResponseRecorder{
  req:=httptest.NewRequest(method,path,nil)
  if bearer!="" { req.Header.Set("Authorization","Bearer "+bearer) }
  if expected!="" { req.Header.Set("X-Lockbox-Subject",expected) }
  if header { req.Header.Set("X-Lockbox-Request","1") }
  if cookie!=nil { req.AddCookie(cookie) }
  w:=httptest.NewRecorder()
  r.ServeHTTP(w,req)
  return w
 }
 require:=func(w *httptest.ResponseRecorder,code int){
  t.Helper()
  if w.Code!=code { t.Fatalf("got %d want %d: %s",w.Code,code,w.Body.String()) }
 }
 require(send("GET","/auth/me","","",false,nil),401)
 require(send("POST","/auth/login",token,"user-1",false,nil),403)
 require(send("POST","/auth/login",token,"user-2",true,nil),401)
 require(send("POST","/auth/login","invalid","user-1",true,nil),401)
 w:=send("POST","/auth/login",token,"user-1",true,nil)
 require(w,200)
 cookies:=w.Result().Cookies()
 if len(cookies)!=1 || cookies[0].Name!=middleware.CookieName || cookies[0].Value!=token || !cookies[0].HttpOnly || cookies[0].SameSite!=http.SameSiteStrictMode || cookies[0].MaxAge!=28800 { t.Fatal("incorrect cookie") }
 cookie:=cookies[0]
 require(send("GET","/auth/me","","",false,cookie),200)
 require(send("GET","/auth/me","invalid","",false,cookie),401)
 require(send("GET","/auth/me","","user-2",false,cookie),401)
 require(send("POST","/notes","","user-1",false,cookie),403)
 require(send("GET","/auth/me",token,"",false,nil),200)
 w=send("POST","/auth/logout","","",true,cookie)
 require(w,204)
 cleared:=w.Result().Cookies()
 if len(cleared)!=1 || cleared[0].MaxAge>=0 { t.Fatal("cookie was not cleared") }
 require(send("POST","/auth/signup","","",true,nil),404)
}

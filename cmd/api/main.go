package main

import (
 "context"
 "database/sql"
 "errors"
 "log"
 "net/http"
 "os"
 "os/signal"
 "syscall"
 "time"

 _ "github.com/jackc/pgx/v5/stdlib"
 "github.com/keyurck7/lockbox/internal/handlers"
 "github.com/keyurck7/lockbox/internal/repository"
)

func main() {
 secret, dsn := os.Getenv("JWT_SECRET"), os.Getenv("DATABASE_URL")
 if secret == "" || dsn == "" {
  log.Fatal("JWT_SECRET and DATABASE_URL are required")
 }
 db, err := sql.Open("pgx", dsn)
 if err != nil { log.Fatal("database configuration failed") }
 defer db.Close()
 db.SetMaxOpenConns(10)
 db.SetMaxIdleConns(5)
 ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
 if err := db.PingContext(ctx); err != nil { cancel(); log.Fatal("database connection failed") }
 store := repository.NewPostgres(db)
 if err := store.Init(ctx); err != nil { cancel(); log.Fatal("database initialization failed: ", err) }
 cancel()
 port := os.Getenv("PORT")
 if port == "" { port = "8080" }
 server := &http.Server{Addr: ":"+port, Handler: handlers.Router(store, []byte(secret)), ReadHeaderTimeout: 5*time.Second, ReadTimeout: 10*time.Second, WriteTimeout: 15*time.Second, IdleTimeout: 60*time.Second}
 stop, release := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
 defer release()
 done := make(chan struct{})
 go func() {
  defer close(done)
  <-stop.Done()
  ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
  defer cancel()
  if err := server.Shutdown(ctx); err != nil { log.Print(err); _ = server.Close() }
 }()
 log.Printf("Lockbox API listening on port %s", port)
 if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) { log.Fatal(err) }
 release()
 <-done
}

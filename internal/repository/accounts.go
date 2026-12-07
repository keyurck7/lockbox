package repository

import (
 "context"
 "database/sql"
 "errors"
 "strconv"
 "time"

 "github.com/jackc/pgx/v5/pgconn"
)

var ErrAccountExists = errors.New("account already exists")
var ErrAccountNotFound = errors.New("account or session not found")

type Account struct {
 ID int64 `json:"-"`
 Email string `json:"email"`
 PasswordHash string `json:"-"`
}

// Account IDs cannot collide with subjects from the challenge JWTs.
func (a Account) Subject() string { return "account:" + strconv.FormatInt(a.ID, 10) }

type AccountStore interface {
 CreateAccount(context.Context, string, string) (Account, error)
 FindAccount(context.Context, string) (Account, error)
 CreateSession(context.Context, int64, string, time.Time) error
 FindSession(context.Context, string) (Account, error)
 DeleteSession(context.Context, string) error
}

func (p *Postgres) CreateAccount(ctx context.Context, email, hash string) (Account, error) {
 a := Account{Email: email}
 err := p.db.QueryRowContext(ctx, "INSERT INTO accounts (email,password_hash) VALUES ($1,$2) RETURNING id", email, hash).Scan(&a.ID)
 var pgErr *pgconn.PgError
 if errors.As(err, &pgErr) && pgErr.Code == "23505" { return a, ErrAccountExists }
 return a, err
}

func (p *Postgres) FindAccount(ctx context.Context, email string) (Account, error) {
 var a Account
 err := p.db.QueryRowContext(ctx, "SELECT id,email,password_hash FROM accounts WHERE email=$1", email).Scan(&a.ID,&a.Email,&a.PasswordHash)
 if errors.Is(err, sql.ErrNoRows) { return a, ErrAccountNotFound }
 return a, err
}

func (p *Postgres) CreateSession(ctx context.Context, id int64, hash string, expires time.Time) error {
 _, err := p.db.ExecContext(ctx, "INSERT INTO sessions (token_hash,account_id,expires_at) VALUES ($1,$2,$3)",hash,id,expires)
 return err
}

func (p *Postgres) FindSession(ctx context.Context, hash string) (Account,error) {
 var a Account
 err := p.db.QueryRowContext(ctx, "SELECT a.id,a.email FROM sessions s JOIN accounts a ON a.id=s.account_id WHERE s.token_hash=$1 AND s.expires_at > CURRENT_TIMESTAMP",hash).Scan(&a.ID,&a.Email)
 if errors.Is(err, sql.ErrNoRows) { return a, ErrAccountNotFound }
 return a,err
}

func (p *Postgres) DeleteSession(ctx context.Context, hash string) error {
 _,err := p.db.ExecContext(ctx,"DELETE FROM sessions WHERE token_hash=$1",hash)
 return err
}

var _ AccountStore = (*Postgres)(nil)

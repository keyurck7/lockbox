package repository

import (
 "context"
 "database/sql"
 _ "embed"
 "errors"
 "strings"

 "github.com/keyurck7/lockbox/internal/models"
)

var ErrNotFound = errors.New("note not found")

//go:embed schema.sql
var schema string

// Store separates HTTP handlers from database operations.
type Store interface {
 Create(context.Context, string, models.NoteInput) (models.Note, error)
 List(context.Context, string) ([]models.Note, error)
 Get(context.Context, string, int64) (models.Note, error)
 Update(context.Context, string, int64, models.NoteInput) (models.Note, error)
 Delete(context.Context, string, int64) error
}

type Postgres struct{ db *sql.DB }

func NewPostgres(db *sql.DB) *Postgres { return &Postgres{db: db} }

func (p *Postgres) Init(ctx context.Context) error {
 for _, statement := range strings.Split(schema, ";") {
  if statement = strings.TrimSpace(statement); statement != "" {
   if _, err := p.db.ExecContext(ctx, statement); err != nil {
    return err
   }
  }
 }
 return nil
}

const columns = "id, owner_id, title, content, created_at, updated_at"

type scanner interface{ Scan(...any) error }

func scanNote(row scanner) (models.Note, error) {
 var n models.Note
 err := row.Scan(&n.ID, &n.OwnerID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
 if errors.Is(err, sql.ErrNoRows) {
  return n, ErrNotFound
 }
 return n, err
}

func (p *Postgres) Create(ctx context.Context, owner string, in models.NoteInput) (models.Note, error) {
 return scanNote(p.db.QueryRowContext(ctx, "INSERT INTO notes (owner_id,title,content) VALUES ($1,$2,$3) RETURNING "+columns, owner, in.Title, in.Content))
}

func (p *Postgres) List(ctx context.Context, owner string) ([]models.Note, error) {
 rows, err := p.db.QueryContext(ctx, "SELECT "+columns+" FROM notes WHERE owner_id=$1 ORDER BY id DESC", owner)
 if err != nil {
  return nil, err
 }
 defer rows.Close()
 notes := make([]models.Note, 0)
 for rows.Next() {
  n, err := scanNote(rows)
  if err != nil {
   return nil, err
  }
  notes = append(notes, n)
 }
 return notes, rows.Err()
}

func (p *Postgres) Get(ctx context.Context, owner string, id int64) (models.Note, error) {
 return scanNote(p.db.QueryRowContext(ctx, "SELECT "+columns+" FROM notes WHERE id=$1 AND owner_id=$2", id, owner))
}

func (p *Postgres) Update(ctx context.Context, owner string, id int64, in models.NoteInput) (models.Note, error) {
 return scanNote(p.db.QueryRowContext(ctx, "UPDATE notes SET title=$1,content=$2,updated_at=CURRENT_TIMESTAMP WHERE id=$3 AND owner_id=$4 RETURNING "+columns, in.Title, in.Content, id, owner))
}

func (p *Postgres) Delete(ctx context.Context, owner string, id int64) error {
 result, err := p.db.ExecContext(ctx, "DELETE FROM notes WHERE id=$1 AND owner_id=$2", id, owner)
 if err != nil {
  return err
 }
 count, err := result.RowsAffected()
 if err != nil {
  return err
 }
 if count == 0 {
  return ErrNotFound
 }
 return nil
}

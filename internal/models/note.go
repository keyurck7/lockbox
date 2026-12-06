package models

import (
 "errors"
 "strings"
 "time"
 "unicode/utf8"
)

type Note struct {
 ID int64 `json:"id"`
 OwnerID string `json:"-"`
 Title string `json:"title"`
 Content string `json:"content"`
 CreatedAt time.Time `json:"created_at"`
 UpdatedAt time.Time `json:"updated_at"`
}

// Only these fields can be supplied by a client.
type NoteInput struct {
 Title string `json:"title"`
 Content string `json:"content"`
}

func (n *NoteInput) Validate() error {
 n.Title = strings.TrimSpace(n.Title)
 if n.Title == "" || utf8.RuneCountInString(n.Title) > 200 {
  return errors.New("title must contain 1 to 200 characters")
 }
 if utf8.RuneCountInString(n.Content) > 10000 {
  return errors.New("content must contain at most 10000 characters")
 }
 if strings.ContainsRune(n.Title, 0) || strings.ContainsRune(n.Content, 0) {
  return errors.New("null characters are not allowed")
 }
 return nil
}

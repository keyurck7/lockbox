package models

import (
 "strings"
 "testing"
)

func TestNoteValidation(t *testing.T) {
 cases := []struct {
  name string
  input NoteInput
  valid bool
 }{
  {"valid", NoteInput{"  My note  ", "content"}, true},
  {"leading digit", NoteInput{"Title", "123 Football"}, false},
  {"digit after whitespace", NoteInput{"Title", "  5 Madrid"}, false},
  {"unicode digit", NoteInput{"Title", "٣ Football"}, false},
  {"digit later", NoteInput{"Title", "Football 123"}, true},
  {"whitespace content", NoteInput{"Title", "   "}, true},
  {"empty content", NoteInput{"Title", ""}, true},
  {"blank title", NoteInput{"   ", "content"}, false},
  {"long title", NoteInput{strings.Repeat("a", 201), ""}, false},
  {"unicode title", NoteInput{strings.Repeat("界", 200), ""}, true},
  {"long content", NoteInput{"Title", strings.Repeat("a", 10001)}, false},
  {"null byte", NoteInput{"Title", "a\x00b"}, false},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   if err := tc.input.Validate(); (err == nil) != tc.valid { t.Fatalf("unexpected result: %v", err) }
   if tc.name == "valid" && tc.input.Title != "My note" { t.Fatal("title not trimmed") }
  })
 }
}

// Package resultpub - Published results and personal result notes (Afif Zaman Khan, 2023331020)
//
// The department publishes results as a PDF. The portal does not keep anyone's
// marks; the developer only pastes the link to the official result PDF:
//
//  1. Developer: Results tab -> batch, title ("3/1 term final result") and the
//     https link of the PDF -> Publish.
//  2. The server saves it and posts a notice to that batch, so every student
//     sees "Result published" on their Notice Board with the link.
//  3. Students see all published results of their batch on their Results page.
//
// A student who wants to keep track can write down their own CGPA and course
// grades in "My notes". Those notes belong to that student only: the user id
// comes from the JWT, so nobody can read or change another student's notes.
package resultpub

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrNotDeveloper = errors.New("only the developer account can publish results")
	ErrBadTitle     = errors.New("title must be between 5 and 150 characters")
	ErrBadLink      = errors.New("the PDF link must be a full https:// address")
	ErrBadBatch     = errors.New("choose a running batch")
	ErrNotFound     = errors.New("result not found")
	ErrNotStudent   = errors.New("only students keep result notes")
	ErrBadNotes     = errors.New("notes: CGPA must be between 0 and 4, at most 80 rows, short texts only")
)

// Published is one result PDF link.
type Published struct {
	ID          string    `json:"id"`
	Batch       string    `json:"batch"`
	Title       string    `json:"title"`
	PDFURL      string    `json:"pdf_url"`
	PublishedBy string    `json:"published_by"`
	PublishedAt time.Time `json:"published_at"`
}

// PublishRequest comes from the developer's form.
type PublishRequest struct {
	Batch  string `json:"batch"`
	Title  string `json:"title"`
	PDFURL string `json:"pdf_url"`
}

// NoteRow is one course grade a student wrote down for themself.
type NoteRow struct {
	Semester string `json:"semester"` // e.g. "2/2"
	Course   string `json:"course"`   // e.g. "CSE 0541 2257"
	Grade    string `json:"grade"`    // e.g. "A-"
}

// Notes are a student's own record (typed by them, not official).
type Notes struct {
	CGPA string    `json:"cgpa"`
	Rows []NoteRow `json:"rows"`
}

// Caller is the logged-in user, taken from the JWT.
type Caller struct {
	UserID, Role, RegNo, Name string
}

// Store keeps published results and notes (memory or PostgreSQL).
type Store interface {
	List(ctx context.Context) ([]Published, error) // newest first
	Add(ctx context.Context, p *Published) error
	Delete(ctx context.Context, id string) error
	GetNotes(ctx context.Context, userID string) (Notes, error)
	SaveNotes(ctx context.Context, userID string, n Notes) error
}

// NotifyFunc posts the "result published" notice to the batch.
type NotifyFunc func(ctx context.Context, c Caller, p Published) error

type Service struct {
	store   Store
	batches []string
	notify  NotifyFunc
}

func NewService(store Store, runningBatches []string, notify NotifyFunc) *Service {
	return &Service{store: store, batches: runningBatches, notify: notify}
}

// List: a student sees their own batch only; staff see every batch.
func (s *Service) List(ctx context.Context, c Caller) ([]Published, error) {
	all, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}
	out := []Published{}
	for _, p := range all {
		if c.Role != "student" || (len(c.RegNo) >= 4 && p.Batch == c.RegNo[:4]) {
			out = append(out, p)
		}
	}
	return out, nil
}

// checkLink accepts only full https links, so a "javascript:" link can never
// end up behind the "Open PDF" button.
func checkLink(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || len(raw) > 500 {
		return "", ErrBadLink
	}
	return raw, nil
}

// Publish saves the link and tells the batch on the Notice Board.
func (s *Service) Publish(ctx context.Context, c Caller, req PublishRequest) (*Published, error) {
	if c.Role != "admin" {
		return nil, ErrNotDeveloper
	}
	title := strings.Join(strings.Fields(req.Title), " ")
	if n := utf8.RuneCountInString(title); n < 5 || n > 150 {
		return nil, ErrBadTitle
	}
	link, err := checkLink(req.PDFURL)
	if err != nil {
		return nil, err
	}
	batch := strings.TrimSpace(req.Batch)
	ok := false
	for _, b := range s.batches {
		ok = ok || b == batch
	}
	if !ok {
		return nil, ErrBadBatch
	}
	p := &Published{Batch: batch, Title: title, PDFURL: link, PublishedBy: c.Name, PublishedAt: time.Now()}
	if err := s.store.Add(ctx, p); err != nil {
		return nil, err
	}
	if s.notify != nil {
		if err := s.notify(ctx, c, *p); err != nil {
			return p, err // saved; only the notice failed
		}
	}
	return p, nil
}

// Delete removes a wrong link (developer only). The notice stays on the board
// until it is deleted there.
func (s *Service) Delete(ctx context.Context, c Caller, id string) error {
	if c.Role != "admin" {
		return ErrNotDeveloper
	}
	return s.store.Delete(ctx, id)
}

// MyNotes returns the logged-in student's own notes.
func (s *Service) MyNotes(ctx context.Context, c Caller) (Notes, error) {
	if c.Role != "student" {
		return Notes{}, ErrNotStudent
	}
	return s.store.GetNotes(ctx, c.UserID)
}

// SaveMyNotes replaces the logged-in student's notes after checking them.
func (s *Service) SaveMyNotes(ctx context.Context, c Caller, n Notes) (Notes, error) {
	if c.Role != "student" {
		return Notes{}, ErrNotStudent
	}
	n.CGPA = strings.TrimSpace(n.CGPA)
	if n.CGPA != "" {
		v, err := strconv.ParseFloat(n.CGPA, 64)
		if err != nil || v < 0 || v > 4 {
			return Notes{}, ErrBadNotes
		}
	}
	if len(n.Rows) > 80 {
		return Notes{}, ErrBadNotes
	}
	rows := []NoteRow{}
	for _, r := range n.Rows {
		r.Semester, r.Course, r.Grade = strings.TrimSpace(r.Semester), strings.TrimSpace(r.Course), strings.TrimSpace(r.Grade)
		if r.Course == "" && r.Grade == "" {
			continue // empty row
		}
		if utf8.RuneCountInString(r.Semester) > 20 || utf8.RuneCountInString(r.Course) > 80 || utf8.RuneCountInString(r.Grade) > 10 {
			return Notes{}, ErrBadNotes
		}
		rows = append(rows, r)
	}
	n.Rows = rows
	return n, s.store.SaveNotes(ctx, c.UserID, n)
}

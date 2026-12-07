// Package resultpub - result publish ar nijer result note (Afif Zaman Khan, 2023331020)
//
// department result PDF akare dey. portal karo marks rakhe na, developer
// shudhu official result PDF er link ta boshay:
//
// 1. developer: Results tab -> batch, title ("3/1 term final result") ar
// PDF er https link -> Publish.
// 2. server save kore ar oi batch e notice dey, tai sob student notice
// board e "Result published" link shoho dekhe.
// 3. student nijer batch er sob result Results page e dekhe.
//
// keu chaile "My notes" e nijer CGPA ar course grade likhe rakhte pare.
// ei note shudhu oi student er: user id ashe JWT theke, tai keu onno
// karo note dekhte ba bodlate pare na.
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

// Published: ekta result PDF er link.
type Published struct {
	ID          string    `json:"id"`
	Batch       string    `json:"batch"`
	Title       string    `json:"title"`
	PDFURL      string    `json:"pdf_url"`
	PublishedBy string    `json:"published_by"`
	PublishedAt time.Time `json:"published_at"`
}

// PublishRequest: developer er form theke ashe.
type PublishRequest struct {
	Batch  string `json:"batch"`
	Title  string `json:"title"`
	PDFURL string `json:"pdf_url"`
}

// NoteRow: student er nijer lekha ekta course er grade.
type NoteRow struct {
	Semester string `json:"semester"` // jemon "3/1"
	Course   string `json:"course"`   // jemon "CSE 0612 3163"
	Grade    string `json:"grade"`    // jemon "A-"
}

// Notes: student er nijer record (nije lekhe, official na).
type Notes struct {
	CGPA string    `json:"cgpa"`
	Rows []NoteRow `json:"rows"`
}

// Caller: login kora user, JWT theke.
type Caller struct {
	UserID, Role, RegNo, Name string
}

// Store: published result ar note rakhe (memory ba PostgreSQL).
type Store interface {
	List(ctx context.Context) ([]Published, error) // notun gula age
	Add(ctx context.Context, p *Published) error
	Delete(ctx context.Context, id string) error
	GetNotes(ctx context.Context, userID string) (Notes, error)
	SaveNotes(ctx context.Context, userID string, n Notes) error
}

// NotifyFunc: batch e "result published" notice dey.
type NotifyFunc func(ctx context.Context, c Caller, p Published) error

type Service struct {
	store   Store
	batches []string
	notify  NotifyFunc
}

func NewService(store Store, runningBatches []string, notify NotifyFunc) *Service {
	return &Service{store: store, batches: runningBatches, notify: notify}
}

// List: student shudhu nijer batch dekhe, staff sob batch dekhe.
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

// checkLink: shudhu pura https link nei, tai "javascript:" link kokhono
// "Open PDF" button er pichone dhukte parbe na.
func checkLink(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || len(raw) > 500 {
		return "", ErrBadLink
	}
	return raw, nil
}

// Publish: link save kore ar notice board e batch ke janay.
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
			return p, err // save hoise, shudhu notice hoy nai
		}
	}
	return p, nil
}

// Delete: bhul link muche dey (shudhu developer). notice ta board e thake,
// oikhane delete na kora porjonto.
func (s *Service) Delete(ctx context.Context, c Caller, id string) error {
	if c.Role != "admin" {
		return ErrNotDeveloper
	}
	return s.store.Delete(ctx, id)
}

// MyNotes: login kora student er nijer note dey.
func (s *Service) MyNotes(ctx context.Context, c Caller) (Notes, error) {
	if c.Role != "student" {
		return Notes{}, ErrNotStudent
	}
	return s.store.GetNotes(ctx, c.UserID)
}

// SaveMyNotes: check kore tarpor student er note replace kore.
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
			continue // khali row
		}
		if utf8.RuneCountInString(r.Semester) > 20 || utf8.RuneCountInString(r.Course) > 80 || utf8.RuneCountInString(r.Grade) > 10 {
			return Notes{}, ErrBadNotes
		}
		rows = append(rows, r)
	}
	n.Rows = rows
	return n, s.store.SaveNotes(ctx, c.UserID, n)
}

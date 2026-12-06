// Package notice - Authored by Afif Zaman Khan (2023331020) - Day 6
package notice

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrForbidden       = errors.New("only Class Representatives (own batch) and teachers can post notices")
	ErrWrongBatch      = errors.New("a CR can only post notices for their own batch")
	ErrInvalidTitle    = errors.New("title must be between 5 and 150 characters")
	ErrInvalidContent  = errors.New("content must be between 10 and 2000 characters")
	ErrInvalidCategory = errors.New("category must be one of: Academic, Exam, Class, Event, General")
	ErrInvalidTarget   = errors.New("target batch must be 2021, 2022, 2023, 2024, 2025 or all")
	ErrCannotDelete    = errors.New("you can only delete notices you posted")
)

const feedLimit = 50

type Service struct {
	store          Store
	crs            map[string]bool // reg nos of Class Representatives
	crCheck        func(regNo string) bool
	runningBatches []string
}

func NewService(store Store, crRegNos []string, runningBatches []string) *Service {
	crs := make(map[string]bool, len(crRegNos))
	for _, r := range crRegNos {
		crs[strings.TrimSpace(r)] = true
	}
	return &Service{store: store, crs: crs, runningBatches: runningBatches}
}

// batchOf: the first 4 digits of a SUST reg no are the batch year (2023331020 -> "2023").
func batchOf(regNo string) string {
	if len(regNo) >= 4 {
		return regNo[:4]
	}
	return ""
}

func isStaff(role string) bool {
	return role == "teacher" || role == "admin"
}

// PermissionsFor is the RBAC rule of the notice board, in one place:
//   - teacher / admin            -> may post to any batch or "all"
//   - student who is a CR        -> may post only to their own batch
//   - every other student        -> read only
func (s *Service) PermissionsFor(a Author) Permissions {
	switch {
	case isStaff(a.Role):
		return Permissions{CanPost: true, AllowedBatches: append([]string{"all"}, s.runningBatches...)}
	case a.Role == "student" && s.isCR(a.RegNo):
		return Permissions{CanPost: true, IsCR: true, AllowedBatches: []string{batchOf(a.RegNo)}}
	default:
		return Permissions{CanPost: false, AllowedBatches: []string{}}
	}
}

// Create validates the input, checks the RBAC rule above, then saves the notice.
func (s *Service) Create(ctx context.Context, a Author, req CreateRequest) (*Notice, error) {
	perms := s.PermissionsFor(a)
	if !perms.CanPost {
		return nil, ErrForbidden
	}

	title := cleanText(req.Title, false)
	content := cleanText(req.Content, true)
	target := strings.TrimSpace(req.TargetBatch)

	if n := utf8.RuneCountInString(title); n < 5 || n > 150 {
		return nil, ErrInvalidTitle
	}
	if n := utf8.RuneCountInString(content); n < 10 || n > 2000 {
		return nil, ErrInvalidContent
	}
	if !contains(Categories, req.Category) {
		return nil, ErrInvalidCategory
	}
	if target != "all" && !contains(s.runningBatches, target) {
		return nil, ErrInvalidTarget
	}
	if !contains(perms.AllowedBatches, target) {
		return nil, ErrWrongBatch
	}

	n := &Notice{
		Title:       title,
		Content:     content,
		Category:    req.Category,
		TargetBatch: target,
		IsUrgent:    req.IsUrgent,
		AuthorID:    a.UserID,
		AuthorName:  a.Name,
		AuthorRegNo: a.RegNo,
		AuthorRole:  a.Role,
	}
	if err := s.store.Create(ctx, n); err != nil {
		return nil, err
	}
	return n, nil
}

// Feed returns the notices this user is allowed to see.
// A student's batch comes from the reg no inside their JWT, not from the URL,
// so a 2023 student cannot read notices meant only for batch 2021 (no IDOR).
// Teachers/admins may pass ?batch= to filter, or leave it empty to see all.
func (s *Service) Feed(ctx context.Context, a Author, batchQuery string) ([]Notice, error) {
	batch := batchOf(a.RegNo)
	if isStaff(a.Role) {
		batch = strings.TrimSpace(batchQuery)
	} else if batch == "" {
		batch = "none" // no reg no in token: show only notices sent to "all"
	}
	list, err := s.store.List(ctx, batch, feedLimit)
	if list == nil {
		list = []Notice{}
	}
	return list, err
}

// Delete: staff can remove any notice; a CR only the ones they posted.
func (s *Service) Delete(ctx context.Context, a Author, id string) error {
	n, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if !isStaff(a.Role) && n.AuthorID != a.UserID {
		return ErrCannotDelete
	}
	return s.store.Delete(ctx, id)
}

// cleanText trims spaces and removes invisible control characters
// (keeping new lines in the notice body). React escapes HTML when it renders
// the text, so "<script>" would only ever be shown as plain text, never run.
func cleanText(s string, keepNewlines bool) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' && keepNewlines {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// SeedDemoNotices adds two welcome notices when the board is empty, so the demo never looks blank.
func SeedDemoNotices(ctx context.Context, store Store) {
	if existing, err := store.List(ctx, "", 1); err != nil || len(existing) > 0 {
		return
	}
	demo := []Notice{
		{Title: "Welcome to the SUST CSE Notice Board", Category: "General", TargetBatch: "all",
			Content: "Class Representatives can now post notices for their own batch, and teachers can post to every batch. Urgent notices always stay on top."},
		{Title: "CSE 23: 2/2 Term Final Routine Published", Category: "Exam", TargetBatch: "2023", IsUrgent: true,
			Content: "The term final routine for 4th semester (2/2) has been published. Please check the department notice board and confirm your registration before the deadline."},
	}
	for i := range demo {
		demo[i].AuthorName = "SUST CSE Office"
		demo[i].AuthorRole = "admin"
		_ = store.Create(ctx, &demo[i])
	}
}

// SetCRChecker (Afif): CRs now live in the database and change every year.
// When set, this is asked instead of the fixed CR_REG_NOS list.
func (s *Service) SetCRChecker(isCR func(regNo string) bool) { s.crCheck = isCR }

func (s *Service) isCR(regNo string) bool {
	if s.crCheck != nil {
		return s.crCheck(regNo)
	}
	return s.crs[regNo]
}

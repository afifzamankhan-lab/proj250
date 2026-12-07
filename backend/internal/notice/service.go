// Package notice - Afif Zaman Khan (2023331020), Day 6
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
	crs            map[string]bool // CR der reg no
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

// batchOf: SUST reg no er prothom 4 digit i batch er bochor (2023331020 -> "2023").
func batchOf(regNo string) string {
	if len(regNo) >= 4 {
		return regNo[:4]
	}
	return ""
}

func isStaff(role string) bool {
	return role == "teacher" || role == "admin"
}

// PermissionsFor: notice board er RBAC rule, ek jaygay:
// - teacher / admin            -> je kono batch ba "all" e post
// - CR student                 -> shudhu nijer batch e
// - baki student               -> shudhu pore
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

// Create: input check kore, upor er RBAC rule dekhe, tarpor notice save kore.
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

// Feed: ei user je notice dekhte pare segula.
// student er batch ashe tar JWT er reg no theke, URL theke na,
// tai 2023 er student onno batch er notice porte pare na (IDOR nai).
// teacher/admin ?batch= diye filter korte pare, khali rakhle sob.
func (s *Service) Feed(ctx context.Context, a Author, batchQuery string) ([]Notice, error) {
	batch := batchOf(a.RegNo)
	if isStaff(a.Role) {
		batch = strings.TrimSpace(batchQuery)
	} else if batch == "" {
		batch = "none" // token e reg no nai: shudhu "all" er notice dekhai
	}
	list, err := s.store.List(ctx, batch, feedLimit)
	if list == nil {
		list = []Notice{}
	}
	return list, err
}

// Delete: staff je kono notice muchte pare; CR shudhu nijer post kora gula.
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

// cleanText: space bad dey ar invisible control character muche
// (notice er new line thake). React render e HTML escape kore, tai
// "<script>" shudhu lekha hisabe dekhabe, kokhono cholbe na.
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

// SeedDemoNotices: board khali thakle duita welcome notice dey, jate demo faka na lage.
func SeedDemoNotices(ctx context.Context, store Store) {
	if existing, err := store.List(ctx, "", 1); err != nil || len(existing) > 0 {
		return
	}
	demo := []Notice{
		{Title: "Welcome to the SUST CSE Notice Board", Category: "General", TargetBatch: "all",
			Content: "Class Representatives can now post notices for their own batch, and teachers can post to every batch. Urgent notices always stay on top."},
		{Title: "CSE 23: 3/1 class routine is live", Category: "Class", TargetBatch: "2023",
			Content: "The 3/1 routine for Section A and Section B is on the Schedule page. Classes run Sunday to Thursday, 9:00 AM to 4:00 PM, with lunch from 12:45 to 1:45."},
	}
	for i := range demo {
		demo[i].AuthorName = "SUST CSE Office"
		demo[i].AuthorRole = "admin"
		_ = store.Create(ctx, &demo[i])
	}
}

// SetCRChecker (Afif): CR ekhon database e thake, protibochor bodlay.
// set thakle fixed CR_REG_NOS list er bodole eta jiggesh kori.
func (s *Service) SetCRChecker(isCR func(regNo string) bool) { s.crCheck = isCR }

func (s *Service) isCR(regNo string) bool {
	if s.crCheck != nil {
		return s.crCheck(regNo)
	}
	return s.crs[regNo]
}

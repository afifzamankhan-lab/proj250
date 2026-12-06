// Package notice - Authored by Afif Zaman Khan (2023331020) - Day 6
package notice

import (
	"context"
	"errors"
	"strings"
	"testing"
)

var batches = []string{"2021", "2022", "2023", "2024", "2025"}

func newTestService() *Service {
	return NewService(NewMemoryStore(""), []string{"2023331020"}, batches)
}

var (
	cr23      = Author{UserID: "u-afif", Role: "student", RegNo: "2023331020", Name: "Afif Zaman Khan"}
	student23 = Author{UserID: "u-usama", Role: "student", RegNo: "2023331088", Name: "Usama"}
	student21 = Author{UserID: "u-21", Role: "student", RegNo: "2021331015", Name: "Nusrat Jahan"}
	teacher   = Author{UserID: "u-t", Role: "teacher", Name: "Teacher"}
)

func validReq(target string) CreateRequest {
	return CreateRequest{Title: "Class Test 2 on Sunday", Content: "CSE 250 class test will be held in Room 303.", Category: "Class", TargetBatch: target}
}

func TestPermissions(t *testing.T) {
	s := newTestService()
	if p := s.PermissionsFor(cr23); !p.CanPost || !p.IsCR || len(p.AllowedBatches) != 1 || p.AllowedBatches[0] != "2023" {
		t.Fatalf("CR should post only to own batch, got %+v", p)
	}
	if p := s.PermissionsFor(student23); p.CanPost {
		t.Fatal("normal student must not be able to post")
	}
	if p := s.PermissionsFor(teacher); !p.CanPost || len(p.AllowedBatches) != 6 {
		t.Fatalf("teacher should post to all batches, got %+v", p)
	}
}

func TestCRCanPostOnlyToOwnBatch(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	if _, err := s.Create(ctx, cr23, validReq("2023")); err != nil {
		t.Fatalf("CR posting to own batch failed: %v", err)
	}
	if _, err := s.Create(ctx, cr23, validReq("2021")); !errors.Is(err, ErrWrongBatch) {
		t.Fatalf("CR posting to another batch: want ErrWrongBatch, got %v", err)
	}
	if _, err := s.Create(ctx, cr23, validReq("all")); !errors.Is(err, ErrWrongBatch) {
		t.Fatalf("CR posting to all: want ErrWrongBatch, got %v", err)
	}
	if _, err := s.Create(ctx, student23, validReq("2023")); !errors.Is(err, ErrForbidden) {
		t.Fatalf("normal student posting: want ErrForbidden, got %v", err)
	}
}

func TestValidation(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	cases := map[string]struct {
		mutate func(*CreateRequest)
		want   error
	}{
		"short title":  {func(r *CreateRequest) { r.Title = "Hi" }, ErrInvalidTitle},
		"long content": {func(r *CreateRequest) { r.Content = strings.Repeat("a", 2001) }, ErrInvalidContent},
		"bad category": {func(r *CreateRequest) { r.Category = "Party" }, ErrInvalidCategory},
		"bad batch":    {func(r *CreateRequest) { r.TargetBatch = "2019" }, ErrInvalidTarget},
	}
	for name, c := range cases {
		req := validReq("2023")
		c.mutate(&req)
		if _, err := s.Create(ctx, teacher, req); !errors.Is(err, c.want) {
			t.Errorf("%s: want %v, got %v", name, c.want, err)
		}
	}
}

func TestFeedIsBatchScopedAndUrgentFirst(t *testing.T) {
	s := newTestService()
	ctx := context.Background()

	r21 := validReq("2021")
	r21.Title = "Only for batch 21"
	if _, err := s.Create(ctx, teacher, r21); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, teacher, validReq("all")); err != nil {
		t.Fatal(err)
	}
	urgent := validReq("2023")
	urgent.IsUrgent = true
	urgent.Title = "Urgent for batch 23"
	if _, err := s.Create(ctx, cr23, urgent); err != nil {
		t.Fatal(err)
	}

	feed, _ := s.Feed(ctx, student23, "2021") // ?batch=2021 must be ignored for students
	if len(feed) != 2 {
		t.Fatalf("batch 23 student should see 2 notices (own + all), got %d", len(feed))
	}
	if !feed[0].IsUrgent {
		t.Fatal("urgent notice should be first")
	}
	for _, n := range feed {
		if n.TargetBatch == "2021" {
			t.Fatal("batch 23 student must not see batch 21 notices")
		}
	}

	if feed21, _ := s.Feed(ctx, student21, ""); len(feed21) != 2 {
		t.Fatalf("batch 21 student should see 2 notices, got %d", len(feed21))
	}
	noReg := Author{UserID: "u-x", Role: "student"}
	if feedNoReg, _ := s.Feed(ctx, noReg, ""); len(feedNoReg) != 1 || feedNoReg[0].TargetBatch != "all" {
		t.Fatalf("student without reg no should only see 'all' notices, got %d", len(feedNoReg))
	}
	if all, _ := s.Feed(ctx, teacher, ""); len(all) != 3 {
		t.Fatalf("teacher should see all 3 notices, got %d", len(all))
	}
}

func TestDeleteOwnership(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	n, _ := s.Create(ctx, teacher, validReq("2023"))
	if err := s.Delete(ctx, cr23, n.ID); !errors.Is(err, ErrCannotDelete) {
		t.Fatalf("CR deleting teacher's notice: want ErrCannotDelete, got %v", err)
	}
	own, _ := s.Create(ctx, cr23, validReq("2023"))
	if err := s.Delete(ctx, cr23, own.ID); err != nil {
		t.Fatalf("CR deleting own notice failed: %v", err)
	}
	if err := s.Delete(ctx, teacher, n.ID); err != nil {
		t.Fatalf("teacher delete failed: %v", err)
	}
}

func TestCleanTextRemovesControlChars(t *testing.T) {
	if got := cleanText("  Hello\x00\tWorld \n", false); got != "HelloWorld" {
		t.Fatalf("got %q", got)
	}
	if got := cleanText("line1\nline2", true); got != "line1\nline2" {
		t.Fatalf("newline should be kept in content, got %q", got)
	}
}

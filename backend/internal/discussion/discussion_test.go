// Package discussion - Authored by Usama (2023331088) - Day 7
package discussion

import (
	"context"
	"errors"
	"strings"
	"testing"
)

var (
	cr23      = Caller{UserID: "u1", Role: "student", RegNo: "2023331020", Name: "Afif"}
	usama     = Caller{UserID: "u2", Role: "student", RegNo: "2023331088", Name: "Usama"}
	student22 = Caller{UserID: "u3", Role: "student", RegNo: "2022331033", Name: "Rafiq"}
	teacher   = Caller{UserID: "t1", Role: "teacher", Name: "Dr. Rahman"}
)

func newTestService() *Service {
	return NewService(NewMemoryStore(""), []string{"2023331020"}, []string{"2021", "2022", "2023", "2024", "2025"})
}

func ids(chs []Channel) string {
	var out []string
	for _, c := range chs {
		out = append(out, c.ID)
	}
	return strings.Join(out, ",")
}

func TestChannelMembership(t *testing.T) {
	s := newTestService()
	if got := ids(s.ChannelsFor(usama)); got != "batch-2023" {
		t.Fatalf("normal student sees only own batch, got %s", got)
	}
	if got := ids(s.ChannelsFor(cr23)); got != "batch-2023,cr-council" {
		t.Fatalf("CR sees own batch + CR Council, got %s", got)
	}
	if got := len(s.ChannelsFor(teacher)); got != 6 {
		t.Fatalf("teacher sees all 5 batches + CR Council, got %d", got)
	}
}

func TestCannotReadOtherBatchOrCouncil(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	if _, err := s.Messages(ctx, student22, "batch-2023"); !errors.Is(err, ErrNoAccess) {
		t.Fatalf("batch 22 student must not read batch 23, got %v", err)
	}
	if _, err := s.Post(ctx, usama, CRCouncil, PostRequest{Body: "hi"}); !errors.Is(err, ErrNoAccess) {
		t.Fatalf("non-CR must not post in CR Council, got %v", err)
	}
	if _, err := s.Messages(ctx, teacher, "batch-1999"); !errors.Is(err, ErrNoChannel) {
		t.Fatalf("unknown channel must be 404, got %v", err)
	}
}

func TestPostValidateAndDelete(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	if _, err := s.Post(ctx, usama, "batch-2023", PostRequest{Body: "   \x00 "}); !errors.Is(err, ErrBadBody) {
		t.Fatalf("empty message must be rejected, got %v", err)
	}
	if _, err := s.Post(ctx, usama, "batch-2023", PostRequest{Body: strings.Repeat("a", 1001)}); !errors.Is(err, ErrBadBody) {
		t.Fatalf("too long message must be rejected, got %v", err)
	}
	m, err := s.Post(ctx, cr23, "batch-2023", PostRequest{Body: "Lab 630 booked for Sunday 10-12"})
	if err != nil || !m.IsCR {
		t.Fatalf("CR message should be marked is_cr: %+v %v", m, err)
	}
	if err := s.Delete(ctx, usama, m.ID); !errors.Is(err, ErrCannotDelete) {
		t.Fatalf("student must not delete someone else's message, got %v", err)
	}
	if err := s.Delete(ctx, teacher, m.ID); err != nil {
		t.Fatalf("teacher can moderate: %v", err)
	}
}

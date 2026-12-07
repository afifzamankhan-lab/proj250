package resultpub

import (
	"context"
	"errors"
	"testing"
)

func TestPublishAndNotes(t *testing.T) {
	ctx := context.Background()
	told := 0
	s := NewService(NewMemoryStore(""), []string{"2022", "2023"}, func(context.Context, Caller, Published) error {
		told++
		return nil
	})
	dev := Caller{UserID: "a", Role: "admin", Name: "Developer"}
	student := Caller{UserID: "s1", Role: "student", RegNo: "2023331020"}
	other := Caller{UserID: "s2", Role: "student", RegNo: "2022331010"}

	if _, err := s.Publish(ctx, student, PublishRequest{"2023", "3/1 result", "https://x.edu/r.pdf"}); !errors.Is(err, ErrNotDeveloper) {
		t.Fatalf("student published: %v", err)
	}
	for _, bad := range []string{"javascript:alert(1)", "http://x.edu/r.pdf", "https://", "r.pdf"} {
		if _, err := s.Publish(ctx, dev, PublishRequest{"2023", "3/1 result", bad}); !errors.Is(err, ErrBadLink) {
			t.Fatalf("link %q accepted: %v", bad, err)
		}
	}
	if _, err := s.Publish(ctx, dev, PublishRequest{"1999", "3/1 result", "https://x.edu/r.pdf"}); !errors.Is(err, ErrBadBatch) {
		t.Fatalf("bad batch accepted: %v", err)
	}
	p, err := s.Publish(ctx, dev, PublishRequest{"2023", "  3/1   term final result ", "https://x.edu/r.pdf"})
	if err != nil || p.Title != "3/1 term final result" || told != 1 {
		t.Fatalf("publish: %v %+v told=%d", err, p, told)
	}
	if l, _ := s.List(ctx, student); len(l) != 1 {
		t.Fatalf("own batch should see it, got %d", len(l))
	}
	if l, _ := s.List(ctx, other); len(l) != 0 {
		t.Fatalf("other batch should not see it, got %d", len(l))
	}

	// note protita student er alada.
	if _, err := s.SaveMyNotes(ctx, student, Notes{CGPA: "4.5"}); !errors.Is(err, ErrBadNotes) {
		t.Fatalf("CGPA 4.5 accepted: %v", err)
	}
	if _, err := s.SaveMyNotes(ctx, dev, Notes{CGPA: "3.5"}); !errors.Is(err, ErrNotStudent) {
		t.Fatalf("developer saved notes: %v", err)
	}
	if _, err := s.SaveMyNotes(ctx, student, Notes{CGPA: "3.71", Rows: []NoteRow{{"2/2", "CSE 2257", "A"}, {"", "", ""}}}); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.MyNotes(ctx, student); n.CGPA != "3.71" || len(n.Rows) != 1 {
		t.Fatalf("notes: %+v", n)
	}
	if n, _ := s.MyNotes(ctx, other); n.CGPA != "" || len(n.Rows) != 0 {
		t.Fatalf("other student sees notes: %+v", n)
	}
	if err := s.Delete(ctx, dev, p.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, dev, p.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}

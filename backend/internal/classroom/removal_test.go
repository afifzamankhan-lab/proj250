// Package classroom - Authored by Afif Zaman Khan (2023331020)
package classroom

import (
	"context"
	"errors"
	"testing"
)

func TestTeacherRemovesStudentFromCourse(t *testing.T) {
	ctx := context.Background()
	s := newTestService()
	s.SetRemovals(NewMemoryRemovalStore(""))
	const dsa = "cse3163-2023"

	// Another teacher, a student, or a reg no from another batch is refused.
	if err := s.SetStudentRemoved(ctx, webTeacher, dsa, "2023331088", true); !errors.Is(err, ErrNotYourCourse) {
		t.Fatalf("other teacher: want ErrNotYourCourse, got %v", err)
	}
	if err := s.SetStudentRemoved(ctx, afif, dsa, "2023331088", true); !errors.Is(err, ErrNotYourCourse) {
		t.Fatalf("student: want ErrNotYourCourse, got %v", err)
	}
	if err := s.SetStudentRemoved(ctx, dsaTeacher, dsa, "2022331020", true); !errors.Is(err, ErrNotInBatch) {
		t.Fatalf("other batch: want ErrNotInBatch, got %v", err)
	}

	// The DSA teacher removes Usama.
	if err := s.SetStudentRemoved(ctx, dsaTeacher, dsa, "2023331088", true); err != nil {
		t.Fatal(err)
	}
	r, err := s.Roster(ctx, dsaTeacher, dsa, "2026-12-03")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Students) != 2 || len(r.Removed) != 1 || r.Removed[0].RegNo != "2023331088" {
		t.Fatalf("roster: %d students, removed %+v", len(r.Students), r.Removed)
	}
	// Usama cannot be marked present any more, and DSA is gone from his My Class.
	if _, err := s.MarkAttendance(ctx, dsaTeacher, dsa, MarkRequest{Date: "2026-12-03", Present: []string{"2023331088"}}); !errors.Is(err, ErrUnknownStudent) {
		t.Fatalf("removed student marked: %v", err)
	}
	ov, err := s.StudentOverview(ctx, usama)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range ov.Courses {
		if c.Offering.ID == dsa {
			t.Fatal("removed course still on the student's My Class")
		}
	}

	// Added back: he is in the class list again.
	if err := s.SetStudentRemoved(ctx, dsaTeacher, dsa, "2023331088", false); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.Roster(ctx, dsaTeacher, dsa, "2026-12-03"); len(r.Students) != 3 || len(r.Removed) != 0 {
		t.Fatalf("after restore: %d students, %d removed", len(r.Students), len(r.Removed))
	}
}

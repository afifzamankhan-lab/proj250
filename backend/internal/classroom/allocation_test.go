package classroom

import (
	"context"
	"errors"
	"testing"
)

// The developer moves a course to a new teacher; the old teacher loses it.
func TestDeveloperAllocatesCourse(t *testing.T) {
	ctx := context.Background()
	s := newTestService()
	s.SetAllocations(NewMemoryAllocationStore(""), func(context.Context) ([]Teacher, error) {
		return []Teacher{{Email: "fif.cse23@sust.edu", Name: "Kabir"}}, nil
	})
	dev := Caller{UserID: "a1", Role: "admin"}
	course := s.TeacherOfferings(dsaTeacher)[0].ID // a course of Dr. Rahman

	if err := s.Allocate(ctx, dsaTeacher, course, "fif.cse23@sust.edu"); !errors.Is(err, ErrNotDeveloper) {
		t.Fatalf("teacher must not allocate: %v", err)
	}
	if err := s.Allocate(ctx, dev, course, "stranger@gmail.com"); !errors.Is(err, ErrUnknownTeacher) {
		t.Fatalf("unknown teacher: %v", err)
	}
	if err := s.Allocate(ctx, dev, course, "FIF.cse23@sust.edu"); err != nil {
		t.Fatal(err)
	}
	v, err := s.Allocations(ctx, dev)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range v.Courses {
		if row.ID == course && row.TeacherEmailShown != "fif.cse23@sust.edu" {
			t.Fatalf("course still with %q", row.TeacherEmailShown)
		}
	}
	for _, o := range s.TeacherOfferings(dsaTeacher) {
		if o.ID == course {
			t.Fatal("old teacher still sees the course")
		}
	}
	found := false
	for _, o := range s.TeacherOfferings(webTeacher) {
		found = found || o.ID == course
	}
	if !found {
		t.Fatal("new teacher does not see the course")
	}
}

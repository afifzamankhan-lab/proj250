// Package classroom - Authored by Afif Zaman Khan (2023331020) - Day 7
package classroom

import (
	"context"
	"errors"
	"testing"
	"time"
)

var (
	dsaTeacher = Caller{UserID: "t1", Role: "teacher", Email: "rahman.dsa@sust.edu", Name: "Dr. Rahman"}
	webTeacher = Caller{UserID: "t2", Role: "teacher", Email: "kabir.web@sust.edu", Name: "Kabir"}
	afif       = Caller{UserID: "s1", Role: "student", RegNo: "2023331020"}
	usama      = Caller{UserID: "s2", Role: "student", RegNo: "2023331088"}
)

func newTestService() *Service {
	roster := func(_ context.Context, batch string) ([]Student, error) {
		if batch == "2023" {
			return []Student{{"2023331020", "Afif"}, {"2023331088", "Usama"}, {"2023331019", "Tanvir"}}, nil
		}
		return nil, nil
	}
	s := NewService(NewMemoryStore(""), DefaultOfferings, roster)
	fixed := time.Date(2026, 12, 3, 10, 0, 0, 0, dhaka) // a Thursday
	s.now = func() time.Time { return fixed }
	return s
}

func TestTeacherSeesOnlyOwnCourses(t *testing.T) {
	s := newTestService()
	for _, o := range s.TeacherOfferings(dsaTeacher) {
		if o.TeacherEmail != dsaTeacher.Email {
			t.Fatalf("DSA teacher got someone else's course %s", o.ID)
		}
	}
	if got := s.TeacherOfferings(afif); len(got) != 0 {
		t.Fatalf("student must see no teacher courses, got %d", len(got))
	}
}

func TestOtherTeacherCannotMarkMyCourse(t *testing.T) {
	s := newTestService()
	_, err := s.MarkAttendance(context.Background(), webTeacher, "cse2257-2023", MarkRequest{Date: "2026-12-03"})
	if !errors.Is(err, ErrNotYourCourse) {
		t.Fatalf("expected ErrNotYourCourse, got %v", err)
	}
	if _, err := s.MarkAttendance(context.Background(), afif, "cse2257-2023", MarkRequest{Date: "2026-12-03"}); !errors.Is(err, ErrNotYourCourse) {
		t.Fatalf("a student must not mark attendance, got %v", err)
	}
}

func TestMarkAttendanceValidation(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	cases := []struct {
		req  MarkRequest
		want error
	}{
		{MarkRequest{Date: "03-12-2026"}, ErrBadDate},
		{MarkRequest{Date: "2026-12-04"}, ErrFutureDate},
		{MarkRequest{Date: "2026-11-01"}, ErrTooOld},
		{MarkRequest{Date: "2026-12-03", Present: []string{"2022331020"}}, ErrUnknownStudent},
		{MarkRequest{Date: "2026-12-03", Present: []string{"2023331020", "2023331020"}}, ErrDuplicateReg},
	}
	for _, c := range cases {
		if _, err := s.MarkAttendance(ctx, dsaTeacher, "cse2257-2023", c.req); !errors.Is(err, c.want) {
			t.Errorf("%+v: expected %v, got %v", c.req, c.want, err)
		}
	}
}

func TestMarkWholeClassAndStudentView(t *testing.T) {
	s := newTestService()
	ctx := context.Background()

	res, err := s.MarkAttendance(ctx, dsaTeacher, "cse2257-2023", MarkRequest{Date: "2026-12-02", Present: []string{"2023331020", "2023331019"}})
	if err != nil || res.PresentCount != 2 || res.AbsentCount != 1 || res.Updated {
		t.Fatalf("first mark wrong: %+v %v", res, err)
	}
	// Same day again = correction, not a second class.
	res, err = s.MarkAttendance(ctx, dsaTeacher, "cse2257-2023", MarkRequest{Date: "2026-12-02", Present: []string{"2023331020"}})
	if err != nil || !res.Updated || res.AbsentCount != 2 {
		t.Fatalf("correction wrong: %+v %v", res, err)
	}
	if _, err := s.MarkAttendance(ctx, dsaTeacher, "cse2257-2023", MarkRequest{Date: "2026-12-03", Present: []string{"2023331020", "2023331088"}}); err != nil {
		t.Fatal(err)
	}

	ov, err := s.StudentOverview(ctx, usama)
	if err != nil {
		t.Fatal(err)
	}
	var dsa CourseSummary
	for _, c := range ov.Courses {
		if c.Offering.ID == "cse2257-2023" {
			dsa = c
		}
	}
	if dsa.Held != 2 || dsa.Attended != 1 || dsa.Percentage != 50 || dsa.Status != "DIS_COLLEGIATE" {
		t.Fatalf("Usama DSA summary wrong: %+v", dsa)
	}
	if len(dsa.Recent) != 2 || dsa.Recent[0].Date != "2026-12-03" || !dsa.Recent[0].Present {
		t.Fatalf("recent days should be newest first: %+v", dsa.Recent)
	}

	rep, err := s.Report(ctx, dsaTeacher, "cse2257-2023")
	if err != nil || rep.ClassesHeld != 2 || rep.AtRisk != 2 || rep.Students[0].Percentage > rep.Students[2].Percentage {
		t.Fatalf("report wrong: %+v %v", rep, err)
	}
}

func TestOnlyStudentsHaveOverview(t *testing.T) {
	s := newTestService()
	if _, err := s.StudentOverview(context.Background(), dsaTeacher); !errors.Is(err, ErrNotStudent) {
		t.Fatalf("expected ErrNotStudent, got %v", err)
	}
}

func TestPostsReachOnlyThatBatch(t *testing.T) {
	s := newTestService()
	ctx := context.Background()
	req := PostRequest{Kind: "Viva", Title: "DSA Lab Viva", Details: "Viva on stacks and queues in Lab 630.", DueDate: "2026-12-10"}

	if _, err := s.CreatePost(ctx, dsaTeacher, "cse2257-2023", PostRequest{Kind: "Party", Title: req.Title, Details: req.Details}); !errors.Is(err, ErrInvalidKind) {
		t.Fatalf("expected ErrInvalidKind, got %v", err)
	}
	if _, err := s.CreatePost(ctx, dsaTeacher, "cse2257-2023", PostRequest{Kind: "Viva", Title: req.Title, Details: req.Details, DueDate: "2026-11-01"}); !errors.Is(err, ErrInvalidDueDate) {
		t.Fatalf("expected ErrInvalidDueDate, got %v", err)
	}
	p, err := s.CreatePost(ctx, dsaTeacher, "cse2257-2023", req)
	if err != nil {
		t.Fatal(err)
	}
	ov, _ := s.StudentOverview(ctx, afif)
	if len(ov.Posts) != 1 || ov.Posts[0].Title != "DSA Lab Viva" {
		t.Fatalf("batch 2023 student should see the viva: %+v", ov.Posts)
	}
	other, _ := s.StudentOverview(ctx, Caller{Role: "student", RegNo: "2025331011"})
	if len(other.Posts) != 0 {
		t.Fatalf("batch 2025 must not see batch 2023 posts")
	}
	if err := s.DeletePost(ctx, webTeacher, p.ID); !errors.Is(err, ErrCannotDeletePost) {
		t.Fatalf("another teacher must not delete it, got %v", err)
	}
	if err := s.DeletePost(ctx, dsaTeacher, p.ID); err != nil {
		t.Fatal(err)
	}
}

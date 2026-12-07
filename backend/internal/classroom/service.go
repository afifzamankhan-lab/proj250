// Package classroom - Authored by Afif Zaman Khan (2023331020) - Day 7
package classroom

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"sust-cse-portal/internal/attendance"
)

var (
	ErrNoOffering       = errors.New("course not found")
	ErrNotYourCourse    = errors.New("you are not the teacher of this course")
	ErrNotStudent       = errors.New("only students have an attendance record")
	ErrBadDate          = errors.New("date must look like 2026-12-03")
	ErrFutureDate       = errors.New("attendance cannot be taken for a future date")
	ErrTooOld           = errors.New("attendance can only be taken or corrected for the last 14 days")
	ErrUnknownStudent   = errors.New("present list has a reg no that is not in this class")
	ErrDuplicateReg     = errors.New("present list has the same reg no twice")
	ErrEmptyRoster      = errors.New("no registered students in this batch yet")
	ErrInvalidKind      = errors.New("kind must be one of: Assignment, Class Test, Quiz, Lab Practical, Viva, Presentation, Lab Report")
	ErrInvalidTitle     = errors.New("title must be between 5 and 120 characters")
	ErrInvalidDetails   = errors.New("details must be between 10 and 1500 characters")
	ErrInvalidDueDate   = errors.New("due date must be between today and 90 days from now")
	ErrCannotDeletePost = errors.New("you can only delete updates of your own courses")
)

const (
	EditWindowDays = 14 // a teacher may correct attendance up to 14 days back
	postFeedLimit  = 40
	recentDays     = 8
)

// Bangladesh time (UTC+6). A fixed zone works even on servers with no tz database.
var dhaka = time.FixedZone("BDT", 6*60*60)

// RosterFunc returns the registered students of one batch (from the auth store).
type RosterFunc func(ctx context.Context, batch string) ([]Student, error)

type Service struct {
	store     Store
	offerings []Offering
	roster    RosterFunc
	now       func() time.Time // replaced in tests
	alloc     *allocState      // Afif: course allocation by the developer (optional)
	removals  RemovalStore     // Afif: students removed from a course (optional)
}

func NewService(store Store, offerings []Offering, roster RosterFunc) *Service {
	return &Service{store: store, offerings: offerings, roster: roster, now: time.Now}
}

func isStaff(role string) bool { return role == "teacher" || role == "admin" }

func batchOf(regNo string) string {
	if len(regNo) >= 4 {
		return regNo[:4]
	}
	return ""
}

func (s *Service) today() string { return s.now().In(dhaka).Format("2006-01-02") }

// ─── Teacher side ────────────────────────────────────────────────────────────

// TeacherOfferings: a teacher sees only their own courses; an admin sees all.
func (s *Service) TeacherOfferings(c Caller) []Offering {
	out := []Offering{}
	for _, o := range s.currentOfferings() {
		if c.Role == "admin" || (c.Role == "teacher" && strings.EqualFold(o.TeacherEmail, c.Email)) {
			out = append(out, o)
		}
	}
	return out
}

// ownedOffering is the object-level RBAC check used by every teacher action:
// being a "teacher" is not enough, you must be THE teacher of this course.
func (s *Service) ownedOffering(c Caller, id string) (Offering, error) {
	for _, o := range s.currentOfferings() {
		if o.ID == id {
			if c.Role == "admin" || (c.Role == "teacher" && c.Email != "" && strings.EqualFold(o.TeacherEmail, c.Email)) {
				return o, nil
			}
			return Offering{}, ErrNotYourCourse
		}
	}
	return Offering{}, ErrNoOffering
}

// checkDate allows today and the last 14 days only.
func (s *Service) checkDate(date string) error {
	d, err := time.ParseInLocation("2006-01-02", date, dhaka)
	if err != nil {
		return ErrBadDate
	}
	today, _ := time.ParseInLocation("2006-01-02", s.today(), dhaka)
	if d.After(today) {
		return ErrFutureDate
	}
	if today.Sub(d) > EditWindowDays*24*time.Hour {
		return ErrTooOld
	}
	return nil
}

// Roster returns the class list for a date, with ticks if that day was already marked.
func (s *Service) Roster(ctx context.Context, c Caller, offeringID, date string) (*RosterView, error) {
	o, err := s.ownedOffering(c, offeringID)
	if err != nil {
		return nil, err
	}
	if date == "" {
		date = s.today()
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return nil, ErrBadDate
	}
	students, removed, err := s.courseStudents(ctx, o)
	if err != nil {
		return nil, err
	}
	sessions, err := s.store.Sessions(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	view := &RosterView{Offering: o, Date: date, Students: []RosterEntry{}, Removed: []RosterEntry{}}
	for _, st := range removed {
		view.Removed = append(view.Removed, RosterEntry{RegNo: st.RegNo, Name: st.Name})
	}
	present := map[string]bool{}
	for _, sess := range sessions {
		if sess.Date == date {
			view.AlreadyMarked = true
			for _, r := range sess.Present {
				present[r] = true
			}
		}
	}
	for _, st := range students {
		// New day: everyone starts ticked "present", the teacher unticks the absent ones.
		view.Students = append(view.Students, RosterEntry{RegNo: st.RegNo, Name: st.Name,
			Present: !view.AlreadyMarked || present[st.RegNo]})
	}
	return view, nil
}

// MarkAttendance saves the attendance of the WHOLE class for one day in one request.
func (s *Service) MarkAttendance(ctx context.Context, c Caller, offeringID string, req MarkRequest) (*MarkResult, error) {
	o, err := s.ownedOffering(c, offeringID)
	if err != nil {
		return nil, err
	}
	date := strings.TrimSpace(req.Date)
	if err := s.checkDate(date); err != nil {
		return nil, err
	}
	students, _, err := s.courseStudents(ctx, o)
	if err != nil {
		return nil, err
	}
	if len(students) == 0 {
		return nil, ErrEmptyRoster
	}

	inClass := map[string]bool{}
	for _, st := range students {
		inClass[st.RegNo] = true
	}
	// Every reg no sent by the browser must really be in this batch.
	// This stops marking a fake roll or a student of another batch.
	presentSet := map[string]bool{}
	for _, reg := range req.Present {
		reg = strings.TrimSpace(reg)
		if !inClass[reg] {
			return nil, ErrUnknownStudent
		}
		if presentSet[reg] {
			return nil, ErrDuplicateReg
		}
		presentSet[reg] = true
	}

	sess := Session{OfferingID: o.ID, Date: date, MarkedByName: c.Name, MarkedAt: s.now(),
		Present: []string{}, Absent: []string{}}
	for _, st := range students {
		if presentSet[st.RegNo] {
			sess.Present = append(sess.Present, st.RegNo)
		} else {
			sess.Absent = append(sess.Absent, st.RegNo)
		}
	}

	existing, err := s.store.Sessions(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	updated := false
	for _, e := range existing {
		if e.Date == date {
			updated = true
		}
	}
	if err := s.store.SaveSession(ctx, sess); err != nil {
		return nil, err
	}
	return &MarkResult{Date: date, PresentCount: len(sess.Present), AbsentCount: len(sess.Absent), Updated: updated}, nil
}

// percent rounds to one decimal place, e.g. 83.3
func percent(attended, held int) float64 {
	if held == 0 {
		return 0
	}
	return math.Round(float64(attended)/float64(held)*1000) / 10
}

// Report: per-student attendance of one course, lowest percentage first,
// so the teacher sees the students at risk (< 75%) on top.
func (s *Service) Report(ctx context.Context, c Caller, offeringID string) (*Report, error) {
	o, err := s.ownedOffering(c, offeringID)
	if err != nil {
		return nil, err
	}
	students, _, err := s.courseStudents(ctx, o)
	if err != nil {
		return nil, err
	}
	sessions, err := s.store.Sessions(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	attended := map[string]int{}
	rep := &Report{Offering: o, ClassesHeld: len(sessions), SessionDates: []string{}, Students: []StudentStat{}}
	for _, sess := range sessions {
		rep.SessionDates = append(rep.SessionDates, sess.Date)
		for _, r := range sess.Present {
			attended[r]++
		}
	}
	for _, st := range students {
		pct := percent(attended[st.RegNo], len(sessions))
		status := string(attendance.ClassifyStatus(pct))
		if len(sessions) == 0 {
			status = "NO_CLASSES_YET"
		} else if pct < 75 {
			rep.AtRisk++
		}
		rep.Students = append(rep.Students, StudentStat{RegNo: st.RegNo, Name: st.Name,
			Attended: attended[st.RegNo], Held: len(sessions), Percentage: pct, Status: status})
	}
	sort.SliceStable(rep.Students, func(i, j int) bool { return rep.Students[i].Percentage < rep.Students[j].Percentage })

	rep.Posts, err = s.store.Posts(ctx, []string{o.ID}, postFeedLimit)
	if rep.Posts == nil {
		rep.Posts = []Post{}
	}
	return rep, err
}

// CreatePost pushes an assignment / class test / viva... to every student of the course.
func (s *Service) CreatePost(ctx context.Context, c Caller, offeringID string, req PostRequest) (*Post, error) {
	o, err := s.ownedOffering(c, offeringID)
	if err != nil {
		return nil, err
	}
	title := cleanText(req.Title, false)
	details := cleanText(req.Details, true)
	due := strings.TrimSpace(req.DueDate)

	if !contains(PostKinds, req.Kind) {
		return nil, ErrInvalidKind
	}
	if n := utf8.RuneCountInString(title); n < 5 || n > 120 {
		return nil, ErrInvalidTitle
	}
	if n := utf8.RuneCountInString(details); n < 10 || n > 1500 {
		return nil, ErrInvalidDetails
	}
	if due != "" {
		d, err := time.ParseInLocation("2006-01-02", due, dhaka)
		today, _ := time.ParseInLocation("2006-01-02", s.today(), dhaka)
		if err != nil || d.Before(today) || d.Sub(today) > 90*24*time.Hour {
			return nil, ErrInvalidDueDate
		}
	}

	p := &Post{OfferingID: o.ID, CourseCode: o.CourseCode, CourseTitle: o.CourseTitle, Kind: req.Kind,
		Title: title, Details: details, DueDate: due, AuthorID: c.UserID, AuthorName: c.Name}
	if err := s.store.CreatePost(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// DeletePost: only the teacher of that course (or an admin) can remove it.
func (s *Service) DeletePost(ctx context.Context, c Caller, postID string) error {
	p, err := s.store.FindPost(ctx, postID)
	if err != nil {
		return err
	}
	if _, err := s.ownedOffering(c, p.OfferingID); err != nil {
		return ErrCannotDeletePost
	}
	return s.store.DeletePost(ctx, postID)
}

// ─── Student side ────────────────────────────────────────────────────────────

// StudentOverview: the logged-in student's own attendance in every course of
// their batch, plus the updates their teachers pushed. The reg no comes from
// the JWT, and only THIS student's marks are returned (never classmates').
func (s *Service) StudentOverview(ctx context.Context, c Caller) (*StudentOverview, error) {
	if c.Role != "student" || c.RegNo == "" {
		return nil, ErrNotStudent
	}
	batch := batchOf(c.RegNo)
	ov := &StudentOverview{RegNo: c.RegNo, Batch: batch, Courses: []CourseSummary{}, Posts: []Post{}}

	gone, err := s.removedFrom(ctx)
	if err != nil {
		return nil, err
	}
	var ids []string
	totalHeld, totalAttended := 0, 0
	for _, o := range s.currentOfferings() {
		if o.Batch != batch || gone[o.ID][c.RegNo] { // removed by the teacher: not their course
			continue
		}
		ids = append(ids, o.ID)
		sessions, err := s.store.Sessions(ctx, o.ID)
		if err != nil {
			return nil, err
		}
		cs := CourseSummary{Offering: o, Recent: []DayMark{}}
		for i := len(sessions) - 1; i >= 0; i-- { // newest first
			sess := sessions[i]
			present := contains(sess.Present, c.RegNo)
			if !present && !contains(sess.Absent, c.RegNo) {
				continue // student registered after this class: not counted
			}
			cs.Held++
			if present {
				cs.Attended++
			}
			if len(cs.Recent) < recentDays {
				cs.Recent = append(cs.Recent, DayMark{Date: sess.Date, Present: present})
			}
		}
		cs.Percentage = percent(cs.Attended, cs.Held)
		if cs.Held == 0 {
			cs.Status = "NO_CLASSES_YET"
		} else {
			cs.Status = string(attendance.ClassifyStatus(cs.Percentage))
			cs.SafeBunks = attendance.ComputeSafeBunks(cs.Attended, cs.Held)
			cs.NeededToPass = attendance.ComputeNeededClasses(cs.Attended, cs.Held)
		}
		totalHeld += cs.Held
		totalAttended += cs.Attended
		ov.Courses = append(ov.Courses, cs)
	}
	ov.OverallPercent = percent(totalAttended, totalHeld)
	ov.OverallStatus = "NO_CLASSES_YET"
	if totalHeld > 0 {
		ov.OverallStatus = string(attendance.ClassifyStatus(ov.OverallPercent))
	}
	if len(ids) > 0 {
		posts, err := s.store.Posts(ctx, ids, postFeedLimit)
		if err != nil {
			return nil, err
		}
		if posts != nil {
			ov.Posts = posts
		}
	}
	return ov, nil
}

// ─── helpers ─────────────────────────────────────────────────────────────────

// cleanText trims spaces and removes invisible control characters.
// React escapes HTML when rendering, so "<script>" is shown as text, never run.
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

// SeedDemoData adds a few past class days and two teacher updates for batch 2023
// when the store is empty, so the student and teacher panels never look blank.
func (s *Service) SeedDemoData(ctx context.Context) {
	if existing, err := s.store.Sessions(ctx, "cse2257-2023"); err != nil || len(existing) > 0 {
		return
	}
	students, err := s.roster(ctx, "2023")
	if err != nil || len(students) == 0 {
		return
	}
	today, _ := time.ParseInLocation("2006-01-02", s.today(), dhaka)
	for _, id := range []string{"cse2257-2023", "cse2234-2023"} {
		o, _ := s.ownedOffering(Caller{Role: "admin"}, id)
		day := 0
		for back := 1; day < 6 && back < 30; back++ {
			d := today.AddDate(0, 0, -back)
			if d.Weekday() == time.Friday || d.Weekday() == time.Saturday { // SUST weekend
				continue
			}
			sess := Session{OfferingID: id, Date: d.Format("2006-01-02"), MarkedByName: o.TeacherName,
				MarkedAt: d, Present: []string{}, Absent: []string{}}
			for i, st := range students {
				if (i+day)%5 == 4 { // a predictable few absences
					sess.Absent = append(sess.Absent, st.RegNo)
				} else {
					sess.Present = append(sess.Present, st.RegNo)
				}
			}
			_ = s.store.SaveSession(ctx, sess)
			day++
		}
	}
	due := today.AddDate(0, 0, 5).Format("2006-01-02")
	demo := []Post{
		{OfferingID: "cse2257-2023", Kind: "Class Test", Title: "CT-2: Trees, Heaps and Hashing", DueDate: due,
			Details: "Class Test 2 will be held in Room 303 during the regular class hour. Syllabus: BST, AVL rotation, binary heap and hashing."},
		{OfferingID: "cse2234-2023", Kind: "Lab Practical", Title: "SQL Joins Lab Practical", DueDate: today.AddDate(0, 0, 3).Format("2006-01-02"),
			Details: "Individual lab practical in Lab 304. Bring your ER diagram; you will write JOIN and GROUP BY queries on the given schema."},
	}
	for _, p := range demo {
		o, _ := s.ownedOffering(Caller{Role: "admin"}, p.OfferingID)
		p.CourseCode, p.CourseTitle, p.AuthorName = o.CourseCode, o.CourseTitle, o.TeacherName
		_ = s.store.CreatePost(ctx, &p)
	}
}

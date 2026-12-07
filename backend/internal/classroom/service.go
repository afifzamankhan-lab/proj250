// Package classroom - Afif Zaman Khan (2023331020), Day 7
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
	EditWindowDays = 14 // teacher 14 din age porjonto attendance thik korte pare
	postFeedLimit  = 40
	recentDays     = 8
)

// Bangladesh time (UTC+6). fixed zone, tz database na thaka server eo chole.
var dhaka = time.FixedZone("BDT", 6*60*60)

// RosterFunc: ekta batch er register kora student (auth store theke).
type RosterFunc func(ctx context.Context, batch string) ([]Student, error)

type Service struct {
	store     Store
	offerings []Offering
	roster    RosterFunc
	now       func() time.Time // test e bodle dei
	alloc     *allocState      // Afif: developer er course allocation (optional)
	removals  RemovalStore     // Afif: course theke sorano student (optional)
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

// --- teacher er dik ---

// TeacherOfferings: teacher shudhu nijer course dekhe; admin sob.
func (s *Service) TeacherOfferings(c Caller) []Offering {
	out := []Offering{}
	for _, o := range s.currentOfferings() {
		if c.Role == "admin" || (c.Role == "teacher" && strings.EqualFold(o.TeacherEmail, c.Email)) {
			out = append(out, o)
		}
	}
	return out
}

// ownedOffering: protita teacher kaj e ei check: shudhu "teacher"
// holei hobe na, ei course er TEACHER hote hobe.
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

// checkDate: shudhu aj ar gotho 14 din.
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

// Roster: ek tarikh er class list, oi din age neya hole tick shoho.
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
		// notun din: shobai "present" tick diye shuru, teacher absent der tick tule dey.
		view.Students = append(view.Students, RosterEntry{RegNo: st.RegNo, Name: st.Name,
			Present: !view.AlreadyMarked || present[st.RegNo]})
	}
	return view, nil
}

// MarkAttendance: ek request e ekdin er PURO class er attendance save kore.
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
	// browser er pathano protita reg no ashlei ei batch er hote hobe.
	// eta bhuya roll ba onno batch er student ke mark kora atkay.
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

// percent: ek doshomik ghor porjonto round, jemon 83.3
func percent(attended, held int) float64 {
	if held == 0 {
		return 0
	}
	return math.Round(float64(attended)/float64(held)*1000) / 10
}

// Report: ekta course e protita student er attendance, kom % age,
// tai jhuki te thaka student (< 75%) upore dekhe teacher.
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

// CreatePost: course er sob student ke assignment / class test / viva... pathay.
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

// DeletePost: shudhu oi course er teacher (ba admin) muchte pare.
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

// --- student er dik ---

// StudentOverview: login kora student er nijer batch er protita course e
// tar attendance, ar teacher der pathano update. reg no ashe JWT theke,
// ar shudhu EI student er mark dey (classmate der kokhono na).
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
		if o.Batch != batch || gone[o.ID][c.RegNo] { // teacher soraise: tar course na
			continue
		}
		ids = append(ids, o.ID)
		sessions, err := s.store.Sessions(ctx, o.ID)
		if err != nil {
			return nil, err
		}
		cs := CourseSummary{Offering: o, Recent: []DayMark{}}
		for i := len(sessions) - 1; i >= 0; i-- { // notun gula age
			sess := sessions[i]
			present := contains(sess.Present, c.RegNo)
			if !present && !contains(sess.Absent, c.RegNo) {
				continue // ei class er pore register korse: hisab e dhori na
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

// --- helper ---

// cleanText: space bad dey ar invisible control character muche.
// React render e HTML escape kore, tai "<script>" lekha hisabe dekhay, chole na.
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

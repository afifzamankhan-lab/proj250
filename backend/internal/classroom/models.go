// Package classroom - Authored by Afif Zaman Khan (2023331020) - Day 7
// Teacher Panel: a teacher takes attendance for the whole class at once and
// pushes Assignment / Class Test / Viva / Lab Practical updates to the class.
// Student Panel: each student sees their own attendance and their class updates.
package classroom

import "time"

// Offering = one course taught by one teacher to one batch.
// Example: "CSE 0612 3163" (Database System) for batch 2023, taught by hac.cse23@sust.edu.
type Offering struct {
	ID           string `json:"id"`
	CourseCode   string `json:"course_code"`
	CourseTitle  string `json:"course_title"`
	Batch        string `json:"batch"`
	Kind         string `json:"kind"` // "theory" or "lab"
	TeacherEmail string `json:"-"`    // used for the ownership check, never sent to the browser
	TeacherName  string `json:"teacher_name"`
}

// Session = attendance of one class day. Every student of the batch is either
// in Present or in Absent.
type Session struct {
	OfferingID   string    `json:"offering_id"`
	Date         string    `json:"date"` // YYYY-MM-DD
	Present      []string  `json:"present"`
	Absent       []string  `json:"absent"`
	MarkedByName string    `json:"marked_by_name"`
	MarkedAt     time.Time `json:"marked_at"`
}

// Post = something a teacher pushes to the whole class (assignment, class test, viva...).
type Post struct {
	ID          string    `json:"id"`
	OfferingID  string    `json:"offering_id"`
	CourseCode  string    `json:"course_code"`
	CourseTitle string    `json:"course_title"`
	Kind        string    `json:"kind"`
	Title       string    `json:"title"`
	Details     string    `json:"details"`
	DueDate     string    `json:"due_date"` // YYYY-MM-DD or ""
	AuthorID    string    `json:"-"`
	AuthorName  string    `json:"author_name"`
	CreatedAt   time.Time `json:"created_at"`
}

// PostKinds are the only allowed kinds of teacher pushes.
var PostKinds = []string{"Assignment", "Class Test", "Quiz", "Lab Practical", "Viva", "Presentation", "Lab Report"}

// Caller is who is making the request. UserID/Role/RegNo come from the verified
// JWT; Email/Name are looked up from the database with that UserID.
type Caller struct {
	UserID string
	Role   string
	RegNo  string
	Email  string
	Name   string
}

// Student is one row of a class roster.
type Student struct {
	RegNo string `json:"reg_no"`
	Name  string `json:"name"`
}

// ─── Requests ────────────────────────────────────────────────────────────────

// MarkRequest: the teacher sends ONLY the reg nos who are present.
// Everyone else in the roster is saved as absent.
type MarkRequest struct {
	Date    string   `json:"date"`
	Present []string `json:"present"`
}

type PostRequest struct {
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Details string `json:"details"`
	DueDate string `json:"due_date"`
}

// ─── Responses ───────────────────────────────────────────────────────────────

type RosterEntry struct {
	RegNo   string `json:"reg_no"`
	Name    string `json:"name"`
	Present bool   `json:"present"`
}

type RosterView struct {
	Offering      Offering      `json:"offering"`
	Date          string        `json:"date"`
	AlreadyMarked bool          `json:"already_marked"`
	Students      []RosterEntry `json:"students"`
	Removed       []RosterEntry `json:"removed"` // removed by the teacher (did not register)
}

type MarkResult struct {
	Date         string `json:"date"`
	PresentCount int    `json:"present_count"`
	AbsentCount  int    `json:"absent_count"`
	Updated      bool   `json:"updated"` // true if this date was already marked before
}

// StudentStat is one student's attendance in one course (teacher report).
type StudentStat struct {
	RegNo      string  `json:"reg_no"`
	Name       string  `json:"name"`
	Attended   int     `json:"attended"`
	Held       int     `json:"held"`
	Percentage float64 `json:"percentage"`
	Status     string  `json:"status"`
}

type Report struct {
	Offering     Offering      `json:"offering"`
	ClassesHeld  int           `json:"classes_held"`
	SessionDates []string      `json:"session_dates"`
	AtRisk       int           `json:"at_risk"` // students below 75%
	Students     []StudentStat `json:"students"`
	Posts        []Post        `json:"posts"`
}

// DayMark is one class day for the logged-in student: was I present?
type DayMark struct {
	Date    string `json:"date"`
	Present bool   `json:"present"`
}

type CourseSummary struct {
	Offering     Offering  `json:"offering"`
	Held         int       `json:"held"`
	Attended     int       `json:"attended"`
	Percentage   float64   `json:"percentage"`
	Status       string    `json:"status"`
	SafeBunks    int       `json:"safe_bunks"`
	NeededToPass int       `json:"needed_to_pass"`
	Recent       []DayMark `json:"recent"` // newest first
}

type StudentOverview struct {
	RegNo          string          `json:"reg_no"`
	Batch          string          `json:"batch"`
	OverallPercent float64         `json:"overall_percentage"`
	OverallStatus  string          `json:"overall_status"`
	Courses        []CourseSummary `json:"courses"`
	Posts          []Post          `json:"posts"`
}

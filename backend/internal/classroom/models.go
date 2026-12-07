// Package classroom - Afif Zaman Khan (2023331020), Day 7
// Teacher Panel: teacher ekbare puro class er attendance ney ar class e
// Assignment / Class Test / Viva / Lab Practical er update pathay.
// student panel: protita student nijer attendance ar class er update dekhe.
package classroom

import "time"

// Offering = ekjon teacher ekta batch ke ekta course poray.
// jemon: batch 2023 er "CSE 0612 3163" (Database System), poray hac.cse23@sust.edu.
type Offering struct {
	ID           string `json:"id"`
	CourseCode   string `json:"course_code"`
	CourseTitle  string `json:"course_title"`
	Batch        string `json:"batch"`
	Kind         string `json:"kind"` // "theory" ba "lab"
	TeacherEmail string `json:"-"`    // course kar sheta check er jonno, browser e kokhono pathai na
	TeacherName  string `json:"teacher_name"`
}

// Session = ekdin er class er attendance. batch er protita student hoy
// Present e noyto Absent e.
type Session struct {
	OfferingID   string    `json:"offering_id"`
	Date         string    `json:"date"` // YYYY-MM-DD
	Present      []string  `json:"present"`
	Absent       []string  `json:"absent"`
	MarkedByName string    `json:"marked_by_name"`
	MarkedAt     time.Time `json:"marked_at"`
}

// Post = teacher puro class ke ja pathay (assignment, class test, viva...).
type Post struct {
	ID          string    `json:"id"`
	OfferingID  string    `json:"offering_id"`
	CourseCode  string    `json:"course_code"`
	CourseTitle string    `json:"course_title"`
	Kind        string    `json:"kind"`
	Title       string    `json:"title"`
	Details     string    `json:"details"`
	DueDate     string    `json:"due_date"` // YYYY-MM-DD ba ""
	AuthorID    string    `json:"-"`
	AuthorName  string    `json:"author_name"`
	CreatedAt   time.Time `json:"created_at"`
}

// PostKinds: teacher shudhu ei dhoron gula pathate pare.
var PostKinds = []string{"Assignment", "Class Test", "Quiz", "Lab Practical", "Viva", "Presentation", "Lab Report"}

// Caller: ke request korse. UserID/Role/RegNo verified JWT theke;
// Email/Name oi UserID diye database theke.
type Caller struct {
	UserID string
	Role   string
	RegNo  string
	Email  string
	Name   string
}

// Student: class list er ekta row.
type Student struct {
	RegNo string `json:"reg_no"`
	Name  string `json:"name"`
}

// --- request ---

// MarkRequest: teacher SHUDHU present der reg no pathay.
// list er baki sobai absent hisabe save hoy.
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

// --- response ---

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
	Removed       []RosterEntry `json:"removed"` // teacher soraise (register kore nai)
}

type MarkResult struct {
	Date         string `json:"date"`
	PresentCount int    `json:"present_count"`
	AbsentCount  int    `json:"absent_count"`
	Updated      bool   `json:"updated"` // oi tarikh e age attendance neya hoye thakle true
}

// StudentStat: ekta course e ekjon student er attendance (teacher report).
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
	AtRisk       int           `json:"at_risk"` // 75% er niche student
	Students     []StudentStat `json:"students"`
	Posts        []Post        `json:"posts"`
}

// DayMark: login kora student er ekdin er class: ami present chilam?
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
	Recent       []DayMark `json:"recent"` // notun gula age
}

type StudentOverview struct {
	RegNo          string          `json:"reg_no"`
	Batch          string          `json:"batch"`
	OverallPercent float64         `json:"overall_percentage"`
	OverallStatus  string          `json:"overall_status"`
	Courses        []CourseSummary `json:"courses"`
	Posts          []Post          `json:"posts"`
}

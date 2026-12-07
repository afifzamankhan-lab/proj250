package migrations

import _ "embed"

//go:embed 000001_init_schema.up.sql
var InitSchemaSQL string

// Day6SQL: sob jaygay IF NOT EXISTS, tai protibar start e chalano safe.
//
//go:embed 000003_day6_notices_password_reset.up.sql
var Day6SQL string

// Day7ClassroomSQL (Afif): class_attendance + class_posts table.
//
//go:embed 000004_day7_classroom.up.sql
var Day7ClassroomSQL string

// Day7LabsSQL (Usama): lab_bookings + discussion_messages table.
//
//go:embed 000005_day7_labs_discussion.up.sql
var Day7LabsSQL string

// StudentApprovalSQL (Afif): CR approval er jonno users.pending column.
//
//go:embed 000006_student_approval.up.sql
var StudentApprovalSQL string

// TeachersSQL (Afif): course allocation + SUST student email.
//
//go:embed 000007_teachers_student_email.up.sql
var TeachersSQL string

// CRElectionSQL (Usama): batch er CR ar CR election.
//
//go:embed 000008_cr_election.up.sql
var CRElectionSQL string

// CourseRemovalsSQL (Afif): teacher je student der course theke sorai.
//
//go:embed 000009_course_removals.up.sql
var CourseRemovalsSQL string

// RealCSE23SQL (Afif): asol CSE 23 roll number e demo password bondho.
//
//go:embed 000010_real_cse23_students.up.sql
var RealCSE23SQL string

// PublishedResultsSQL (Afif): result PDF link + student der nijer note.
//
//go:embed 000011_published_results.up.sql
var PublishedResultsSQL string

// OnlyCSE23SQL (Afif): onno batch er banano account ar banano teacher muche dey.
//
//go:embed 000012_only_cse23.up.sql
var OnlyCSE23SQL string

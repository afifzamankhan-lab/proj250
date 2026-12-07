package migrations

import _ "embed"

//go:embed 000001_init_schema.up.sql
var InitSchemaSQL string

// Day6SQL is idempotent (IF NOT EXISTS everywhere), so it is safe to run on every start.
//
//go:embed 000003_day6_notices_password_reset.up.sql
var Day6SQL string

// Day7ClassroomSQL (Afif): class_attendance + class_posts tables. Idempotent.
//
//go:embed 000004_day7_classroom.up.sql
var Day7ClassroomSQL string

// Day7LabsSQL (Usama): lab_bookings + discussion_messages tables. Idempotent.
//
//go:embed 000005_day7_labs_discussion.up.sql
var Day7LabsSQL string

// StudentApprovalSQL (Afif): users.pending column for CR approval. Idempotent.
//
//go:embed 000006_student_approval.up.sql
var StudentApprovalSQL string

// TeachersSQL (Afif): course allocation + SUST student emails. Idempotent.
//
//go:embed 000007_teachers_student_email.up.sql
var TeachersSQL string

// CRElectionSQL (Usama): batch CRs and CR elections. Idempotent.
//
//go:embed 000008_cr_election.up.sql
var CRElectionSQL string

// CourseRemovalsSQL (Afif): students a teacher removed from a course. Idempotent.
//
//go:embed 000009_course_removals.up.sql
var CourseRemovalsSQL string

// RealCSE23SQL (Afif): switch off the demo password on real CSE 23 roll numbers. Idempotent.
//
//go:embed 000010_real_cse23_students.up.sql
var RealCSE23SQL string

// PublishedResultsSQL (Afif): result PDF links + students' own result notes. Idempotent.
//
//go:embed 000011_published_results.up.sql
var PublishedResultsSQL string

// OnlyCSE23SQL (Afif): removes the made-up demo accounts of other batches and the invented teachers. Idempotent.
//
//go:embed 000012_only_cse23.up.sql
var OnlyCSE23SQL string

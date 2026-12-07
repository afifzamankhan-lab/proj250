// Package classroom - Authored by Afif Zaman Khan (2023331020) - Day 7
package classroom

// DefaultOfferings says which (demo) teacher teaches which course to which batch.
// The ownership check uses TeacherEmail: a teacher can only take attendance and
// push updates for the courses listed here under their own email.
var DefaultOfferings = []Offering{
	// Batch 2023, 3/1 semester (session 2023-24). The teachers here are the demo
	// accounts; the developer gives each course to the real (approved) teacher in
	// "Teachers & Courses", which overrides this list.
	{ID: "cse3163-2023", CourseCode: "CSE 0612 3163", CourseTitle: "Database System", Batch: "2023", Kind: "theory",
		TeacherEmail: "rahman.dsa@sust.edu", TeacherName: "Dr. Mahmudur Rahman"},
	{ID: "cse3164-2023", CourseCode: "CSE 0612 3164", CourseTitle: "Database System Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "rahman.dsa@sust.edu", TeacherName: "Dr. Mahmudur Rahman"},
	{ID: "cse3135-2023", CourseCode: "CSE 0613 3135", CourseTitle: "Operating System and System Programming", Batch: "2023", Kind: "theory",
		TeacherEmail: "nasrin.db@sust.edu", TeacherName: "Nasrin Akter"},
	{ID: "cse3136-2023", CourseCode: "CSE 0613 3136", CourseTitle: "Operating System and System Programming Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "nasrin.db@sust.edu", TeacherName: "Nasrin Akter"},
	{ID: "cse3141-2023", CourseCode: "CSE 0613 3141", CourseTitle: "Software Engineering and Design Patterns", Batch: "2023", Kind: "theory",
		TeacherEmail: "kabir.web@sust.edu", TeacherName: "Kabir Hossain"},
	{ID: "cse3142-2023", CourseCode: "CSE 0613 3142", CourseTitle: "Software Engineering and Design Patterns Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "kabir.web@sust.edu", TeacherName: "Kabir Hossain"},
	{ID: "cse3193-2023", CourseCode: "CSE 0619 3193", CourseTitle: "Artificial Intelligence", Batch: "2023", Kind: "theory",
		TeacherEmail: "rahman.dsa@sust.edu", TeacherName: "Dr. Mahmudur Rahman"},
	{ID: "cse3194-2023", CourseCode: "CSE 0619 3194", CourseTitle: "Artificial Intelligence Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "rahman.dsa@sust.edu", TeacherName: "Dr. Mahmudur Rahman"},
	{ID: "cse3177-2023", CourseCode: "CSE 0714 3177", CourseTitle: "Microprocessor and Embedded System", Batch: "2023", Kind: "theory",
		TeacherEmail: "kabir.web@sust.edu", TeacherName: "Kabir Hossain"},
	{ID: "cse3178-2023", CourseCode: "CSE 0714 3178", CourseTitle: "Microprocessor and Embedded System Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "kabir.web@sust.edu", TeacherName: "Kabir Hossain"},
	// Other batches, so one teacher can teach more than one semester
	{ID: "cse3201-2022", CourseCode: "CSE 0541 3201", CourseTitle: "Algorithm Design and Analysis", Batch: "2022", Kind: "theory",
		TeacherEmail: "rahman.dsa@sust.edu", TeacherName: "Dr. Mahmudur Rahman"},
	{ID: "cse1101-2025", CourseCode: "CSE 0611 1101", CourseTitle: "Computer Fundamentals and Programming", Batch: "2025", Kind: "theory",
		TeacherEmail: "kabir.web@sust.edu", TeacherName: "Kabir Hossain"},
}

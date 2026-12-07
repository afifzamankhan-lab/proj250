// Package classroom - Authored by Afif Zaman Khan (2023331020) - Day 7
package classroom

// DefaultOfferings says which teacher teaches which course to which batch.
// The ownership check uses TeacherEmail: a teacher can only take attendance and
// push updates for the courses listed here under their own email.
var DefaultOfferings = []Offering{
	// CSE 23, 3/1 semester (session 2023-24), teachers from the department's
	// course list. The developer can give a course to another approved teacher
	// in "Teachers & Courses", which overrides this list.
	{ID: "cse3163-2023", CourseCode: "CSE 0612 3163", CourseTitle: "Database System", Batch: "2023", Kind: "theory",
		TeacherEmail: "hac.cse23@sust.edu", TeacherName: "Dr. Husne Ara Chowdhury"},
	{ID: "cse3164-2023", CourseCode: "CSE 0612 3164", CourseTitle: "Database System Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "hac.cse23@sust.edu", TeacherName: "Dr. Husne Ara Chowdhury"},
	{ID: "cse3135-2023", CourseCode: "CSE 0613 3135", CourseTitle: "Operating System and System Programming", Batch: "2023", Kind: "theory",
		TeacherEmail: "mm.cse23@sust.edu", TeacherName: "Md. Masum"},
	{ID: "cse3136-2023", CourseCode: "CSE 0613 3136", CourseTitle: "Operating System and System Programming Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "mm.cse23@sust.edu", TeacherName: "Md. Masum"},
	{ID: "cse3141-2023", CourseCode: "CSE 0613 3141", CourseTitle: "Software Engineering and Design Patterns", Batch: "2023", Kind: "theory",
		TeacherEmail: "aat.cse23@sust.edu", TeacherName: "Abdullah Al Thaki"},
	{ID: "cse3142-2023", CourseCode: "CSE 0613 3142", CourseTitle: "Software Engineering and Design Patterns Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "aat.cse23@sust.edu", TeacherName: "Abdullah Al Thaki"},
	{ID: "cse3193-2023", CourseCode: "CSE 0619 3193", CourseTitle: "Artificial Intelligence", Batch: "2023", Kind: "theory",
		TeacherEmail: "msi.cse23@sust.edu", TeacherName: "Md. Shymon Islam"},
	{ID: "cse3194-2023", CourseCode: "CSE 0619 3194", CourseTitle: "Artificial Intelligence Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "msi.cse23@sust.edu", TeacherName: "Md. Shymon Islam"},
	{ID: "cse3177-2023", CourseCode: "CSE 0714 3177", CourseTitle: "Microprocessor & Interfacing", Batch: "2023", Kind: "theory",
		TeacherEmail: "fif.cse23@sust.edu", TeacherName: "MD Fahimul Islam Fahim"},
	{ID: "cse3178-2023", CourseCode: "CSE 0714 3178", CourseTitle: "Microprocessor & Interfacing Lab", Batch: "2023", Kind: "lab",
		TeacherEmail: "fif.cse23@sust.edu", TeacherName: "MD Fahimul Islam Fahim"},
}

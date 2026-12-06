// Package classroom - Authored by Afif Zaman Khan (2023331020) - Day 7
package classroom

// DefaultOfferings says which (demo) teacher teaches which course to which batch.
// The ownership check uses TeacherEmail: a teacher can only take attendance and
// push updates for the courses listed here under their own email.
var DefaultOfferings = []Offering{
	// Batch 2023 (2/2 semester)
	{ID: "cse2257-2023", CourseCode: "CSE 0541 2257", CourseTitle: "Data Structures and Algorithms", Batch: "2023", Kind: "theory",
		TeacherEmail: "rahman.dsa@sust.edu", TeacherName: "Dr. Mahmudur Rahman"},
	{ID: "cse2258-2023", CourseCode: "CSE 0541 2258", CourseTitle: "Data Structures and Algorithms Sessional", Batch: "2023", Kind: "lab",
		TeacherEmail: "rahman.dsa@sust.edu", TeacherName: "Dr. Mahmudur Rahman"},
	{ID: "cse2234-2023", CourseCode: "CSE 0613 2234", CourseTitle: "Database Management Systems Sessional", Batch: "2023", Kind: "lab",
		TeacherEmail: "nasrin.db@sust.edu", TeacherName: "Nasrin Akter"},
	{ID: "cse2247-2023", CourseCode: "CSE 0613 2247", CourseTitle: "Discrete Mathematics & Computational Structures", Batch: "2023", Kind: "theory",
		TeacherEmail: "nasrin.db@sust.edu", TeacherName: "Nasrin Akter"},
	{ID: "cse2292-2023", CourseCode: "CSE 0688 2292", CourseTitle: "Web Technologies & Software Development Project", Batch: "2023", Kind: "lab",
		TeacherEmail: "kabir.web@sust.edu", TeacherName: "Kabir Hossain"},
	{ID: "cse2260-2023", CourseCode: "CSE 0612 2260", CourseTitle: "Object Oriented Programming Sessional", Batch: "2023", Kind: "lab",
		TeacherEmail: "kabir.web@sust.edu", TeacherName: "Kabir Hossain"},
	// Other batches, so one teacher can teach more than one semester
	{ID: "cse3201-2022", CourseCode: "CSE 0541 3201", CourseTitle: "Algorithm Design and Analysis", Batch: "2022", Kind: "theory",
		TeacherEmail: "rahman.dsa@sust.edu", TeacherName: "Dr. Mahmudur Rahman"},
	{ID: "cse1101-2025", CourseCode: "CSE 0611 1101", CourseTitle: "Computer Fundamentals and Programming", Batch: "2025", Kind: "theory",
		TeacherEmail: "kabir.web@sust.edu", TeacherName: "Kabir Hossain"},
}

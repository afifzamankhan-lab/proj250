// Package student - Usama (2023331088)
// student er info ar section nije nije boshano
package student

type StudentProfile struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Registration string  `json:"registration"`
	Email        string  `json:"email"`
	Batch        string  `json:"batch"`
	Department   string  `json:"department"`
	Semester     int     `json:"semester"`
	Section      string  `json:"section"`
	CGPA         float64 `json:"cgpa"`
	Role         string  `json:"role"`
}

type BatchAnalytics struct {
	Batch         string `json:"batch"`
	Department    string `json:"department"`
	TotalStudents int    `json:"totalStudents"`
	SectionACount int    `json:"sectionACount"`
	SectionBCount int    `json:"sectionBCount"`
	EvenRollRule  string `json:"evenRollRule"`
	OddRollRule   string `json:"oddRollRule"`
}

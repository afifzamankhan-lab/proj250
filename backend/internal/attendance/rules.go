// Package attendance - Authored by Afif Zaman Khan (2023331020)
// The SUST 75% attendance rule. The teacher's attendance sheet (internal/classroom)
// uses these three functions to show each student's status per course.
package attendance

import "math"

type EligibilityStatus string

const (
	StatusCollegiate    EligibilityStatus = "COLLEGIATE"     // >= 75%: may sit the exam
	StatusNonCollegiate EligibilityStatus = "NON_COLLEGIATE" // 60% - 74.9%: may sit with a fine
	StatusDisCollegiate EligibilityStatus = "DIS_COLLEGIATE" // < 60%: barred from the final exam
)

// ClassifyStatus applies the SUST Academic Council rule.
func ClassifyStatus(percentage float64) EligibilityStatus {
	if percentage >= 75.0 {
		return StatusCollegiate
	}
	if percentage >= 60.0 {
		return StatusNonCollegiate
	}
	return StatusDisCollegiate
}

// ComputeSafeBunks: how many next classes can be missed and still stay at 75% or more.
// attended / (total + x) >= 0.75  =>  x <= attended/0.75 - total
func ComputeSafeBunks(attended, total int) int {
	if total <= 0 || attended <= 0 {
		return 0
	}
	if float64(attended)/float64(total)*100.0 < 75.0 {
		return 0
	}
	bunks := float64(attended)/0.75 - float64(total)
	if bunks < 0 {
		return 0
	}
	return int(math.Floor(bunks))
}

// ComputeNeededClasses: how many classes in a row are needed to get back to 75%.
// (attended + y) / (total + y) >= 0.75  =>  y >= (0.75*total - attended) / 0.25
func ComputeNeededClasses(attended, total int) int {
	if total <= 0 {
		return 0
	}
	if float64(attended)/float64(total)*100.0 >= 75.0 {
		return 0
	}
	return int(math.Ceil((0.75*float64(total) - float64(attended)) / 0.25))
}

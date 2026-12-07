// Package attendance - Afif Zaman Khan (2023331020)
// SUST er 75% attendance rule. teacher er attendance sheet (internal/classroom)
// ei tin ta function diye protita course e student er status dekhay.
package attendance

import "math"

type EligibilityStatus string

const (
	StatusCollegiate    EligibilityStatus = "COLLEGIATE"     // >= 75%: exam dite parbe
	StatusNonCollegiate EligibilityStatus = "NON_COLLEGIATE" // 60% - 74.9%: fine diye exam dite parbe
	StatusDisCollegiate EligibilityStatus = "DIS_COLLEGIATE" // < 60%: final exam dite parbe na
)

// ClassifyStatus: SUST Academic Council er rule ta lagay.
func ClassifyStatus(percentage float64) EligibilityStatus {
	if percentage >= 75.0 {
		return StatusCollegiate
	}
	if percentage >= 60.0 {
		return StatusNonCollegiate
	}
	return StatusDisCollegiate
}

// ComputeSafeBunks: samner koyta class miss korleo 75% er upore thakbe.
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

// ComputeNeededClasses: 75% e ferot jete tana koyta class korte hobe.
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

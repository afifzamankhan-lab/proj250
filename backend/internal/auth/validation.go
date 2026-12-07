package auth

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// DeptCodeCSE is the official SUST Computer Science & Engineering department code.
const DeptCodeCSE = "331"

// RunningBatches lists all currently active undergraduate CSE batches at SUST.
var RunningBatches = []string{"2021", "2022", "2023", "2024", "2025"}

// regNoPattern accepts running CSE batches: 2021331XXX .. 2025331XXX (10 digits).
var regNoPattern = regexp.MustCompile(`^(2021|2022|2023|2024|2025)331\d{3}$`)

var (
	ErrInvalidRegNo    = errors.New("registration number must belong to an active SUST CSE batch (2021–2025, e.g. 2023331020)")
	ErrWeakPassword    = errors.New("password must be at least 8 characters and contain at least one letter and one digit")
	ErrInvalidName     = errors.New("full name must be between 3 and 100 characters")
	ErrPasswordsDiffer = errors.New("password and confirm password do not match")
)

// BatchInfo holds academic metadata derived automatically from a student's registration number.
type BatchInfo struct {
	Batch           string // e.g. "2023"
	BatchLabel      string // e.g. "CSE 23"
	Session         string // e.g. "2023–2024"
	SemesterNumber  int    // e.g. 4
	CurrentSemester string // e.g. "5th Semester (3/1)"
	Section         string // "A" (odd roll) or "B" (even roll)
}

// ParseBatchInfo derives batch, session, current semester, and section from any valid SUST CSE reg no.
func ParseBatchInfo(regNo string) BatchInfo {
	reg := strings.TrimSpace(regNo)
	batch := "2023"
	if len(reg) >= 4 {
		batch = reg[:4]
	}

	section := "B"
	if len(reg) >= 2 {
		if last2, err := strconv.Atoi(reg[len(reg)-2:]); err == nil && last2%2 != 0 {
			section = "A"
		}
	}

	switch batch {
	case "2021":
		return BatchInfo{
			Batch: "2021", BatchLabel: "CSE 21", Session: "2021–2022",
			SemesterNumber: 8, CurrentSemester: "8th Semester (4/2)", Section: section,
		}
	case "2022":
		return BatchInfo{
			Batch: "2022", BatchLabel: "CSE 22", Session: "2022–2023",
			SemesterNumber: 6, CurrentSemester: "6th Semester (3/2)", Section: section,
		}
	case "2023":
		return BatchInfo{
			Batch: "2023", BatchLabel: "CSE 23", Session: "2023–2024",
			SemesterNumber: 5, CurrentSemester: "5th Semester (3/1)", Section: section,
		}
	case "2024":
		return BatchInfo{
			Batch: "2024", BatchLabel: "CSE 24", Session: "2024–2025",
			SemesterNumber: 2, CurrentSemester: "2nd Semester (1/2)", Section: section,
		}
	case "2025":
		return BatchInfo{
			Batch: "2025", BatchLabel: "CSE 25", Session: "2025–2026",
			SemesterNumber: 1, CurrentSemester: "1st Semester (1/1)", Section: section,
		}
	default:
		yr, err := strconv.Atoi(batch)
		session := "2023–2024"
		if err == nil && yr >= 2000 {
			session = fmt.Sprintf("%d–%d", yr, yr+1)
		}
		return BatchInfo{
			Batch: batch, BatchLabel: "CSE", Session: session,
			SemesterNumber: 5, CurrentSemester: "5th Semester (3/1)", Section: section,
		}
	}
}

// ValidateRegNo returns nil only for an active SUST CSE batch (2021–2025) registration number.
func ValidateRegNo(regNo string) error {
	if !regNoPattern.MatchString(regNo) {
		return ErrInvalidRegNo
	}
	return nil
}

// ValidatePasswordStrength enforces a simple password policy:
// at least 8 characters, at least one letter and at least one digit.
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 || len(password) > 72 { // bcrypt only uses the first 72 bytes
		return ErrWeakPassword
	}
	hasLetter, hasDigit := false, false
	for _, ch := range password {
		if unicode.IsLetter(ch) {
			hasLetter = true
		}
		if unicode.IsDigit(ch) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrWeakPassword
	}
	return nil
}

// normalizeSignup trims spaces and lower-cases the email so
// "Afif@Student.sust.edu " and "afif@student.sust.edu" count as the same account.
func normalizeSignup(req *SignupRequest) {
	req.RegNo = strings.TrimSpace(req.RegNo)
	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
}

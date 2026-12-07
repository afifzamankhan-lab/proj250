package auth

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// DeptCodeCSE: SUST CSE department er official code.
const DeptCodeCSE = "331"

// RunningBatches: portal ta shudhu CSE 23 er jonno (ekhon 3/1).
var RunningBatches = []string{"2023"}

// regNoPattern: shudhu CSE 23 er reg no cholbe: 2023331XXX.
var regNoPattern = regexp.MustCompile(`^2023331\d{3}$`)

var (
	ErrInvalidRegNo    = errors.New("this portal is for CSE 23 only: the registration number looks like 2023331020")
	ErrWeakPassword    = errors.New("password must be at least 8 characters and contain at least one letter and one digit")
	ErrInvalidName     = errors.New("full name must be between 3 and 100 characters")
	ErrPasswordsDiffer = errors.New("password and confirm password do not match")
)

// BatchInfo: reg no theke nije nije ber kora batch er info.
type BatchInfo struct {
	Batch           string // jemon "2023"
	BatchLabel      string // jemon "CSE 23"
	Session         string // jemon "2023–2024"
	SemesterNumber  int    // jemon 5
	CurrentSemester string // jemon "5th Semester (3/1)"
	Section         string // "A" (bijor roll) ba "B" (jor roll)
}

// ParseBatchInfo: reg no theke batch, session, semester ar section ber kore.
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

// ValidateRegNo: shudhu CSE 23 er reg no hole nil.
func ValidateRegNo(regNo string) error {
	if !regNoPattern.MatchString(regNo) {
		return ErrInvalidRegNo
	}
	return nil
}

// ValidatePasswordStrength: shohoj password rule:
// kompokkhe 8 character, ekta letter ar ekta digit.
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 || len(password) > 72 { // bcrypt shudhu prothom 72 byte dekhe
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

// normalizeSignup: space bad dey ar email choto haater kore, tai
// "Afif@Student.sust.edu " ar "afif@student.sust.edu" ekta i account.
func normalizeSignup(req *SignupRequest) {
	req.RegNo = strings.TrimSpace(req.RegNo)
	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
}

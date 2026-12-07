// Package auth - CR nijer batch er student add kore (Afif Zaman Khan, 2023331020)
//
// CR (ba developer) CR Panel e ekjon ekjon kore reg no ar nam lekhe.
// tate password CHARA account bane, tai ekhono keu login korte pare na.
// student tarpor sign-in page er "Forgot password" diye nijer password set kore:
// 6 digit code jay <reg_no>@student.sust.edu e, ja shudhu oi student
// porte pare.
//
// ekhane shudhu reg no ar nam rakhi. class form er phone number, blood group,
// personal email rakhi na.
package auth

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// UnclaimedPassword: student password set na kora porjonto bcrypt hash er jaygay eta thake.
// eta valid bcrypt hash na, tai kono lekha password er shathe mile na.
const UnclaimedPassword = "!unclaimed"

var (
	// ErrRegNoExists er moddhe ase, tai sob handler age thekei 409 diye ei lekha dey.
	ErrAddedByCR    = fmt.Errorf("%w: your CR has already added you, so use \"Forgot password\" on the sign-in page to set your password", ErrRegNoExists)
	ErrNotYourBatch = errors.New("a CR can add or edit only the students of their own batch")
)

// BatchStudent: CR er student list er ekta row.
type BatchStudent struct {
	RegNo     string `json:"reg_no"`
	Name      string `json:"name"`
	Activated bool   `json:"activated"` // student password set na kora porjonto false
}

// studentBatchFor: CR nijer batch e kaj kore, developer je kono batch e.
func (s *Service) studentBatchFor(a Approver, wanted string) (string, error) {
	b, err := s.approverBatch(a)
	if err != nil {
		return "", err
	}
	if b == "" { // developer
		if wanted == "" {
			wanted = "2023"
		}
		return wanted, nil
	}
	if wanted != "" && wanted != b {
		return "", ErrNotYourBatch
	}
	return b, nil
}

// BatchStudents: ekta batch er (approved) student, reg no onujayi.
func (s *Service) BatchStudents(ctx context.Context, a Approver, batch string) ([]BatchStudent, string, error) {
	b, err := s.studentBatchFor(a, strings.TrimSpace(batch))
	if err != nil {
		return nil, "", err
	}
	users, err := s.store.ListUsers(ctx)
	if err != nil {
		return nil, "", err
	}
	list := []BatchStudent{}
	for i := range users {
		u := &users[i]
		if u.Role != "student" || u.Pending || u.Student == nil || u.Student.Batch != b {
			continue
		}
		list = append(list, BatchStudent{RegNo: u.Student.RegNo, Name: u.Student.FullName,
			Activated: u.PasswordHash != UnclaimedPassword})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].RegNo < list[j].RegNo })
	return list, b, nil
}

func cleanStudentName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ") // space trim kore, beshi space ek kore
	if n := utf8.RuneCountInString(name); n < 3 || n > 100 {
		return "", ErrInvalidName
	}
	return name, nil
}

// AddStudent: password chara ekta student account banay.
func (s *Service) AddStudent(ctx context.Context, a Approver, regNo, name string) (*BatchStudent, error) {
	regNo = strings.TrimSpace(regNo)
	if err := ValidateRegNo(regNo); err != nil {
		return nil, err
	}
	name, err := cleanStudentName(name)
	if err != nil {
		return nil, err
	}
	if _, err := s.studentBatchFor(a, regNo[:4]); err != nil {
		return nil, err
	}
	if _, err := s.store.CreateStudent(ctx, StudentEmail(regNo), UnclaimedPassword, regNo, name, "local"); err != nil {
		return nil, err
	}
	return &BatchStudent{RegNo: regNo, Name: name}, nil
}

// RenameStudent: student er nam thik kore.
func (s *Service) RenameStudent(ctx context.Context, a Approver, regNo, name string) error {
	regNo = strings.TrimSpace(regNo)
	if err := ValidateRegNo(regNo); err != nil {
		return err
	}
	name, err := cleanStudentName(name)
	if err != nil {
		return err
	}
	if _, err := s.studentBatchFor(a, regNo[:4]); err != nil {
		return err
	}
	u, err := s.store.FindByLogin(ctx, regNo)
	if err != nil {
		return err
	}
	if u.Student == nil {
		return ErrUserNotFound
	}
	_, err = s.store.UpdateStudentProfile(ctx, u.ID, name, u.Student.Phone, u.Student.HallName)
	return err
}

// addedByCR: CR je reg no add korse oita diye sign up korle porishkar hint dey.
func (s *Service) addedByCR(ctx context.Context, regNo string) bool {
	u, err := s.store.FindByLogin(ctx, strings.TrimSpace(regNo))
	return err == nil && u.PasswordHash == UnclaimedPassword
}

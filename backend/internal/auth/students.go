// Package auth - CR adds the students of their batch (Afif Zaman Khan, 2023331020)
//
// The CR (or the developer) types each student's registration number and name
// in the CR Panel, one by one. That creates the account WITHOUT a password, so
// nobody can log in to it yet. The student then sets their own password with
// "Forgot password" on the sign-in page: the 6-digit code goes to
// <reg_no>@student.sust.edu, which only that student can read.
//
// Only the reg no and name are stored here. Phone numbers, blood groups and
// personal emails from the class form are not stored.
package auth

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// UnclaimedPassword is stored instead of a bcrypt hash until the student sets a
// password. It is not a valid bcrypt hash, so no typed password can match it.
const UnclaimedPassword = "!unclaimed"

var (
	// It wraps ErrRegNoExists, so every handler already answers 409 with this text.
	ErrAddedByCR    = fmt.Errorf("%w: your CR has already added you, so use \"Forgot password\" on the sign-in page to set your password", ErrRegNoExists)
	ErrNotYourBatch = errors.New("a CR can add or edit only the students of their own batch")
)

// BatchStudent is one row of the CR's student list.
type BatchStudent struct {
	RegNo     string `json:"reg_no"`
	Name      string `json:"name"`
	Activated bool   `json:"activated"` // false until the student sets a password
}

// studentBatchFor: a CR works on their own batch; the developer on any batch.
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

// BatchStudents lists the (approved) students of one batch, by reg no.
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
	name = strings.Join(strings.Fields(name), " ") // trim and squeeze spaces
	if n := utf8.RuneCountInString(name); n < 3 || n > 100 {
		return "", ErrInvalidName
	}
	return name, nil
}

// AddStudent creates one student account without a password.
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

// RenameStudent corrects a student's name.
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

// addedByCR: signing up with a reg no the CR already added gets a clear hint.
func (s *Service) addedByCR(ctx context.Context, regNo string) bool {
	u, err := s.store.FindByLogin(ctx, strings.TrimSpace(regNo))
	return err == nil && u.PasswordHash == UnclaimedPassword
}

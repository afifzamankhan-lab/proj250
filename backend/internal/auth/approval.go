// Package auth - notun student er CR approval (Afif Zaman Khan, 2023331020)
//
// kivabe kaj kore:
// 1. student sign up kore (reg no + email + password). account ta
// "pending" hoy, ekhono login korte pare na.
// 2. oi batch er CR, CR panel e request ta dekhe approve kore
// (ba reject, tahole request muche jay).
// 3. approve er por student normal bhabe login kore.
//
// admin je kono batch approve korte pare. CR shudhu nijer batch.
package auth

import (
	"context"
	"errors"
	"sort"
	"strings"
)

var (
	ErrAccountPending = errors.New("your account is waiting for approval (students: your class CR, teachers: the developer)")
	ErrNotApprover    = errors.New("only a CR (for their own batch) or an admin can approve students")
)

// EnableApproval: nije register kora student der jonno CR approval chalu kore.
func (s *Service) EnableApproval(crRegNos []string) {
	s.crs = make(map[string]bool, len(crRegNos))
	for _, r := range crRegNos {
		if r = strings.TrimSpace(r); r != "" {
			s.crs[r] = true
		}
	}
	s.approval = true
}

// SetCRChecker (Afif): CR database e thake (package cr), protibochor bodlay.
func (s *Service) SetCRChecker(isCR func(regNo string) bool) { s.crCheck = isCR }

func (s *Service) isCR(regNo string) bool {
	if s.crCheck != nil {
		return s.crCheck(regNo)
	}
	return s.crs[regNo]
}

// Approver: je login kora user request dekhte ba approve korte chay.
type Approver struct {
	Role  string
	RegNo string // shudhu student
}

// approverBatch: admin hole "" (sob batch), CR hole tar batch,
// baki shobar jonno ErrNotApprover.
func (s *Service) approverBatch(a Approver) (string, error) {
	if a.Role == "admin" {
		return "", nil
	}
	if a.Role == "student" && len(a.RegNo) >= 4 && s.isCR(a.RegNo) {
		return a.RegNo[:4], nil
	}
	return "", ErrNotApprover
}

// CanApprove: frontend approval tab dekhabe kina.
func (s *Service) CanApprove(a Approver) bool {
	_, err := s.approverBatch(a)
	return err == nil
}

// PendingStudents: ei CR er jonno opekkhay thaka sign up. developer (admin)
// sob batch ar pending teacher sign up o dekhe.
func (s *Service) PendingStudents(ctx context.Context, a Approver) ([]UserResponse, error) {
	batch, err := s.approverBatch(a)
	if err != nil {
		return nil, err
	}
	users, err := s.store.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	list := []UserResponse{}
	for i := range users {
		u := &users[i]
		if !u.Pending {
			continue
		}
		switch {
		case u.Role == "teacher" && a.Role == "admin":
			list = append(list, toUserResponse(u))
		case u.Role == "student" && u.Student != nil && (batch == "" || u.Student.Batch == batch):
			list = append(list, toUserResponse(u))
		}
	}
	sort.Slice(list, func(i, j int) bool { return sortKey(list[i]) < sortKey(list[j]) })
	return list, nil
}

// pendingStudentFor: pending student ta ane, ei approver er oi student er upor hat ase kina check kore.
func (s *Service) pendingStudentFor(ctx context.Context, a Approver, userID string) (*UserRecord, error) {
	batch, err := s.approverBatch(a)
	if err != nil {
		return nil, err
	}
	u, err := s.store.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !u.Pending {
		return nil, ErrUserNotFound
	}
	switch {
	case u.Role == "teacher": // teacher shudhu developer approve kore
		if a.Role != "admin" {
			return nil, ErrNotApprover
		}
	case u.Role == "student" && u.Student != nil:
		if batch != "" && u.Student.Batch != batch {
			return nil, ErrNotApprover // CR onno batch approve korte parbe na
		}
	default:
		return nil, ErrUserNotFound
	}
	return u, nil
}

// sortKey: age teacher (email onujayi), tarpor student reg no onujayi.
func sortKey(u UserResponse) string {
	if u.Student != nil {
		return "1" + u.Student.RegNo
	}
	return "0" + u.Email
}

// ApproveStudent: student ke login korte dey.
func (s *Service) ApproveStudent(ctx context.Context, a Approver, userID string) error {
	if _, err := s.pendingStudentFor(ctx, a, userID); err != nil {
		return err
	}
	return s.store.SetPending(ctx, userID, false)
}

// RejectStudent: request muche dey, tai reg no ar email abar use kora jay.
func (s *Service) RejectStudent(ctx context.Context, a Approver, userID string) error {
	if _, err := s.pendingStudentFor(ctx, a, userID); err != nil {
		return err
	}
	return s.store.DeletePendingUser(ctx, userID)
}

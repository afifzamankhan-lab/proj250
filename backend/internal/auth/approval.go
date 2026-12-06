// Package auth - CR approval of new students (Afif Zaman Khan, 2023331020)
//
// Flow:
//  1. A student signs up (reg no + real email + password). The account is
//     created as "pending" and cannot log in yet.
//  2. The CR of that batch (CR_REG_NOS) sees the request in the CR Panel and
//     approves it (or rejects it, which deletes the request).
//  3. After approval the student logs in normally.
//
// Admins can approve any batch. A CR can only approve their own batch.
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

// EnableApproval turns on CR approval for self-registered students.
func (s *Service) EnableApproval(crRegNos []string) {
	s.crs = make(map[string]bool, len(crRegNos))
	for _, r := range crRegNos {
		if r = strings.TrimSpace(r); r != "" {
			s.crs[r] = true
		}
	}
	s.approval = true
}

// SetCRChecker (Afif): CRs live in the database (package cr) and change every year.
func (s *Service) SetCRChecker(isCR func(regNo string) bool) { s.crCheck = isCR }

func (s *Service) isCR(regNo string) bool {
	if s.crCheck != nil {
		return s.crCheck(regNo)
	}
	return s.crs[regNo]
}

// Approver is the logged-in user asking to see or approve requests.
type Approver struct {
	Role  string
	RegNo string // students only
}

// approverBatch returns "" for admin (all batches), the CR's batch for a CR,
// or ErrNotApprover for anyone else.
func (s *Service) approverBatch(a Approver) (string, error) {
	if a.Role == "admin" {
		return "", nil
	}
	if a.Role == "student" && len(a.RegNo) >= 4 && s.isCR(a.RegNo) {
		return a.RegNo[:4], nil
	}
	return "", ErrNotApprover
}

// CanApprove tells the frontend whether to show the approval tab.
func (s *Service) CanApprove(a Approver) bool {
	_, err := s.approverBatch(a)
	return err == nil
}

// PendingStudents lists sign-ups waiting for this CR. The developer (admin)
// sees every batch and also pending teacher sign-ups.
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

// pendingStudentFor loads a pending student and checks this approver may decide on them.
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
	case u.Role == "teacher": // only the developer approves teachers
		if a.Role != "admin" {
			return nil, ErrNotApprover
		}
	case u.Role == "student" && u.Student != nil:
		if batch != "" && u.Student.Batch != batch {
			return nil, ErrNotApprover // a CR cannot approve another batch
		}
	default:
		return nil, ErrUserNotFound
	}
	return u, nil
}

// sortKey: teachers first (by email), then students by reg no.
func sortKey(u UserResponse) string {
	if u.Student != nil {
		return "1" + u.Student.RegNo
	}
	return "0" + u.Email
}

// ApproveStudent lets the student log in.
func (s *Service) ApproveStudent(ctx context.Context, a Approver, userID string) error {
	if _, err := s.pendingStudentFor(ctx, a, userID); err != nil {
		return err
	}
	return s.store.SetPending(ctx, userID, false)
}

// RejectStudent deletes the request, so the reg no and email can be used again.
func (s *Service) RejectStudent(ctx context.Context, a Approver, userID string) error {
	if _, err := s.pendingStudentFor(ctx, a, userID); err != nil {
		return err
	}
	return s.store.DeletePendingUser(ctx, userID)
}

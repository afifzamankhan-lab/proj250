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
	ErrAccountPending = errors.New("your account is waiting for your CR's approval; please ask your class CR to approve it")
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
	if a.Role == "student" && s.crs[a.RegNo] && len(a.RegNo) >= 4 {
		return a.RegNo[:4], nil
	}
	return "", ErrNotApprover
}

// CanApprove tells the frontend whether to show the approval tab.
func (s *Service) CanApprove(a Approver) bool {
	_, err := s.approverBatch(a)
	return err == nil
}

// PendingStudents lists sign-ups waiting for this CR (or all, for admin).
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
		if !u.Pending || u.Role != "student" || u.Student == nil {
			continue
		}
		if batch != "" && u.Student.Batch != batch {
			continue
		}
		list = append(list, toUserResponse(u))
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Student.RegNo < list[j].Student.RegNo })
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
	if !u.Pending || u.Role != "student" || u.Student == nil {
		return nil, ErrUserNotFound
	}
	if batch != "" && u.Student.Batch != batch {
		return nil, ErrNotApprover // a CR cannot approve another batch
	}
	return u, nil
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
	return s.store.DeletePendingStudent(ctx, userID)
}

package auth

import (
	"context"
	"errors"
	"testing"
)

func TestCRApprovalFlow(t *testing.T) {
	ctx := context.Background()
	svc := newTestService()
	svc.EnableApproval([]string{"2023331020", "2024331020"})

	// 1. Signup creates a pending account and gives no tokens.
	res, err := svc.Signup(ctx, validSignup()) // reg 2023331045
	if err != nil {
		t.Fatal(err)
	}
	if !res.User.Pending || res.AccessToken != "" {
		t.Fatalf("signup should be pending without tokens: %+v", res)
	}

	// 2. Right password, but still pending -> cannot log in.
	if _, err := svc.Login(ctx, LoginRequest{Login: "2023331045", Password: "Secret123"}); !errors.Is(err, ErrAccountPending) {
		t.Fatalf("want ErrAccountPending, got %v", err)
	}

	cr23 := Approver{Role: "student", RegNo: "2023331020"}
	cr24 := Approver{Role: "student", RegNo: "2024331020"}
	normal := Approver{Role: "student", RegNo: "2023331019"}

	// 3. The CR of batch 2023 sees it; the CR of 2024 does not; a normal student is refused.
	list, err := svc.PendingStudents(ctx, cr23)
	if err != nil || len(list) != 1 {
		t.Fatalf("CR 23 should see 1 request, got %d (%v)", len(list), err)
	}
	if other, _ := svc.PendingStudents(ctx, cr24); len(other) != 0 {
		t.Fatal("CR 24 must not see batch 23 requests")
	}
	if _, err := svc.PendingStudents(ctx, normal); !errors.Is(err, ErrNotApprover) {
		t.Fatalf("normal student: want ErrNotApprover, got %v", err)
	}
	id := list[0].ID
	if err := svc.ApproveStudent(ctx, cr24, id); !errors.Is(err, ErrNotApprover) {
		t.Fatalf("CR of another batch: want ErrNotApprover, got %v", err)
	}

	// 4. Own CR approves -> login works.
	if err := svc.ApproveStudent(ctx, cr23, id); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Login(ctx, LoginRequest{Login: "2023331045", Password: "Secret123"}); err != nil {
		t.Fatalf("approved student should log in: %v", err)
	}
	// An approved account can no longer be "rejected" (deleted).
	if err := svc.RejectStudent(ctx, Approver{Role: "admin"}, id); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("approved account must not be deletable: %v", err)
	}

	// 5. Reject removes the request, so the reg no can sign up again.
	req2 := validSignup()
	req2.RegNo, req2.Email = "2023331046", "second@student.sust.edu"
	res2, err := svc.Signup(ctx, req2)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RejectStudent(ctx, Approver{Role: "admin"}, res2.User.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Signup(ctx, req2); err != nil {
		t.Fatalf("after reject the reg no should be free again: %v", err)
	}
}

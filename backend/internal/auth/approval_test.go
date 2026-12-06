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
	req2.RegNo, req2.Email = "2023331046", ""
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

// Afif: teachers register with any email and only the developer can approve them.
func TestTeacherSignupNeedsDeveloper(t *testing.T) {
	ctx := context.Background()
	svc := newTestService()
	svc.EnableApproval([]string{"2023331020"})

	if _, err := svc.TeacherSignup(ctx, TeacherSignupRequest{FullName: "Dr. Test", Email: "x@student.sust.edu",
		Password: "Secret123", ConfirmPassword: "Secret123"}); !errors.Is(err, ErrTeacherEmail) {
		t.Fatalf("student email for teacher: want ErrTeacherEmail, got %v", err)
	}
	u, err := svc.TeacherSignup(ctx, TeacherSignupRequest{FullName: "Dr. Test Teacher", Email: "Test.Teacher@Gmail.com",
		Designation: "Assistant Professor", Password: "Secret123", ConfirmPassword: "Secret123"})
	if err != nil || !u.Pending || u.Role != "teacher" {
		t.Fatalf("teacher signup: %+v %v", u, err)
	}
	if _, err := svc.Login(ctx, LoginRequest{Login: "test.teacher@gmail.com", Password: "Secret123"}); !errors.Is(err, ErrAccountPending) {
		t.Fatalf("pending teacher login: want ErrAccountPending, got %v", err)
	}
	cr := Approver{Role: "student", RegNo: "2023331020"}
	if list, _ := svc.PendingStudents(ctx, cr); len(list) != 0 {
		t.Fatal("a CR must not see teacher requests")
	}
	if err := svc.ApproveStudent(ctx, cr, u.ID); !errors.Is(err, ErrNotApprover) {
		t.Fatalf("CR approving a teacher: want ErrNotApprover, got %v", err)
	}
	dev := Approver{Role: "admin"}
	if list, _ := svc.PendingStudents(ctx, dev); len(list) != 1 {
		t.Fatal("developer should see the teacher request")
	}
	if err := svc.ApproveStudent(ctx, dev, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Login(ctx, LoginRequest{Login: "test.teacher@gmail.com", Password: "Secret123"}); err != nil {
		t.Fatalf("approved teacher should log in: %v", err)
	}
}

// Package auth - Authored by Afif Zaman Khan (2023331020)
package auth

import (
	"context"
	"errors"
	"testing"
)

func TestCRAddsStudentsOfOwnBatch(t *testing.T) {
	ctx := context.Background()
	svc := newTestService()
	svc.EnableApproval([]string{"2023331020"})
	cr := Approver{Role: "student", RegNo: "2023331020"}
	dev := Approver{Role: "admin"}

	if _, err := svc.AddStudent(ctx, cr, "2023331001", "  Raduanul   Haque Maruf "); err != nil {
		t.Fatal(err)
	}
	// Another batch (the portal is CSE 23 only), a normal student, a bad reg no, a duplicate: all refused.
	if _, err := svc.AddStudent(ctx, cr, "2022331010", "Tusher Ahmed"); !errors.Is(err, ErrInvalidRegNo) {
		t.Fatalf("other batch: %v", err)
	}
	if _, err := svc.AddStudent(ctx, Approver{Role: "student", RegNo: "2023331002"}, "2023331003", "Rahat Khan"); !errors.Is(err, ErrNotApprover) {
		t.Fatalf("not a CR: %v", err)
	}
	if _, err := svc.AddStudent(ctx, cr, "2023332001", "Bad Reg"); !errors.Is(err, ErrInvalidRegNo) {
		t.Fatalf("bad reg no: %v", err)
	}
	if _, err := svc.AddStudent(ctx, cr, "2023331001", "Again"); !errors.Is(err, ErrRegNoExists) {
		t.Fatalf("duplicate: %v", err)
	}
	// The developer may add students too.
	if _, err := svc.AddStudent(ctx, dev, "2023331050", "Some Student"); err != nil {
		t.Fatal(err)
	}

	list, batch, err := svc.BatchStudents(ctx, cr, "")
	if err != nil || batch != "2023" || len(list) != 2 {
		t.Fatalf("list: %v %s %+v", err, batch, list)
	}
	if list[0].Name != "Raduanul Haque Maruf" || list[0].Activated {
		t.Fatalf("row: %+v", list[0])
	}

	// No password works until the student sets one, and sign-up points to "Forgot password".
	if _, err := svc.Login(ctx, LoginRequest{Login: "2023331001", Password: UnclaimedPassword}); err == nil {
		t.Fatal("an added student must not log in before setting a password")
	}
	req := validSignup()
	req.RegNo, req.Email = "2023331001", "2023331001@student.sust.edu"
	if _, err := svc.Signup(ctx, req); !errors.Is(err, ErrAddedByCR) {
		t.Fatalf("signup: want ErrAddedByCR, got %v", err)
	}

	// The CR fixes a name; a reg no outside CSE 23 is refused.
	if err := svc.RenameStudent(ctx, cr, "2023331001", "Raduanul Haque"); err != nil {
		t.Fatal(err)
	}
	if err := svc.RenameStudent(ctx, cr, "2024331001", "X Y Z"); !errors.Is(err, ErrInvalidRegNo) {
		t.Fatalf("rename other batch: %v", err)
	}
}

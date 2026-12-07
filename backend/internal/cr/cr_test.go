package cr

import (
	"context"
	"errors"
	"testing"
)

var batches = []string{"2021", "2022", "2023", "2024", "2025"}

// nokol roster: approved student, shathe ekjon pending.
func lookup(_ context.Context, reg string) (Student, bool) {
	students := map[string]Student{
		"2023331020": {RegNo: "2023331020", Name: "Afif", Approved: true},
		"2023331045": {RegNo: "2023331045", Name: "Rahim", Approved: true},
		"2023331046": {RegNo: "2023331046", Name: "Karim", Approved: true},
		"2023331099": {RegNo: "2023331099", Name: "Pending", Approved: false},
		"2024331020": {RegNo: "2024331020", Name: "Other", Approved: true},
	}
	s, ok := students[reg]
	return s, ok
}

var dev = Caller{Role: "admin"}

func TestCRAssignment(t *testing.T) {
	ctx := context.Background()
	s := NewService(NewMemoryStore(""), batches, lookup)
	s.SeedDefaults(ctx, []string{"2023331020", "2024331020"})
	if !s.IsCR("2023331020") || s.IsCR("2023331045") {
		t.Fatal("seeded CR wrong")
	}
	// student CR bodlate pare na.
	if err := s.SetCR(ctx, Caller{Role: "student", RegNo: "2023331020"}, "2023", "2023331045"); !errors.Is(err, ErrNotDeveloper) {
		t.Fatalf("want ErrNotDeveloper, got %v", err)
	}
	// bhul batch ba pending student reject.
	if err := s.SetCR(ctx, dev, "2023", "2024331020"); !errors.Is(err, ErrNotInBatch) {
		t.Fatalf("want ErrNotInBatch, got %v", err)
	}
	if err := s.SetCR(ctx, dev, "2023", "2023331099"); !errors.Is(err, ErrNotInBatch) {
		t.Fatalf("pending student: want ErrNotInBatch, got %v", err)
	}
	// notun CR shathe shathe purono jon er jaygay boshe.
	if err := s.SetCR(ctx, dev, "2023", "2023331045"); err != nil {
		t.Fatal(err)
	}
	if s.IsCR("2023331020") || !s.IsCR("2023331045") {
		t.Fatal("CR should have changed")
	}
	// abar seed korle developer er choice jeno bodle na jay.
	s.SeedDefaults(ctx, []string{"2023331020"})
	if !s.IsCR("2023331045") {
		t.Fatal("seed overwrote the CR")
	}
}

func TestElectionFlow(t *testing.T) {
	ctx := context.Background()
	s := NewService(NewMemoryStore(""), batches, lookup)

	if _, err := s.OpenElection(ctx, dev, "2023", "", []string{"2023331045"}); !errors.Is(err, ErrTooFewCandidates) {
		t.Fatalf("want ErrTooFewCandidates, got %v", err)
	}
	if _, err := s.OpenElection(ctx, dev, "2023", "", []string{"2023331045", "2024331020"}); !errors.Is(err, ErrNotInBatch) {
		t.Fatalf("other-batch candidate: want ErrNotInBatch, got %v", err)
	}
	e, err := s.OpenElection(ctx, dev, "2023", "", []string{"2023331045", "2023331046"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.OpenElection(ctx, dev, "2023", "", []string{"2023331045", "2023331046"}); !errors.Is(err, ErrElectionOpen) {
		t.Fatalf("second open election: want ErrElectionOpen, got %v", err)
	}

	v1 := Caller{UserID: "u1", Role: "student", RegNo: "2023331020"}
	v2 := Caller{UserID: "u2", Role: "student", RegNo: "2023331046"}
	v3 := Caller{UserID: "u3", Role: "student", RegNo: "2023331045"}
	other := Caller{UserID: "u4", Role: "student", RegNo: "2024331020"}

	if err := s.Vote(ctx, other, e.ID, "2023331045"); !errors.Is(err, ErrNotYourBatch) {
		t.Fatalf("other batch vote: want ErrNotYourBatch, got %v", err)
	}
	if err := s.Vote(ctx, v1, e.ID, "2023331099"); !errors.Is(err, ErrNotCandidate) {
		t.Fatalf("want ErrNotCandidate, got %v", err)
	}
	for _, v := range []Caller{v1, v2} {
		if err := s.Vote(ctx, v, e.ID, "2023331045"); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Vote(ctx, v3, e.ID, "2023331046"); err != nil {
		t.Fatal(err)
	}
	if err := s.Vote(ctx, v1, e.ID, "2023331046"); !errors.Is(err, ErrAlreadyVoted) {
		t.Fatalf("double vote: want ErrAlreadyVoted, got %v", err)
	}

	// vote cholar shomoy student count dekhe na, kintu nijer vote dekhe.
	view, err := s.MyElection(ctx, v1)
	if err != nil || view.Election == nil || view.MyVote != "2023331045" || view.Election.TotalVotes != 0 {
		t.Fatalf("student view wrong: %+v %v", view, err)
	}

	if _, err := s.AppointWinner(ctx, dev, e.ID); !errors.Is(err, ErrStillOpen) {
		t.Fatalf("want ErrStillOpen, got %v", err)
	}
	closed, err := s.CloseElection(ctx, dev, e.ID)
	if err != nil || closed.WinnerReg != "2023331045" || closed.TotalVotes != 3 {
		t.Fatalf("close: %+v %v", closed, err)
	}
	if err := s.Vote(ctx, v3, e.ID, "2023331045"); !errors.Is(err, ErrElectionClosed) {
		t.Fatalf("vote after close: want ErrElectionClosed, got %v", err)
	}
	if _, err := s.AppointWinner(ctx, dev, e.ID); err != nil {
		t.Fatal(err)
	}
	if !s.IsCR("2023331045") {
		t.Fatal("winner should be CR now")
	}
}

func TestWinnerTie(t *testing.T) {
	e := &Election{Candidates: []Candidate{{RegNo: "a", Votes: 2}, {RegNo: "b", Votes: 2}}}
	if winnerOf(e) != "" {
		t.Fatal("tie must have no winner")
	}
	e.Candidates[1].Votes = 3
	if winnerOf(e) != "b" {
		t.Fatal("b should win")
	}
	if winnerOf(&Election{Candidates: []Candidate{{RegNo: "a"}, {RegNo: "b"}}}) != "" {
		t.Fatal("no votes means no winner")
	}
}

// purono election muchte parbe shudhu developer, ar shudhu bondho hole.
func TestDeleteElection(t *testing.T) {
	ctx := context.Background()
	s := NewService(NewMemoryStore(""), batches, lookup)
	e, err := s.OpenElection(ctx, dev, "2023", "Test vote", []string{"2023331045", "2023331046"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteElection(ctx, dev, e.ID); !errors.Is(err, ErrDeleteOpen) {
		t.Fatalf("open election: want ErrDeleteOpen, got %v", err)
	}
	if _, err := s.CloseElection(ctx, dev, e.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteElection(ctx, Caller{Role: "student", RegNo: "2023331020"}, e.ID); !errors.Is(err, ErrNotDeveloper) {
		t.Fatalf("student: want ErrNotDeveloper, got %v", err)
	}
	if err := s.DeleteElection(ctx, dev, e.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListElections(ctx, dev); len(list) != 0 {
		t.Fatalf("want no elections after delete, got %d", len(list))
	}
	if err := s.DeleteElection(ctx, dev, e.ID); !errors.Is(err, ErrNoElection) {
		t.Fatalf("second delete: want ErrNoElection, got %v", err)
	}
}

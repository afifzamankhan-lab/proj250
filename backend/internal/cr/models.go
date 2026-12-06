// Package cr - Class Representatives and CR elections (Usama, 2023331088)
//
// Every batch (2021..2025) has one CR. CRs change every year, so they are
// stored in the database (batch_crs) and the developer account changes them.
//
// CR election: the developer opens a vote for one batch with a list of
// candidates. Every approved student of that batch votes once. The developer
// closes the vote, sees the winner and appoints them as the batch CR.
package cr

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotDeveloper     = errors.New("only the developer account can do this")
	ErrBadBatch         = errors.New("batch must be one of the running batches (2021-2025)")
	ErrNotInBatch       = errors.New("this student is not an approved student of that batch")
	ErrElectionOpen     = errors.New("this batch already has an open election; close it first")
	ErrTooFewCandidates = errors.New("an election needs at least 2 candidates")
	ErrNoElection       = errors.New("election not found")
	ErrElectionClosed   = errors.New("this election is closed")
	ErrStillOpen        = errors.New("close the election before appointing the winner")
	ErrNotYourBatch     = errors.New("you can only vote in your own batch's election")
	ErrNotCandidate     = errors.New("that person is not a candidate in this election")
	ErrAlreadyVoted     = errors.New("you have already voted in this election")
	ErrNoWinner         = errors.New("no single winner (no votes or a tie); appoint a CR by hand")
	ErrBadTitle         = errors.New("title must be 3-150 characters")
)

// BatchCR is one row of the CR list shown to the developer.
type BatchCR struct {
	Batch      string     `json:"batch"`
	RegNo      string     `json:"reg_no"` // "" if no CR yet
	Name       string     `json:"name"`
	AssignedAt *time.Time `json:"assigned_at,omitempty"`
}

type Candidate struct {
	RegNo string `json:"reg_no"`
	Name  string `json:"name"`
	Votes int    `json:"votes"`
}

type Election struct {
	ID         string      `json:"id"`
	Batch      string      `json:"batch"`
	Title      string      `json:"title"`
	Status     string      `json:"status"` // "open" or "closed"
	WinnerReg  string      `json:"winner_reg"`
	CreatedAt  time.Time   `json:"created_at"`
	ClosedAt   *time.Time  `json:"closed_at,omitempty"`
	Candidates []Candidate `json:"candidates"`
	TotalVotes int         `json:"total_votes"`
}

// Caller is the logged-in user, read from the verified JWT.
type Caller struct {
	UserID string
	Role   string
	RegNo  string
}

// Student is what the service needs to know about a student (from the auth store).
type Student struct {
	RegNo    string
	Name     string
	Approved bool
}

// StudentLookup finds a student by registration number ("" name and false if not found).
type StudentLookup func(ctx context.Context, regNo string) (Student, bool)

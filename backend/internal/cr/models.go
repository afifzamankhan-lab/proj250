// Package cr - CR ar CR election (Usama, 2023331088)
//
// batch (CSE 23) er ekjon CR. CR protibochor bodlay, tai database e
// (batch_crs) thake ar developer account bodlay.
//
// CR election: developer ekta batch er jonno candidate list diye vote khule.
// oi batch er protita approved student ekbar vote dey. developer vote
// bondho kore, winner dekhe ar take batch er CR banay.
package cr

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotDeveloper     = errors.New("only the developer account can do this")
	ErrBadBatch         = errors.New("the portal is for CSE 23 only (batch 2023)")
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
	ErrDeleteOpen       = errors.New("close the election before deleting it")
)

// BatchCR: developer ke dekhano CR list er ekta row.
type BatchCR struct {
	Batch      string     `json:"batch"`
	RegNo      string     `json:"reg_no"` // CR na thakle ""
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
	Status     string      `json:"status"` // "open" ba "closed"
	WinnerReg  string      `json:"winner_reg"`
	CreatedAt  time.Time   `json:"created_at"`
	ClosedAt   *time.Time  `json:"closed_at,omitempty"`
	Candidates []Candidate `json:"candidates"`
	TotalVotes int         `json:"total_votes"`
}

// Caller: login kora user, verified JWT theke.
type Caller struct {
	UserID string
	Role   string
	RegNo  string
}

// Student: service er ja jana dorkar student er bepare (auth store theke).
type Student struct {
	RegNo    string
	Name     string
	Approved bool
}

// StudentLookup: reg no diye student khoje (na pele "" nam ar false).
type StudentLookup func(ctx context.Context, regNo string) (Student, bool)

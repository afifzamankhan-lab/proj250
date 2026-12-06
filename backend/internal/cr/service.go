// Package cr - rules (Usama, 2023331088)
package cr

import (
	"context"
	"strings"
	"sync"
	"time"
)

// cacheFor: how long the CR list is kept in memory. Other server instances see
// a change within this time; the instance that made the change sees it at once.
const cacheFor = 15 * time.Second

type Service struct {
	store   Store
	batches []string
	lookup  StudentLookup
	now     func() time.Time

	mu       sync.Mutex
	cache    map[string]string // batch -> CR reg no
	cachedAt time.Time
}

func NewService(store Store, runningBatches []string, lookup StudentLookup) *Service {
	return &Service{store: store, batches: runningBatches, lookup: lookup, now: time.Now}
}

// SeedDefaults sets the first CRs (from CR_REG_NOS) for batches that have none.
func (s *Service) SeedDefaults(ctx context.Context, regNos []string) {
	for _, r := range regNos {
		r = strings.TrimSpace(r)
		if len(r) >= 4 && s.validBatch(r[:4]) {
			_ = s.store.SeedCR(ctx, r[:4], r)
		}
	}
	s.invalidate()
}

func (s *Service) validBatch(b string) bool {
	for _, x := range s.batches {
		if x == b {
			return true
		}
	}
	return false
}

func (s *Service) invalidate() {
	s.mu.Lock()
	s.cache = nil
	s.mu.Unlock()
}

// IsCR is used by the notice board, lab booking, chat and student approval.
// A student is CR only for their own batch, and only while assigned.
func (s *Service) IsCR(regNo string) bool {
	if len(regNo) < 4 {
		return false
	}
	s.mu.Lock()
	if s.cache == nil || s.now().Sub(s.cachedAt) > cacheFor {
		crs, err := s.store.ListCRs(context.Background())
		if err == nil {
			s.cache = map[string]string{}
			for b, c := range crs {
				s.cache[b] = c.RegNo
			}
			s.cachedAt = s.now()
		}
	}
	ok := s.cache != nil && s.cache[regNo[:4]] == regNo
	s.mu.Unlock()
	return ok
}

// ─── Developer: CR list ───────────────────────────────────────────────────────

func requireDeveloper(c Caller) error {
	if c.Role != "admin" {
		return ErrNotDeveloper
	}
	return nil
}

// ListCRs returns every running batch with its current CR (if any).
func (s *Service) ListCRs(ctx context.Context, c Caller) ([]BatchCR, error) {
	if err := requireDeveloper(c); err != nil {
		return nil, err
	}
	crs, err := s.store.ListCRs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]BatchCR, 0, len(s.batches))
	for i := len(s.batches) - 1; i >= 0; i-- { // newest batch first
		b := s.batches[i]
		row := BatchCR{Batch: b}
		if cur, ok := crs[b]; ok && cur.RegNo != "" {
			row = cur
			if st, found := s.lookup(ctx, cur.RegNo); found {
				row.Name = st.Name
			}
		}
		out = append(out, row)
	}
	return out, nil
}

// SetCR makes regNo the CR of its batch (the old CR stops being CR).
func (s *Service) SetCR(ctx context.Context, c Caller, batch, regNo string) error {
	if err := requireDeveloper(c); err != nil {
		return err
	}
	regNo = strings.TrimSpace(regNo)
	if !s.validBatch(batch) {
		return ErrBadBatch
	}
	if !strings.HasPrefix(regNo, batch) {
		return ErrNotInBatch
	}
	if st, ok := s.lookup(ctx, regNo); !ok || !st.Approved {
		return ErrNotInBatch
	}
	if err := s.store.SetCR(ctx, batch, regNo); err != nil {
		return err
	}
	s.invalidate()
	return nil
}

// ─── Developer: elections ────────────────────────────────────────────────────

func (s *Service) OpenElection(ctx context.Context, c Caller, batch, title string, candidateRegs []string) (*Election, error) {
	if err := requireDeveloper(c); err != nil {
		return nil, err
	}
	if !s.validBatch(batch) {
		return nil, ErrBadBatch
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = "CR Election - CSE " + batch[2:]
	}
	if len(title) < 3 || len(title) > 150 {
		return nil, ErrBadTitle
	}
	seen := map[string]bool{}
	var cands []Candidate
	for _, r := range candidateRegs {
		r = strings.TrimSpace(r)
		if r == "" || seen[r] {
			continue
		}
		seen[r] = true
		st, ok := s.lookup(ctx, r)
		if !ok || !st.Approved || !strings.HasPrefix(r, batch) {
			return nil, ErrNotInBatch
		}
		cands = append(cands, Candidate{RegNo: r, Name: st.Name})
	}
	if len(cands) < 2 {
		return nil, ErrTooFewCandidates
	}
	e := &Election{Batch: batch, Title: title, Candidates: cands}
	if err := s.store.CreateElection(ctx, e); err != nil {
		return nil, err
	}
	return s.store.GetElection(ctx, e.ID)
}

func (s *Service) ListElections(ctx context.Context, c Caller) ([]Election, error) {
	if err := requireDeveloper(c); err != nil {
		return nil, err
	}
	list, err := s.store.ListElections(ctx)
	if list == nil {
		list = []Election{}
	}
	return list, err
}

// CloseElection stops voting and records the winner (most votes, no tie).
func (s *Service) CloseElection(ctx context.Context, c Caller, id string) (*Election, error) {
	if err := requireDeveloper(c); err != nil {
		return nil, err
	}
	e, err := s.store.GetElection(ctx, id)
	if err != nil {
		return nil, err
	}
	if e.Status != "open" {
		return nil, ErrElectionClosed
	}
	if err := s.store.CloseElection(ctx, id, winnerOf(e), s.now()); err != nil {
		return nil, err
	}
	return s.store.GetElection(ctx, id)
}

// winnerOf returns the reg no with the most votes, or "" for no votes or a tie.
func winnerOf(e *Election) string {
	best, bestVotes, tie := "", 0, false
	for _, c := range e.Candidates {
		switch {
		case c.Votes > bestVotes:
			best, bestVotes, tie = c.RegNo, c.Votes, false
		case c.Votes == bestVotes && c.Votes > 0:
			tie = true
		}
	}
	if tie || bestVotes == 0 {
		return ""
	}
	return best
}

// AppointWinner makes the winner of a closed election the batch CR.
func (s *Service) AppointWinner(ctx context.Context, c Caller, id string) (*Election, error) {
	if err := requireDeveloper(c); err != nil {
		return nil, err
	}
	e, err := s.store.GetElection(ctx, id)
	if err != nil {
		return nil, err
	}
	if e.Status == "open" {
		return nil, ErrStillOpen
	}
	if e.WinnerReg == "" {
		return nil, ErrNoWinner
	}
	if err := s.SetCR(ctx, c, e.Batch, e.WinnerReg); err != nil {
		return nil, err
	}
	return e, nil
}

// ─── Students: vote ──────────────────────────────────────────────────────────

// StudentView is what a student sees: their batch's open election, or the
// latest result. Vote counts are hidden while voting is open.
type StudentView struct {
	Election *Election `json:"election"`
	MyVote   string    `json:"my_vote"` // reg no of the candidate this student voted for
}

func (s *Service) MyElection(ctx context.Context, c Caller) (*StudentView, error) {
	view := &StudentView{}
	if c.Role != "student" || len(c.RegNo) < 4 {
		return view, nil
	}
	list, err := s.store.ListElections(ctx)
	if err != nil {
		return nil, err
	}
	batch := c.RegNo[:4]
	for i := range list { // newest first: an open one, else the latest closed
		e := list[i]
		if e.Batch != batch {
			continue
		}
		if view.Election == nil || (e.Status == "open" && view.Election.Status != "open") {
			cp := e
			view.Election = &cp
		}
	}
	if view.Election == nil {
		return view, nil
	}
	if view.Election.Status == "open" { // secret until closed
		for i := range view.Election.Candidates {
			view.Election.Candidates[i].Votes = 0
		}
		view.Election.TotalVotes = 0
	}
	view.MyVote, err = s.store.VoteOf(ctx, view.Election.ID, c.UserID)
	return view, err
}

func (s *Service) Vote(ctx context.Context, c Caller, electionID, candidateReg string) error {
	if c.Role != "student" || c.UserID == "" || len(c.RegNo) < 4 {
		return ErrNotYourBatch
	}
	e, err := s.store.GetElection(ctx, electionID)
	if err != nil {
		return err
	}
	if e.Status != "open" {
		return ErrElectionClosed
	}
	if e.Batch != c.RegNo[:4] {
		return ErrNotYourBatch
	}
	found := false
	for _, cand := range e.Candidates {
		if cand.RegNo == candidateReg {
			found = true
		}
	}
	if !found {
		return ErrNotCandidate
	}
	return s.store.CastVote(ctx, electionID, c.UserID, candidateReg)
}

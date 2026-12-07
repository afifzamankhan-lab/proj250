// Package cr - rule gula (Usama, 2023331088)
package cr

import (
	"context"
	"strings"
	"sync"
	"time"
)

// cacheFor: CR list koto khon memory te rakhi. onno server instance ei shomoyer
// moddhe change dekhe; je instance change korse se shathe shathe dekhe.
const cacheFor = 15 * time.Second

type Service struct {
	store   Store
	batches []string
	lookup  StudentLookup
	now     func() time.Time

	mu       sync.Mutex
	cache    map[string]string // batch -> CR er reg no
	cachedAt time.Time
}

func NewService(store Store, runningBatches []string, lookup StudentLookup) *Service {
	return &Service{store: store, batches: runningBatches, lookup: lookup, now: time.Now}
}

// SeedDefaults: je batch e CR nai tader prothom CR boshay (CR_REG_NOS theke).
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

// IsCR: notice board, lab booking, chat ar student approval eta use kore.
// student shudhu nijer batch er CR, ar jotokkhon assign kora thake.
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

// --- developer: CR list ---

func requireDeveloper(c Caller) error {
	if c.Role != "admin" {
		return ErrNotDeveloper
	}
	return nil
}

// ListCRs: protita running batch ar tar ekhonkar CR (thakle).
func (s *Service) ListCRs(ctx context.Context, c Caller) ([]BatchCR, error) {
	if err := requireDeveloper(c); err != nil {
		return nil, err
	}
	crs, err := s.store.ListCRs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]BatchCR, 0, len(s.batches))
	for i := len(s.batches) - 1; i >= 0; i-- { // notun batch age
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

// SetCR: regNo ke tar batch er CR banay (purono CR r CR thake na).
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

// --- developer: election ---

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

// CloseElection: vote bondho kore winner rakhe (shobcheye beshi vote, tie na).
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

// DeleteElection: developer purono (bondho) election muchte pare, jemon test vote.
// khola election muchte dey na, age close korte hoy. CR je ache she-i thake.
func (s *Service) DeleteElection(ctx context.Context, c Caller, id string) error {
	if err := requireDeveloper(c); err != nil {
		return err
	}
	e, err := s.store.GetElection(ctx, id)
	if err != nil {
		return err
	}
	if e.Status == "open" {
		return ErrDeleteOpen
	}
	return s.store.DeleteElection(ctx, id)
}

// winnerOf: shobcheye beshi vote pawa reg no, vote na thakle ba tie hole "".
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

// AppointWinner: bondho election er winner ke batch er CR banay.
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

// --- student: vote ---

// StudentView: student ja dekhe: tar batch er open election, noyto
// shesh result. vote cholar shomoy count lukano thake.
type StudentView struct {
	Election *Election `json:"election"`
	MyVote   string    `json:"my_vote"` // ei student je candidate ke vote dise tar reg no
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
	for i := range list { // notun gula age: open ta, na thakle shesh closed ta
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
	if view.Election.Status == "open" { // bondho na hoya porjonto gopon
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

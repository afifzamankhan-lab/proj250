// Package cr - storage (Usama, 2023331088)
package cr

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Store: batch er CR ar election rakhe. live e PostgresStore,
// database na thakle MemoryStore (JSON file e save hoy).
type Store interface {
	ListCRs(ctx context.Context) (map[string]BatchCR, error) // key: batch
	SetCR(ctx context.Context, batch, regNo string) error
	// SeedCR: batch e CR na thaklei CR boshay (prothom start).
	SeedCR(ctx context.Context, batch, regNo string) error

	CreateElection(ctx context.Context, e *Election) error // ID, CreatedAt bhore dey
	ListElections(ctx context.Context) ([]Election, error) // notun gula age, vote count shoho
	GetElection(ctx context.Context, id string) (*Election, error)
	CastVote(ctx context.Context, electionID, voterID, candidateReg string) error
	VoteOf(ctx context.Context, electionID, voterID string) (string, error) // vote na dile ""
	CloseElection(ctx context.Context, id, winnerReg string, at time.Time) error
	DeleteElection(ctx context.Context, id string) error // candidate ar vote shoho muche
}

// --- MemoryStore ---

type memData struct {
	CRs       map[string]BatchCR           `json:"crs"`
	Elections map[string]*Election         `json:"elections"`
	Votes     map[string]map[string]string `json:"votes"` // election -> voter -> candidate
}

type MemoryStore struct {
	mu       sync.Mutex
	filePath string
	d        memData
}

func NewMemoryStore(filePath string) *MemoryStore {
	m := &MemoryStore{filePath: filePath}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil {
			_ = json.Unmarshal(raw, &m.d)
		}
	}
	if m.d.CRs == nil {
		m.d.CRs = map[string]BatchCR{}
	}
	if m.d.Elections == nil {
		m.d.Elections = map[string]*Election{}
	}
	if m.d.Votes == nil {
		m.d.Votes = map[string]map[string]string{}
	}
	return m
}

func (m *MemoryStore) saveLocked() {
	if m.filePath == "" {
		return
	}
	if raw, err := json.MarshalIndent(m.d, "", "  "); err == nil {
		_ = os.MkdirAll(filepath.Dir(m.filePath), 0o755)
		_ = os.WriteFile(m.filePath, raw, 0o600)
	}
}

func (m *MemoryStore) ListCRs(_ context.Context) (map[string]BatchCR, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]BatchCR, len(m.d.CRs))
	for k, v := range m.d.CRs {
		out[k] = v
	}
	return out, nil
}

func (m *MemoryStore) SetCR(_ context.Context, batch, regNo string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	m.d.CRs[batch] = BatchCR{Batch: batch, RegNo: regNo, AssignedAt: &now}
	m.saveLocked()
	return nil
}

func (m *MemoryStore) SeedCR(ctx context.Context, batch, regNo string) error {
	m.mu.Lock()
	_, exists := m.d.CRs[batch]
	m.mu.Unlock()
	if exists {
		return nil
	}
	return m.SetCR(ctx, batch, regNo)
}

// withCounts: e er copy, vote count bhora.
func (m *MemoryStore) withCounts(e *Election) Election {
	cp := *e
	cp.Candidates = make([]Candidate, len(e.Candidates))
	copy(cp.Candidates, e.Candidates)
	cp.TotalVotes = 0
	for i := range cp.Candidates {
		cp.Candidates[i].Votes = 0
	}
	for _, cand := range m.d.Votes[e.ID] {
		for i := range cp.Candidates {
			if cp.Candidates[i].RegNo == cand {
				cp.Candidates[i].Votes++
				cp.TotalVotes++
			}
		}
	}
	return cp
}

func (m *MemoryStore) CreateElection(_ context.Context, e *Election) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, old := range m.d.Elections {
		if old.Batch == e.Batch && old.Status == "open" {
			return ErrElectionOpen
		}
	}
	e.ID = uuid.NewString()
	e.CreatedAt = time.Now()
	e.Status = "open"
	cp := *e
	m.d.Elections[e.ID] = &cp
	m.saveLocked()
	return nil
}

func (m *MemoryStore) ListElections(_ context.Context) ([]Election, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Election, 0, len(m.d.Elections))
	for _, e := range m.d.Elections {
		out = append(out, m.withCounts(e))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *MemoryStore) GetElection(_ context.Context, id string) (*Election, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.d.Elections[id]
	if !ok {
		return nil, ErrNoElection
	}
	cp := m.withCounts(e)
	return &cp, nil
}

func (m *MemoryStore) CastVote(_ context.Context, electionID, voterID, candidateReg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.d.Votes[electionID] == nil {
		m.d.Votes[electionID] = map[string]string{}
	}
	if _, voted := m.d.Votes[electionID][voterID]; voted {
		return ErrAlreadyVoted
	}
	m.d.Votes[electionID][voterID] = candidateReg
	m.saveLocked()
	return nil
}

func (m *MemoryStore) VoteOf(_ context.Context, electionID, voterID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.d.Votes[electionID][voterID], nil
}

func (m *MemoryStore) CloseElection(_ context.Context, id, winnerReg string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.d.Elections[id]
	if !ok {
		return ErrNoElection
	}
	e.Status = "closed"
	e.WinnerReg = winnerReg
	e.ClosedAt = &at
	m.saveLocked()
	return nil
}

func (m *MemoryStore) DeleteElection(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.d.Elections[id]; !ok {
		return ErrNoElection
	}
	delete(m.d.Elections, id)
	delete(m.d.Votes, id)
	m.saveLocked()
	return nil
}

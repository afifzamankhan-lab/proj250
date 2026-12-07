// Package cr - PostgreSQL storage (Usama, 2023331088)
package cr

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"sust-cse-portal/internal/db"
)

type PostgresStore struct{ db *db.DB }

func NewPostgresStore(d *db.DB) *PostgresStore { return &PostgresStore{db: d} }

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

func (s *PostgresStore) ListCRs(ctx context.Context) (map[string]BatchCR, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT batch, reg_no, assigned_at FROM batch_crs`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]BatchCR{}
	for rows.Next() {
		var c BatchCR
		var at time.Time
		if err := rows.Scan(&c.Batch, &c.RegNo, &at); err != nil {
			return nil, err
		}
		c.AssignedAt = &at
		out[c.Batch] = c
	}
	return out, rows.Err()
}

func (s *PostgresStore) SetCR(ctx context.Context, batch, regNo string) error {
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO batch_crs (batch, reg_no, assigned_at) VALUES ($1, $2, NOW())
		ON CONFLICT (batch) DO UPDATE SET reg_no = EXCLUDED.reg_no, assigned_at = NOW()
	`, batch, regNo)
	return err
}

func (s *PostgresStore) SeedCR(ctx context.Context, batch, regNo string) error {
	_, err := s.db.Pool.Exec(ctx, `INSERT INTO batch_crs (batch, reg_no) VALUES ($1, $2) ON CONFLICT (batch) DO NOTHING`, batch, regNo)
	return err
}

func (s *PostgresStore) CreateElection(ctx context.Context, e *Election) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(ctx, `
		INSERT INTO cr_elections (batch, title) VALUES ($1, $2) RETURNING id::text, created_at
	`, e.Batch, e.Title).Scan(&e.ID, &e.CreatedAt)
	if isUnique(err) { // idx_cr_elections_one_open
		return ErrElectionOpen
	}
	if err != nil {
		return err
	}
	for _, c := range e.Candidates {
		if _, err := tx.Exec(ctx, `INSERT INTO cr_candidates (election_id, reg_no, name) VALUES ($1, $2, $3)`, e.ID, c.RegNo, c.Name); err != nil {
			return err
		}
	}
	e.Status = "open"
	return tx.Commit(ctx)
}

// loadCandidates: deya election gular candidate ar vote count bhore.
func (s *PostgresStore) loadCandidates(ctx context.Context, list []Election) error {
	for i := range list {
		rows, err := s.db.Pool.Query(ctx, `
			SELECT c.reg_no, c.name, COUNT(v.voter_id)
			FROM cr_candidates c
			LEFT JOIN cr_votes v ON v.election_id = c.election_id AND v.candidate_reg = c.reg_no
			WHERE c.election_id = $1
			GROUP BY c.reg_no, c.name
			ORDER BY c.reg_no
		`, list[i].ID)
		if err != nil {
			return err
		}
		list[i].Candidates = []Candidate{}
		list[i].TotalVotes = 0
		for rows.Next() {
			var c Candidate
			if err := rows.Scan(&c.RegNo, &c.Name, &c.Votes); err != nil {
				rows.Close()
				return err
			}
			list[i].Candidates = append(list[i].Candidates, c)
			list[i].TotalVotes += c.Votes
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

const electionCols = `id::text, batch, title, status, winner_reg, created_at, closed_at`

func scanElection(row pgx.Row) (Election, error) {
	var e Election
	err := row.Scan(&e.ID, &e.Batch, &e.Title, &e.Status, &e.WinnerReg, &e.CreatedAt, &e.ClosedAt)
	return e, err
}

func (s *PostgresStore) ListElections(ctx context.Context) ([]Election, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT `+electionCols+` FROM cr_elections ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	var list []Election
	for rows.Next() {
		e, err := scanElection(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, s.loadCandidates(ctx, list)
}

func (s *PostgresStore) GetElection(ctx context.Context, id string) (*Election, error) {
	e, err := scanElection(s.db.Pool.QueryRow(ctx, `SELECT `+electionCols+` FROM cr_elections WHERE id::text = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoElection
	}
	if err != nil {
		return nil, err
	}
	list := []Election{e}
	if err := s.loadCandidates(ctx, list); err != nil {
		return nil, err
	}
	return &list[0], nil
}

func (s *PostgresStore) CastVote(ctx context.Context, electionID, voterID, candidateReg string) error {
	_, err := s.db.Pool.Exec(ctx, `INSERT INTO cr_votes (election_id, voter_id, candidate_reg) VALUES ($1, $2, $3)`, electionID, voterID, candidateReg)
	if isUnique(err) { // primary key (election_id, voter_id): protyeke ekta vote
		return ErrAlreadyVoted
	}
	return err
}

func (s *PostgresStore) VoteOf(ctx context.Context, electionID, voterID string) (string, error) {
	var cand string
	err := s.db.Pool.QueryRow(ctx, `SELECT candidate_reg FROM cr_votes WHERE election_id = $1 AND voter_id = $2`, electionID, voterID).Scan(&cand)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return cand, err
}

func (s *PostgresStore) CloseElection(ctx context.Context, id, winnerReg string, at time.Time) error {
	tag, err := s.db.Pool.Exec(ctx, `UPDATE cr_elections SET status = 'closed', winner_reg = $2, closed_at = $3 WHERE id::text = $1`, id, winnerReg, at)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNoElection
	}
	return nil
}

// DeleteElection: cr_candidates ar cr_votes ON DELETE CASCADE, tai oigulao chole jay.
func (s *PostgresStore) DeleteElection(ctx context.Context, id string) error {
	tag, err := s.db.Pool.Exec(ctx, `DELETE FROM cr_elections WHERE id::text = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNoElection
	}
	return nil
}

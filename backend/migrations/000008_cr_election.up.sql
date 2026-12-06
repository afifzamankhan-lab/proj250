-- Migration: 000008_cr_election.up.sql (Usama, 2023331088)
-- 1. CRs are stored per batch (the developer changes them every year).
-- 2. CR elections: the developer opens a vote for one batch, students of that
--    batch vote once, the developer appoints the winner as CR.
-- Idempotent, so db.EnsureSchema can run it on every start.

CREATE TABLE IF NOT EXISTS batch_crs (
    batch       VARCHAR(4)  PRIMARY KEY,
    reg_no      VARCHAR(20) NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cr_elections (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    batch      VARCHAR(4)   NOT NULL,
    title      VARCHAR(150) NOT NULL,
    status     VARCHAR(10)  NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    winner_reg VARCHAR(20)  NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    closed_at  TIMESTAMPTZ  NULL
);
-- At most one open election per batch.
CREATE UNIQUE INDEX IF NOT EXISTS idx_cr_elections_one_open ON cr_elections(batch) WHERE status = 'open';

CREATE TABLE IF NOT EXISTS cr_candidates (
    election_id UUID         NOT NULL REFERENCES cr_elections(id) ON DELETE CASCADE,
    reg_no      VARCHAR(20)  NOT NULL,
    name        VARCHAR(150) NOT NULL,
    PRIMARY KEY (election_id, reg_no)
);

-- One vote per student per election (the primary key enforces it).
CREATE TABLE IF NOT EXISTS cr_votes (
    election_id   UUID        NOT NULL REFERENCES cr_elections(id) ON DELETE CASCADE,
    voter_id      UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    candidate_reg VARCHAR(20) NOT NULL,
    voted_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (election_id, voter_id)
);

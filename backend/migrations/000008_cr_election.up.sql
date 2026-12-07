-- Migration 000008 (Usama, 2023331088)
-- 1. protita batch er CR database e thake (developer protibochor bodlay).
-- 2. CR election: developer ekta batch er vote khule, oi batch er student ra
-- ekbar kore vote dey, tarpor developer winner ke CR banay.
-- IF NOT EXISTS, tai protibar start e chalano jay.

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
-- ekta batch e ekshathe ekta i open election.
CREATE UNIQUE INDEX IF NOT EXISTS idx_cr_elections_one_open ON cr_elections(batch) WHERE status = 'open';

CREATE TABLE IF NOT EXISTS cr_candidates (
    election_id UUID         NOT NULL REFERENCES cr_elections(id) ON DELETE CASCADE,
    reg_no      VARCHAR(20)  NOT NULL,
    name        VARCHAR(150) NOT NULL,
    PRIMARY KEY (election_id, reg_no)
);

-- ekta election e ekjon student ekbar vote (primary key eta atkay).
CREATE TABLE IF NOT EXISTS cr_votes (
    election_id   UUID        NOT NULL REFERENCES cr_elections(id) ON DELETE CASCADE,
    voter_id      UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    candidate_reg VARCHAR(20) NOT NULL,
    voted_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (election_id, voter_id)
);

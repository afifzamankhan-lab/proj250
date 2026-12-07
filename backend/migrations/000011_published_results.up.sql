-- Afif Zaman Khan (2023331020): result er PDF link ar student der nijer result note.
-- IF NOT EXISTS, tai protibar start e chale.
CREATE TABLE IF NOT EXISTS published_results (
    id           UUID PRIMARY KEY,
    batch        VARCHAR(4)   NOT NULL,
    title        VARCHAR(150) NOT NULL,
    pdf_url      VARCHAR(500) NOT NULL,
    published_by VARCHAR(100) NOT NULL,
    published_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_published_results_batch ON published_results (batch);

-- protita student er ekta row: tar nijer lekha CGPA ar course grade (JSON).
CREATE TABLE IF NOT EXISTS result_notes (
    user_id    UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    notes      JSONB       NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

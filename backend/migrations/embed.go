package migrations

import _ "embed"

//go:embed 000001_init_schema.up.sql
var InitSchemaSQL string

// Day6SQL is idempotent (IF NOT EXISTS everywhere), so it is safe to run on every start.
//
//go:embed 000003_day6_notices_password_reset.up.sql
var Day6SQL string

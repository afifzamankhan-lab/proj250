# Day 8: Docker Compose and Database Backup (Usama, 2023331088)

## 1. Run the whole system with one command

```bash
cp .env.docker.example .env        # then open .env and change the secrets
docker compose up --build
```

| Service | What it is | Address |
|---|---|---|
| `frontend` | Next.js website | http://localhost:3000 |
| `backend` | Go API | http://localhost:8080/api/v1/health |
| `postgres` | PostgreSQL 16 | only inside the Docker network |
| `backup` | daily `pg_dump` | writes to `./backups` |

Stop everything with `docker compose down`. The data stays in the `postgres_data` volume.
`docker compose down -v` deletes the data too.

## 2. Security choices

- **No secrets in Git.** Passwords and JWT secrets come from `.env`, which is in `.gitignore`.
  Compose refuses to start if `POSTGRES_PASSWORD`, `JWT_SECRET` or `JWT_REFRESH_SECRET` is missing.
- **Database not exposed.** Port 5432 is not published, so only the API container can reach Postgres.
- **Non-root containers.** The Go and Next.js images run as a normal user.
- **Small images.** Multi-stage builds: the Go image is Alpine plus one static binary.
- **Health checks.** The API starts only after Postgres is ready. Docker also checks `/api/v1/health` every 15 seconds.

## 3. Backups

**Automatic:** the `backup` container runs `pg_dump` once a day. It saves
`backups/sust_cse_<date>_<time>.sql.gz` and keeps the newest 7. Change `BACKUP_KEEP` in `.env` to keep more.

**By hand, right now:**

```bash
./scripts/db_backup.sh
```

**Restore:**

```bash
./scripts/db_restore.sh backups/sust_cse_20261206_120000.sql.gz
docker compose restart backend
```

The restore script asks you to type `yes`, because it replaces all current data.

**How a backup is made safely:** `pg_dump` writes to a `.tmp` file first and renames it only
when the dump has finished. A failed or half-finished backup never looks like a good one.

## 4. Viva questions

- **Why Docker Compose?** One command starts the same four services on any computer, so "it works on my machine" problems go away.
- **Why `pg_dump` and not copying the data folder?** `pg_dump` makes a consistent snapshot while the database is running. Copying files from a running database can give a broken copy.
- **What if the server disk dies?** Copy the `backups` folder to another place (Google Drive, another server). A backup on the same disk does not protect against disk failure.

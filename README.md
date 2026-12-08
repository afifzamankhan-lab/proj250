# SUST CSE Management System

A web portal for the CSE 2023 batch of Shahjalal University of Science and Technology. Class routine, attendance, notices, lab booking, results and CR elections are in one place, and each person sees only what their role needs.

We built it as our CSE 250 (Project Work II) project.

Live site: https://sust-cse-portal.netlify.app

## What it does

**Students** see today's classes and the weekly routine for their section, the class running now and which rooms are free. They can check their attendance in every course and how many more classes they can miss before falling under 75%. Notices for their batch, assignments and class tests from teachers, and result PDFs are also there. They vote in the CR election of their batch.

**The CR** can do everything a student can, and also posts notices for the batch, approves new classmates who register, books Lab 630, 303 or 304 without clashing with another batch, and talks with other CRs and teachers in the CR Council channel.

**Teachers** take attendance for the whole class in one click, see a report of who is below 75%, send updates to the class and post notices. A teacher can only open the courses assigned to them.

**The developer (admin)** approves teachers, assigns them to courses, sets CRs, runs CR elections, publishes result PDFs and unlocks locked accounts.

## Built with

- Backend: Go 1.26 with the Chi router
- Database: PostgreSQL 16 (Supabase on the live site)
- Frontend: Next.js 16, React 19, TypeScript
- Hosting: Netlify (the Go API runs as a Netlify Function), GitHub Actions for tests and deploy
- Docker Compose for running everything on one machine, with daily database backups

## Security

All checks run on the Go server, not in the browser.

- Passwords are stored as bcrypt hashes.
- Login gives a JWT access token (15 minutes) and a refresh token (7 days). The refresh token changes every time it is used.
- 5 wrong passwords lock an account for 15 minutes.
- Login, registration and password reset are limited to 5 tries per minute per IP, using a token-bucket rate limiter we wrote in Go.
- Every route checks the user's role, and the service checks ownership as well: a teacher only for their own course, a CR only for their own batch.
- New students verify their SUST email with a code, and their CR approves them before the first login.
- Password reset uses a 6-digit email code that expires in 10 minutes.
- SQL queries use parameters, request bodies are limited to 1 MB, and only our own site may call the API.

## Folder structure

```
backend/
  cmd/server      starts the API on your own computer
  cmd/netlify     runs the same API as a Netlify Function
  cmd/loadtest    small load testing tool
  internal/       one package per feature (auth, routine, notice,
                  classroom, labbooking, cr, discussion, ...)
  migrations/     database tables
frontend/
  src/app         pages
  src/components  one component per feature
  src/lib         code that calls the API
docs/             report, performance results, Docker notes
scripts/          build and backup scripts
```

## Running it on your computer

You need Go 1.26 and Node.js 22.

Backend (without a database it keeps data in a local file, which is fine for trying it out):

```bash
cd backend
cp .env.example .env
go run ./cmd/server
```

The API runs on http://localhost:8080. Check it with http://localhost:8080/api/v1/health.

Frontend, in a second terminal:

```bash
cd frontend
npm install
npm run dev
```

Then open http://localhost:3000.

With Docker, the database, API, website and backup service start together:

```bash
cp .env.docker.example .env    # set your own passwords and secrets first
docker compose up --build
```

More details are in [docs/DOCKER_BACKUP_DAY8.md](docs/DOCKER_BACKUP_DAY8.md).

## Tests

```bash
cd backend
go test ./...
```

There are 72 tests and 10 benchmarks. GitHub Actions runs them on every push to `main`, and the site is deployed only if they pass. Load test results are in [docs/PERFORMANCE_DAY8.md](docs/PERFORMANCE_DAY8.md).

## Team

| | Main parts |
|---|---|
| Afif Zaman Khan (2023331020) | Class routine, Teacher Panel and attendance, notice board, rate limiter, registration with email code and CR approval, results, admin panel, Netlify and Supabase deployment, load testing |
| Usama (2023331088) | Login and JWT, student registration, password reset, lab booking, discussion channels, CR election, Docker Compose and backups, logo and icons |

The commit history shows who wrote each part.

Department of Computer Science and Engineering, Shahjalal University of Science and Technology, Sylhet.

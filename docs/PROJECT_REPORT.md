# SUST CSE Academic Portal: Project Report

**Course:** CSE 250 (Project Work II), SUST
**Team:** Afif Zaman Khan (2023331020) and Usama (2023331088)
**Live site:** https://sust-cse-portal.netlify.app
**Code:** https://github.com/afifzamankhan-lab/proj250

## 1. Problem

SUST CSE students check routines, attendance, notices and lab rooms in many places: printed sheets, Facebook groups and teachers' own records.
This portal puts all of it in one website. Each role (student, CR, teacher, admin) sees only what it needs.

## 2. Technology

| Part | Technology | Why |
|---|---|---|
| Backend | Go 1.26, Chi router | Fast, simple concurrency, one static binary |
| Database | PostgreSQL 16 (pgx pool) | Reliable, transactions, advisory locks |
| Frontend | Next.js 16, React 19, TypeScript | One codebase for desktop and mobile |
| Hosting | Netlify (site + Go function), Docker Compose for self-hosting | Free, HTTPS by default |

## 3. Features by role

**Student**
- Daily and weekly routine by section, the class running now, free rooms.
- Course list with syllabus, teachers and lab assignment upload.
- Results and CGPA.
- Attendance per course, with how many classes they can still miss and stay at 75%.
- Teacher updates: assignments, class tests, vivas, lab exams.
- Notice board for their batch.
- Profile page.
- Password reset by email code.

**Class Representative (CR)**
- Everything a student has.
- Post notices to their own batch.
- Book Lab 630, 303 or 304 without clashes.
- Class and CR Council discussion channels.

**Teacher**
- Take attendance for the whole class in one click.
- Attendance report (below 75% shown in red).
- Push updates to the class.
- Notices, lab booking and discussion.

**Admin**
- Overview of all accounts and students per batch.
- Search users and unlock locked accounts.
- Every teacher feature for every course.

## 4. Security (all in Go)

1. **Passwords:** bcrypt hashing; strong-password rule checked on the server.
2. **Login:** JWT access token (15 min) plus refresh token (7 days). Refresh tokens are stored only as SHA-256 hashes. The signing algorithm is checked, which blocks the `alg: none` attack.
3. **Brute force:** 5 wrong passwords lock the account for 15 minutes.
4. **Rate limits:** token-bucket limiter written from scratch. Logins are limited to 5 per minute per IP; posting, booking and chat have their own limits.
5. **Role checks (RBAC):** every route checks the role from the verified token.
6. **Ownership checks:** a teacher can only open their own course; a CR can only post or book for their own batch. Breaking either rule returns 403.
7. **Password reset:** 6-digit code stored only as an HMAC hash. It expires after 10 minutes, dies after 5 wrong tries, and can be resent once a minute. Unknown emails get the same answer, so attackers cannot test which accounts exist.
8. **SQL injection:** every query uses parameters.
9. **Headers and limits:** security headers, 1 MB body limit, CORS allow-list.
10. **Double booking:** the lab-clash check and the insert run under one lock (`pg_advisory_xact_lock`), so two CRs clicking at the same moment cannot both get a slot.

## 5. Testing and performance

- 64 Go unit tests and 10 benchmarks: `cd backend && go test ./...`
- Load test (`cmd/loadtest`): about 59,000 requests per second, p95 2.7 ms, 0 errors with 50 virtual users on a laptop. See `docs/PERFORMANCE_DAY8.md`.
- Every push to `main` runs the tests on GitHub Actions before the site is deployed.

## 6. Deployment

- **Netlify:** the Next.js site and the Go API (as a Netlify Function). A push to `main` deploys automatically.
- **Docker Compose:** Postgres, API, website and a daily backup container. See `docs/DOCKER_BACKUP_DAY8.md`.

## 7. Work split (50/50)

| Day | Afif (2023331020) | Usama (2023331088) |
|---|---|---|
| 1 | `routine`, `course`, `attendance` packages; batch hero and routine UI | `auth`, `student`, `result` packages; login, profile and transcript UI |
| 2 | Classroom booking clash check; connect the site to the routine, attendance and room APIs | Token blacklist and session revocation, section filter, semester summary |
| 3 | Lab assignment submission and course details API; syllabus modal | Course enrolment capacity and credit cap check |
| 4 | Token-bucket rate limiter with tests; 429 alert banner | Student self-registration |
| 5 | Multi-batch attendance, CORS config, Dockerfile, hosting setup; profile editor | SUST batches 21–25, Google sign-in, persistent student store |
| 6 | Notice board | Password reset with email code |
| 7 | Teacher Panel and student "My Class" | CR Panel: lab booking and discussion |
| 8 | Benchmarks, load test, dark mode, mobile layout, Admin Panel, auto deploy | Docker Compose, database backup, this report and the presentation |

## 8. What we would add next

- Mobile app push notifications for new notices.
- Upload of class materials (PDF slides).
- Exam seat plan generator.

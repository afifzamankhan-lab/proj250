# SUST CSE  Academic & Student Management System

A production-grade, high-performance Departmental Academic and Student Management System tailored for **SUST CSE (Shahjalal University of Science and Technology, Batch 2023/2024)**.

Built with **Go (Chi Router)**, **PostgreSQL (pgxpool)**, and modern frontend technologies (**Next.js App Router, TypeScript, Tailwind CSS, shadcn/ui**).

---

## 🏛️ System Architecture

```text
                                  +---------------------------------+
                                  |     Next.js Frontend (React)    |
                                  |   (Role Dashboards, Zustand)    |
                                  +----------------+----------------+
                                                   |
                                                   | HTTP / REST (JWT Bearer)
                                                   v
+---------------------------------------------------------------------------------------------------+
|                                     Go Backend (Chi Router)                                       |
|                                                                                                   |
|  [Security Headers] -> [1MB Body Limit] -> [Token-Bucket Rate Limiter] -> [CORS]                   |
|                                                                                                   |
|  [Auth Middleware: Bearer JWT] -> [RBAC Middleware: admin | teacher | student | parent | accountant]   |
|                                                                                                   |
|  +----------------+  +-------------------+  +------------------+  +-------------------+           |
|  |  Auth Module   |  |  Student Module   |  |  Teacher Module  |  | Course / Routine  |           |
|  +----------------+  +-------------------+  +------------------+  +-------------------+           |
|  |  Attendance    |  |  Result & GPA 4.0 |  |  Fees & Payments |  |  Notice Board     |           |
|  +----------------+  +-------------------+  +------------------+  +-------------------+           |
|                                                                                                   |
|                    PostgreSQL Connection Pool (pgxpool with Parameterized SQL)                     |
+--------------------------------------------------+------------------------------------------------+
                                                   |
                                                   v
                                  +---------------------------------+
                                  |      PostgreSQL 16 Database     |
                                  |  (Users, Tokens, Results, Fees) |
                                  +---------------------------------+
```

---

## 🔒 Security Highlights

1. **Password Hashing:** Passwords hashed with `bcrypt` (cost 12).
2. **Dual-Token JWT Authentication:**
   - **Access Token:** 15-minute expiry, signed using `HMAC-SHA256` (`HS256`).
   - **Refresh Token:** 7-day expiry, stored as a `SHA-256` hash in the database to prevent plain-token leaks.
   - **Claims Safety:** Token claims contain *only* `user_id` and `role`. No sensitive personal info is in payloads.
   - **Algorithm Verification:** Keyfunc explicitly verifies `t.Method == jwt.SigningMethodHS256` to block algorithm confusion attacks (e.g. `none` algorithm).
3. **Custom Token-Bucket Rate Limiting (Zero external dependencies):**
   - Thread-safe using `sync.Mutex`.
   - Separate bucket per client IP address.
   - Automatic background garbage collection goroutine cleaning stale IPs.
   - **Auth endpoints (`/login`, `/refresh`):** 5 requests/minute.
   - **General APIs:** 60 requests/minute.
   - Returns `HTTP 429 Too Many Requests` with dynamic `Retry-After: <seconds>` header.
4. **Brute-Force Account Protection:**
   - 5 consecutive failed login attempts automatically locks the account for 15 minutes.
   - Returns clear error indicating remaining attempts or lock duration.
5. **Role-Based Access Control (RBAC):**
   - Five distinct roles: `admin`, `teacher`, `student`, `parent`, `accountant`.
   - Route groups strictly guard endpoints based on contextual role claims.
6. **SQL Injection Proof:**
   - 100% parameterized SQL queries using `pgxpool`. Zero string interpolation in queries.

---

## 🎓 Grading Scale (SUST / UGC 4.0 Standard)

| Marks Range | Letter Grade | Grade Point (GPA) | Remarks |
|---|---|---|---|
| 80% and above | **A+** | 4.00 | Outstanding |
| 75% to 79% | **A** | 3.75 | Excellent |
| 70% to 74% | **A-** | 3.50 | Very Good |
| 65% to 69% | **B+** | 3.25 | Good |
| 60% to 64% | **B** | 3.00 | Satisfactory |
| 55% to 59% | **B-** | 2.75 | Above Average |
| 50% to 54% | **C+** | 2.50 | Average |
| 45% to 49% | **C** | 2.25 | Below Average |
| 40% to 44% | **D** | 2.00 | Pass |
| Less than 40% | **F** | 0.00 | Fail |

**CGPA Calculation Formula:**
$$\text{CGPA} = \frac{\sum (\text{Grade Point} \times \text{Course Credit})}{\sum \text{Course Credit}}$$

---

## 👥 Demo Accounts (Pre-configured for Testing)

Live site: **https://sust-cse-portal.netlify.app**

### Admin Panel (Day 8)

| Login | Password | What it can do |
|---|---|---|
| `admin@sust.edu` | `Admin@123` (set `ADMIN_PASSWORD` to change it) | See every account, students per batch, unlock locked accounts, post notices to any batch, open every course in the Teacher Panel |

### How students join (sign up → CR approval → sign in)

1. **Register:** full name, registration number and password. The email is always the SUST student email `<registration number>@student.sust.edu` (for example `2023331020@student.sust.edu`); no other email is accepted for students. A 6-digit code is sent there.
2. **CR approval:** the account stays *pending* until the CR of that batch approves it in **CR Panel → Approvals** (the developer can approve any batch). A pending student cannot sign in.
3. **Sign in** with registration number and password.
4. **Forgot password:** the reset link and code go to the student email. Check Spam if it is not in Inbox.

**Added by the CR (the normal way for CSE 23):** the CR types each classmate's registration number and name in **CR Panel → Students** (only the CR sees the CR Panel). That account has no password yet, so nobody can sign in to it. The student opens **Forgot password**, the code goes to their `<reg>@student.sust.edu` mail, and they choose their own password. Only the reg no and name are stored.

### How teachers join

1. **Register → "I am a teacher":** name, designation, any email (Gmail or official) and password, plus the emailed code.
2. **Developer approval:** only the developer account (`admin@sust.edu`) sees and approves teacher requests (Developer Panel → Approvals).
3. **Course allocation:** the developer gives courses to approved teachers in **Developer Panel → Teachers & Courses**. Course teachers can be changed every year.

### CRs and the CR election (Developer Panel)

- **CR Management:** one CR for CSE 23. The developer picks any approved student of the batch. The CR then adds and approves students of their own batch and books labs in the **CR Panel**; other students do not see it.
- **CR Election:** the developer opens a vote for one batch with at least 2 candidates. Students of that batch vote once each in **CR Election** (counts stay hidden until voting closes). The developer closes the vote and appoints the winner as CR with one click. A tie or zero votes gives no winner.

### Students

Students log in with their registration number. Every student's email is `<reg>@student.sust.edu`, so password reset emails go there. Demo password `Password@123` works for the accounts below; the real CSE 23 classmates set their own password (see "Added by the CR" above).

| Reg no | Who |
|---|---|
| `2023331020` | Afif Zaman Khan (first CR of batch 2023; the developer can change it) |
| `2023331088` | Usama |

### Teacher Panel accounts (Day 7)

Teachers of CSE 23 in 3/1, from the department's course list. Each teacher sees, takes attendance for and pushes updates to only their own courses. On the live site their password is the secret `TEACHER_PASSWORD` setting on Netlify (ask Afif); on a local computer it is `Teacher@123`.

| Email | Teacher | Courses (2023 batch) |
|---|---|---|
| `hac.cse23@sust.edu` | Dr. Husne Ara Chowdhury (HAC) | Database System + Lab |
| `mm.cse23@sust.edu` | Md. Masum (MM) | Operating System and System Programming + Lab |
| `aat.cse23@sust.edu` | Abdullah Al Thaki (AAT) | Software Engineering and Design Patterns + Lab |
| `msi.cse23@sust.edu` | Md. Shymon Islam (MSI) | Artificial Intelligence + Lab |
| `fif.cse23@sust.edu` | MD Fahimul Islam Fahim (FIF) | Microprocessor & Interfacing + Lab |

The developer can move a course to another approved teacher in **Developer Panel → Teachers & Courses**.

---

## 📚 CSE 23 now: 3rd Year, 1st Semester (3/1)

The portal is built for CSE 23. There is no semester picker: after sign-in a student lands on **Schedule**, which shows today's classes for their section (Day view), the whole week (Week view), a calendar to look at any date, and the 3/1 courses. The routine for Section A (odd roll) and Section B (even roll) is in `backend/internal/routine/routine31.go` and `frontend/src/lib/routine31.ts`; course titles and teachers follow the department's 3/1 course list. The weekly grid shows teachers by their routine initials; the day list and the course table show full names.

| Course Code | Course Title | Credit | Type |
|---|---|---|---|
| CSE 0612 3163 | Database System | 3.0 | Theory |
| CSE 0612 3164 | Database System Lab | 1.5 | Lab |
| CSE 0613 3135 | Operating System and System Programming | 3.0 | Theory |
| CSE 0613 3136 | Operating System and System Programming Lab | 1.5 | Lab |
| CSE 0613 3141 | Software Engineering and Design Patterns | 3.0 | Theory |
| CSE 0613 3142 | Software Engineering and Design Patterns Lab | 1.5 | Lab |
| CSE 0619 3193 | Artificial Intelligence | 3.0 | Theory |
| CSE 0619 3194 | Artificial Intelligence Lab | 1.5 | Lab |
| CSE 0714 3177 | Microprocessor & Interfacing | 3.0 | Theory |
| CSE 0714 3178 | Microprocessor & Interfacing Lab | 1.5 | Lab |
| **Total** | **10 courses** | **22.5** | |

**Results:** the portal keeps no marks. The developer publishes the link of the official result PDF (Developer Panel → Results), the batch gets a notice with the link, and students open it from their Results page. In **Results → My notes** each student can write down their own CGPA and grades; only they can see them.

See [docs/HOW_IT_WORKS.md](docs/HOW_IT_WORKS.md) for how each part works behind the screen.

---

## 📖 Viva Defense Guide
See [VIVA_DEFENSE_DAY1.md](VIVA_DEFENSE_DAY1.md) for complete questions, answers, and architectural explanations for your university examiner.

---

## 🚀 Getting Started

### Prerequisites
- Go 1.22+
- PostgreSQL 14+ (or Docker)
- Node.js 18+ (for frontend)

### Running Backend Locally

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```
2. Copy configuration:
   ```bash
   cp .env.example .env
   ```
3. Run the unit tests:
   ```bash
   go test -v ./...
   ```
4. Start the server:
   ```bash
   go run ./cmd/server
   ```
   The API will start on `http://localhost:8080`.

### Running with Docker Compose

To start PostgreSQL, the Go API, and the Next.js frontend in one command:
```bash
docker-compose up --build
```

---

## 📡 Core API Documentation

Base URL: `https://sust-cse-portal.netlify.app/api/v1` (live) or `http://localhost:8080/api/v1` (local).

### 1. Health Check
- **Endpoint:** `GET /api/v1/health`
- **Response:** `{"success": true, "data": {"status": "healthy", "database": "connected", ...}}`
  (`database` is `local_persistent_store` when no PostgreSQL is configured.)

### 2. Login
- **Endpoint:** `POST /api/v1/auth/login`
- **Rate Limit:** 5 requests/min per IP; 5 wrong passwords lock the account for 15 minutes.
- **Request Body:** `login` is a registration number or an email.
  ```json
  { "login": "2023331020", "password": "Password@123" }
  ```
- **Response (HTTP 200):** `user`, `access_token` (15 min), `refresh_token` (7 days), `expires_at`.

### 3. Refresh Token
- **Endpoint:** `POST /api/v1/auth/refresh`, body `{"refresh_token": "<refresh_token>"}`

### 4. Student Self-Registration
- **Endpoint:** `POST /api/v1/auth/signup` (public, rate limited). Only CSE 23 reg nos (`2023331xxx`) are accepted, because the portal is for CSE 23. Nobody can sign up as a teacher or admin.
  ```json
  {
    "reg_no": "2023331099",
    "full_name": "New Student",
    "email": "new.student@student.sust.edu",
    "password": "SecurePassword@123",
    "confirm_password": "SecurePassword@123"
  }
  ```

### 5. Other route groups (all need `Authorization: Bearer <access_token>`)

| Group | Who | Examples |
|---|---|---|
| `/routines` | everyone | 3/1 weekly grid, today's classes, current class, room check |
| `/notices` | all logged in; CR/teacher/admin post | feed, permissions, post, delete |
| `/classroom` | student `/me`; teacher/admin `/teacher/*` | roster, take attendance, report, push updates, remove a student who did not register (`POST /teacher/offerings/{id}/students/{reg}/remove` or `/restore`) |
| `/labs` | all view; CR/teacher book | day schedule, book (409 on clash), cancel |
| `/discussion` | channel members | channels, messages, post, delete |
| `/auth/signup/send-code` | public | email a 6-digit code before signup |
| `/auth/forgot-password`, `/auth/reset-password` | public | email reset link + code |
| `/approvals` | CR (own batch) / admin | list pending students (and teachers, admin only), approve, reject |
| `/auth/teacher-signup` | public | teacher registers with any email; waits for the developer |
| `/cr/batches` | admin | list CRs, `PUT /cr/batches/{batch}` sets a CR |
| `/cr/elections` | admin | open, list, `/{id}/close`, `/{id}/appoint` |
| `/cr/my-election`, `/cr/elections/{id}/vote` | student (own batch) | see the election, vote once |
| `/classroom/allocations` | admin | courses + approved teachers, `PUT /{id}` gives a course to a teacher |
| `/admin` | admin | overview, users, unlock |
| `/batch-students` | CR (own batch) / admin | list students of the batch, `POST` adds one (reg no + name, no password), `PUT /{reg}` fixes a name |
| `/results` | all logged in; admin publishes | published result PDF links (students see their batch), `POST` publishes and posts a notice, `DELETE /{id}` |
| `/results/my-notes` | student | `GET` / `PUT` my own CGPA and course grades |

---

## ☁️ Deployment

- **Netlify:** Next.js site plus the Go API as a Netlify Function (`backend/cmd/netlify`). Database: Supabase PostgreSQL through `DATABASE_URL` (transaction pooler, port 6543). Tables are created automatically on first start.
- **Auto deploy:** `.github/workflows/deploy.yml` runs the Go tests on every push to `main` and deploys when the `NETLIFY_AUTH_TOKEN` and `NETLIFY_SITE_ID` secrets are set.
- **Docker:** `docker compose up --build`. See `docs/DOCKER_BACKUP_DAY8.md`.

---

## 🧪 Unit Tests

Run all unit tests verifying JWT verification, custom Token Bucket Rate Limiter, and RBAC middleware:
```bash
cd backend
go test -v ./internal/auth ./internal/middleware
```
Expected output:
```text
=== RUN   TestJWTGenerateAndValidate
--- PASS: TestJWTGenerateAndValidate (0.00s)
=== RUN   TestJWTAlgorithmValidation
--- PASS: TestJWTAlgorithmValidation (0.00s)
=== RUN   TestHashTokenConsistency
--- PASS: TestHashTokenConsistency (0.00s)
=== RUN   TestTokenBucketRateLimiter
--- PASS: TestTokenBucketRateLimiter (1.10s)
=== RUN   TestRateLimitMiddlewareHTTP
--- PASS: TestRateLimitMiddlewareHTTP (0.00s)
=== RUN   TestRBACMiddleware
--- PASS: TestRBACMiddleware (0.00s)
PASS
```

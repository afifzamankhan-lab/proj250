# Day 8: Go API Benchmarks & Load Testing (Afif Zaman Khan, 2023331020)

Measured on 2026-12-04 on an Apple M5 laptop (10 cores) with Go 1.26.
The server used the local file store, not PostgreSQL. In production on Supabase,
each request also waits for the database round trip (a few ms), so treat the
numbers below as "how fast our Go code is", not "how fast the live site is".

## 1. Micro-benchmarks (`go test -bench`)

Run: `cd backend && go test -run XXX -bench . -benchmem ./internal/classroom/ ./internal/notice/ ./internal/routine/ ./internal/middleware/`

| Benchmark | What it measures | Time / op | Memory / op |
|---|---|---|---|
| `StudentOverview` | Student opens "My Class": 6 courses × 40 class days, 60-student batch | 48 µs | 104 KB |
| `MarkAttendance` | Teacher saves attendance for a 60-student class | 10 µs | 29 KB |
| `TeacherReport` | 75% report for 60 students × 40 days | 27 µs | 36 KB |
| `Feed` (notice) | Notice feed with 500 notices on the board | 44 µs | 98 KB |
| `Create` (notice) | Validate + RBAC + save one notice | 0.44 µs | 0.5 KB |
| `GetCurrentClass` | "Which class is running now?" | 0.12 µs | 32 B |
| `CheckRoomConflict` | Room clash check | 0.52 µs | 160 B |
| `RateLimiterAllowOneIP` | Cost the token bucket adds to every request | 0.06 µs | 0 B |
| `RateLimiterAllowParallel` | 1000 IPs from parallel goroutines (one mutex) | 0.26 µs | 70 B |

Every operation takes less than 0.05 ms. The rate limiter adds only about 60 ns, so security costs almost nothing.

## 2. Load test (`cmd/loadtest`, written in Go with only the standard library)

The tool logs in once. Then many goroutines ("virtual users") call the API for a fixed time, and it prints requests/second and latency percentiles.

```bash
cd backend
RATE_LIMIT_API_PER_MIN=1000000000 go run ./cmd/server      # terminal 1 (limiter effectively off)
go run ./cmd/loadtest -c 50 -d 15s                          # terminal 2
```

| Scenario | Users | Duration | Requests | Throughput | p50 | p95 | p99 | Errors |
|---|---|---|---|---|---|---|---|---|
| Student read traffic (`/health`, `/notices`, `/classroom/me`, `/routines/current`) | 50 | 15 s | 887,019 | 59,135 req/s | 0.51 ms | 2.66 ms | 4.47 ms | 0 |
| Teacher panel (`offerings`, `report`, `roster`) | 50 | 10 s | 445,525 | 44,552 req/s | 0.85 ms | 3.05 ms | 4.36 ms | 0 |

### Rate limiter under attack (normal settings, 60 requests/min per IP)

| Users | Duration | 200 OK | 429 Too Many Requests |
|---|---|---|---|
| 50 (all from one IP) | 5 s | 64 | 360,724 |

The flood from one IP got only the burst (60) plus the refill tokens. Everything else was rejected with 429 in microseconds, before any handler or database work ran. This is the token bucket (`internal/middleware/ratelimit.go`) protecting the server from a single abusive client.

## 3. Why it is fast (for the viva)
- **Go's net/http runs each request in its own goroutine,** so 50 users are served in parallel on 10 cores.
- **No reflection-heavy framework:** Chi is a thin router.
- **Checks are cheap:** RBAC is a map lookup, the rate limiter is O(1) per request, and JWT validation is one HMAC-SHA256.
- **Attendance, reports and lab bookings send small JSON:** only the logged-in student's own data is sent, never the whole class.
- **Postgres is safe under load:** writes run in a single transaction (`SaveSession`), and Postgres uses a pooled connection set (`pgxpool`, max 5 on serverless).

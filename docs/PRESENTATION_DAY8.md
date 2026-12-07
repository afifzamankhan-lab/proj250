# Final Presentation Outline (10 slides, about 12 minutes)

Prepared by Usama (2023331088). Each slide has who speaks and what to show live.

| # | Slide | Speaker | Show live |
|---|---|---|---|
| 1 | **SUST CSE Academic Portal**: team, course, live link | Usama | Homepage |
| 2 | **The problem**: routines, attendance and notices are scattered | Usama | — |
| 3 | **Architecture**: Next.js → Go API (Chi) → PostgreSQL; Netlify and Docker | Afif | Diagram from README |
| 4 | **Student view**: routine, attendance with "can I miss a class?", results | Afif | Log in as `2023331020` |
| 5 | **Teacher Panel**: one-click attendance, 75% report, push to class | Afif | Log in as `hac.cse23@sust.edu` (Dr. Husne Ara Chowdhury) |
| 6 | **CR Panel**: lab booking with clash detection, discussion | Usama | Book Lab 630 10:00–11:00, then try 10:30 as another CR (409) |
| 7 | **Security in Go**: JWT + bcrypt, rate limit, lockout, RBAC + ownership, OTP reset | Both | Wrong password 5 times → locked; admin unlocks it |
| 8 | **Testing and speed**: 64 tests, 59k req/s load test | Afif | `go test ./...` |
| 9 | **Deployment**: auto deploy from GitHub, Docker Compose, daily backups | Usama | `docker compose up` |
| 10 | **What's next** and questions | Both | — |

**Demo accounts:** students `Password@123`, teachers: the `TEACHER_PASSWORD` set on Netlify (`Teacher@123` on a local computer), admin `admin@sust.edu` / `Admin@123`.

**Backup plan:** if the internet fails, run `docker compose up` on the laptop and present from http://localhost:3000.

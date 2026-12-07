## Remove the old 2/2 code, CR and elections for CSE 23 only (Usama's part)

**Author:** Usama (2023331088)
**Partner:** Afif Zaman Khan (2023331020) built the other half, already on `main`: the student opens straight on the 3/1 Schedule ("Today's classes"), there is no semester page any more, and sign-up accepts only CSE 23 registration numbers.

### Why
CSE 23 has started 3/1. Some screens still showed the old 2/2 courses, because the old demo course and attendance code was still in the project. This PR removes that code, so only the 3/1 routine and courses are left.

### What it changes

**1. Old 2/2 code removed**
- `backend/internal/course/` (the 2/2 demo courses and syllabus) is deleted.
- The 2/2 demo attendance API is deleted (`attendance/handler.go`, `models.go`, `service.go`).
- The routes `/api/v1/courses` and `/api/v1/attendance` are removed from `router.go`.
- Frontend: the old course popup (`CourseDetailModal.tsx`) and its API calls in `lib/api.ts` are removed.

**2. The attendance rules are kept**
- `backend/internal/attendance/rules.go` keeps only the 75% rule (`ClassifyStatus`) and the bunk math (`ComputeSafeBunks`, `ComputeNeededClasses`).
- The teacher attendance (`internal/classroom`) still uses them, so a student still sees "safe to miss N classes" from the real attendance that teachers take.

**3. CR and elections for CSE 23 only**
- Developer Panel → CR Management and CR Election show only CSE 23 (no empty CSE 21/22/24/25 rows).
- An election for another batch is refused: "the portal is for CSE 23 only (batch 2023)".

### Tests
`go test ./...` passes. `internal/attendance` keeps the tests of the 75% rule and the bunk math. The whole CR election was checked by hand: open, one vote each, a second vote refused (409), counts hidden while open, close, appoint the winner.

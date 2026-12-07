# How the portal works behind the screen

Written by Afif Zaman Khan (2023331020). It explains, part by part, what happens on the server when someone clicks, so we can answer "how does this work?" in the viva. The portal is built for **CSE 23, now in 3/1**, and holds only CSE 23 students and their 3/1 teachers.

## The big picture

```
Browser (Next.js page)  --HTTPS + JSON-->  Go API (Chi router)  --SQL-->  PostgreSQL (Supabase)
                                            |                             (JSON files when run locally)
                                            +-- every request: rate limit -> JWT check -> role check -> service rules
```

- The **page** only shows data and sends forms. It decides nothing about security.
- The **Go API** checks everything: who you are (JWT), what you are (student / CR / teacher / developer) and whether this exact thing is yours (your batch, your course, your notes).
- **PostgreSQL** keeps the data. The tables are created by the migrations in `backend/migrations`, which run on every start and are safe to run again.

## 1. Signing in and staying signed in

1. Login sends reg no (or email) and password. Go compares the password with the **bcrypt hash**. The password itself is never stored.
2. Go returns two tokens: a short **access token** (JWT, sent with every request) and a **refresh token** (kept in the browser tab's session storage).
3. When the access token runs out, the page asks `/auth/refresh` for a new one. Refreshing the page keeps you on the same page; only a real "401 not logged in" sends you to the sign-in page.
4. Five wrong passwords lock the account for a while. The developer can unlock it.

## 2. Adding the students of CSE 23 (CR panel)

The class list came from the batch's form. We used **only the registration number and name**. Phone numbers, blood groups, home towns and personal emails were not stored.

1. The CR opens **CR Panel → Students** and adds each student: reg no + name, one by one.
2. Go checks: is the caller a CR? Is this reg no in the CR's own batch? Is it a valid SUST reg no (`2023331xxx`)? Is the name 3–100 letters?
3. The account is made with **no password** (a marker `!unclaimed` instead of a bcrypt hash). No typed password can ever match it, so nobody can sign in to it yet.
4. The student goes to **Forgot password** on the sign-in page. The 6-digit code goes to `<reg>@student.sust.edu`, which only that student can open. They pick their own password, and the account becomes "Active" in the CR's list.
5. If a student tries to **register** with a reg no the CR already added, they get a clear message: use "Forgot password".
6. The CR can fix a misspelt name with **Edit name**. The developer has the same page for every batch (Developer Panel → Students).

Why this way: the CR does not choose or see anyone's password, and nobody can take over a classmate's account, because the code goes to the student's own university mail.

Every student added here appears automatically in the teachers' **attendance sheets** and **Class List** for the CSE 23 courses.

## Who sees what

| Person | Menu | Can not |
|---|---|---|
| Student | Schedule, Courses, Results, My Class, Notices, CR Election, Profile, Password | open the CR Panel, labs, teacher or developer pages |
| CR | the student menu + **CR Panel** (Students, Approvals, Lab Booking, Discussion) | change another batch, publish results |
| Teacher | Take Attendance, Class List, Report, Push to Class, Notices, Lab Bookings, Chat — for **their own courses only** | open another teacher's course, developer pages, student notes |
| Developer (`admin@sust.edu`) | everything above + Overview, Users, Students, Results, Approvals, CR Management, CR Election, Teachers & Courses | read a student's private notes |

The page hides what you can't use, but that is only for comfort: the Go server checks the role from the JWT on every request, so typing the address by hand gets "403 Forbidden".

## 3. The 3/1 routine

- The official routine is written once as a short list: day, first period, last period, course, room, teacher initials (`backend/internal/routine/routine31.go`, and the same list in `frontend/src/lib/routine31.ts`).
- From that list the server and the page build: the day's classes, the weekly grid (9 periods, lunch 12:45–1:45), the "Now in session" banner and the "Is a room free now?" check.
- Section A = odd roll, Section B = even roll, worked out from the reg no.
- There is no semester picker. After sign-in (and after a page refresh) the student lands on **Schedule**: "Today's classes" for their own section, with Prev / Today / Next, a Week view and a calendar for any date. Fridays and Saturdays show as the weekend.
- A new semester means editing only that list. The old 2/2 demo courses and their attendance code were removed, so nothing from 2/2 shows anywhere.
- Only CSE 23 reg nos (`2023331xxx`) are accepted on sign-up, and CSE 23 is the only batch for CRs, elections, results and notices (`RunningBatches` in `internal/auth/validation.go`).

## 4. Results

The portal **does not store anyone's marks**. The department already publishes results as a PDF, so:

1. The developer opens **Developer Panel → Results**, picks the batch, writes a title (for example "3/1 term final result") and pastes the PDF link.
2. Go checks: is the caller the developer? Is the link a full `https://` address (so a harmful `javascript:` link can never get in)? Is the batch a running batch?
3. Go saves the link in `published_results` and **posts a notice** to that batch: "Result published: …" with the link. Every student of the batch sees it on the Notice Board, and the link is clickable.
4. Students see all results of **their own batch** on the **Results** page, with an **Open PDF** button. A student of another batch does not see them.

### My notes (each student's own record)

- On the Results page a student can write down their **CGPA** and **course grades** (semester, course, grade), add or remove rows and save.
- It is saved in `result_notes` under the student's user id, which Go takes from the **JWT**, never from the request. So nobody can read or change another student's notes.
- Checks: CGPA must be between 0 and 4, at most 80 rows, short texts only.
- The CGPA shown on the Profile page comes from these notes. It is the student's own note, not an official record.

## 5. CR election

1. The developer opens **Developer Panel → CR Election**, ticks at least 2 candidates of CSE 23 and opens voting. Only one election can be open at a time.
2. Every CSE 23 student sees it under **CR Election** and votes once. Go checks: is the voter a student of that batch? Is the choice a candidate? Did they vote already? (A second vote gets "409 already voted".)
3. While voting is open, nobody sees the counts, so early votes don't sway the rest.
4. The developer closes the vote. The counts and the winner appear (a tie or zero votes gives no winner).
5. **Appoint winner** makes the winner the CR. They get the CR Panel on their next page load, and the old CR loses it.

## 6. Attendance and teachers

- A teacher sees only their own courses. Taking attendance marks the whole class present in one click; the teacher then taps the absent ones.
- A teacher can remove a student who did not register for the course (Class List); that student disappears from that course's sheet and report.
- The "Attendance" box on the student's Schedule page shows the real percentage from what teachers took (75% is needed to sit the exam).

## 7. Security in one table

| Threat | What stops it (in Go) |
|---|---|
| Stolen password list | bcrypt hashes only, never plain passwords |
| Guessing passwords | rate limit per IP + account lock after 5 tries |
| A student acting as a CR or developer | role checked on the server from the JWT on every request |
| A CR editing another batch | batch taken from the CR's own reg no |
| Reading another student's notes | notes keyed by the user id inside the JWT |
| A harmful link in a result | only `https://` links accepted, on server and page |
| Huge or odd request bodies | 64 KB limit, unknown JSON fields rejected |
| Taking over an added classmate's account | account has no password until the student uses the code sent to their own SUST mail |

## Where the code is

| Part | Backend | Frontend |
|---|---|---|
| CR adds students | `internal/auth/students.go` | `components/BatchStudents.tsx` |
| Results + my notes | `internal/resultpub/` | `components/Results.tsx` |
| 3/1 routine | `internal/routine/routine31.go` | `lib/routine31.ts` |
| Notices | `internal/notice/` | `components/NoticeBoard.tsx` |
| Teacher attendance | `internal/classroom/` | `components/TeacherPanel.tsx` |
| Tables | `migrations/000010_*`, `000011_published_results.up.sql` | — |

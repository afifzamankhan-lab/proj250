package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"sust-cse-portal/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// PostgresStore implements Store using PostgreSQL.
// Every query uses $1, $2 placeholders, so user input is never pasted into SQL
// (this is what prevents SQL injection).
type PostgresStore struct {
	db *db.DB
}

func NewPostgresStore(database *db.DB) *PostgresStore {
	return &PostgresStore{db: database}
}

func (s *PostgresStore) CreateStudent(ctx context.Context, email, passwordHash, regNo, fullName, authProvider string) (*UserRecord, error) {
	normEmail := strings.ToLower(strings.TrimSpace(email))
	normReg := strings.TrimSpace(regNo)

	var emailTaken, regTaken bool
	err := s.db.Pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = $1),
		       EXISTS(SELECT 1 FROM students WHERE reg_no = $2)
	`, normEmail, normReg).Scan(&emailTaken, &regTaken)
	if err != nil {
		return nil, err
	}
	if regTaken {
		return nil, ErrRegNoExists
	}
	if emailTaken {
		return nil, ErrEmailExists
	}

	info := ParseBatchInfo(normReg)
	if authProvider == "" {
		authProvider = "local"
	}

	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	rec := &UserRecord{
		Email: normEmail,
		Role:  "student",
		Student: &StudentProfileBrief{
			RegNo:        normReg,
			FullName:     fullName,
			AuthProvider: authProvider,
		},
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, role) VALUES ($1, $2, 'student')
		RETURNING id, created_at
	`, normEmail, passwordHash).Scan(&rec.ID, &rec.CreatedAt)
	if err != nil {
		return nil, mapUniqueViolation(err)
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO students (user_id, reg_no, full_name, batch, session, current_semester)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, rec.ID, normReg, fullName, info.Batch, info.Session, info.CurrentSemester).Scan(&rec.Student.StudentID)
	if err != nil {
		return nil, mapUniqueViolation(err)
	}

	enrichStudentProfile(rec.Student)
	return rec, tx.Commit(ctx)
}

// Day 7: also LEFT JOIN teachers, so a teacher's name/code is loaded at login.
const selectUserWithStudent = `
	SELECT u.id, u.email, u.password_hash, u.role, u.failed_login_attempts, u.locked_until, u.created_at, u.pending,
	       s.id, s.reg_no, s.full_name, s.current_semester, COALESCE(s.phone, ''), COALESCE(s.hall_name, ''),
	       t.id, t.teacher_code, t.full_name, t.designation
	FROM users u
	LEFT JOIN students s ON s.user_id = u.id
	LEFT JOIN teachers t ON t.user_id = u.id
`

// CreateTeacher inserts a users row (role 'teacher') and its teachers row in one transaction.
func (s *PostgresStore) CreateTeacher(ctx context.Context, email, passwordHash, teacherCode, fullName, designation string) (*UserRecord, error) {
	normEmail := strings.ToLower(strings.TrimSpace(email))
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	rec := &UserRecord{Email: normEmail, Role: "teacher",
		Teacher: &TeacherProfileBrief{TeacherCode: teacherCode, FullName: fullName, Designation: designation}}
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, role) VALUES ($1, $2, 'teacher')
		RETURNING id, created_at
	`, normEmail, passwordHash).Scan(&rec.ID, &rec.CreatedAt)
	if err != nil {
		return nil, mapUniqueViolation(err)
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO teachers (user_id, teacher_code, full_name, designation) VALUES ($1, $2, $3, $4)
		RETURNING id
	`, rec.ID, teacherCode, fullName, designation).Scan(&rec.Teacher.TeacherID)
	if err != nil {
		return nil, mapUniqueViolation(err)
	}
	return rec, tx.Commit(ctx)
}

// CreateAdmin inserts an admin account (Day 8 seed only).
func (s *PostgresStore) CreateAdmin(ctx context.Context, email, passwordHash string) (*UserRecord, error) {
	rec := &UserRecord{Email: strings.ToLower(strings.TrimSpace(email)), Role: "admin"}
	err := s.db.Pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, role) VALUES ($1, $2, 'admin')
		RETURNING id, created_at
	`, rec.Email, passwordHash).Scan(&rec.ID, &rec.CreatedAt)
	if err != nil {
		return nil, mapUniqueViolation(err)
	}
	return rec, nil
}

// ListUsers returns every account with its student or teacher profile.
func (s *PostgresStore) ListUsers(ctx context.Context) ([]UserRecord, error) {
	rows, err := s.db.Pool.Query(ctx, selectUserWithStudent+` ORDER BY u.role, u.email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []UserRecord
	for rows.Next() {
		rec, err := s.scanUser(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rec)
	}
	return list, rows.Err()
}

func (s *PostgresStore) FindByLogin(ctx context.Context, emailOrRegNo string) (*UserRecord, error) {
	needle := strings.ToLower(strings.TrimSpace(emailOrRegNo))
	return s.scanUser(s.db.Pool.QueryRow(ctx, selectUserWithStudent+` WHERE LOWER(u.email) = $1 OR s.reg_no = $1 LIMIT 1`, needle))
}

func (s *PostgresStore) FindByEmail(ctx context.Context, email string) (*UserRecord, error) {
	needle := strings.ToLower(strings.TrimSpace(email))
	return s.scanUser(s.db.Pool.QueryRow(ctx, selectUserWithStudent+` WHERE LOWER(u.email) = $1 LIMIT 1`, needle))
}

func (s *PostgresStore) FindByID(ctx context.Context, userID string) (*UserRecord, error) {
	return s.scanUser(s.db.Pool.QueryRow(ctx, selectUserWithStudent+` WHERE u.id = $1`, userID))
}

func (s *PostgresStore) ListStudents(ctx context.Context, batch string) ([]UserResponse, error) {
	query := selectUserWithStudent + ` WHERE u.role = 'student' AND s.id IS NOT NULL`
	var rows pgx.Rows
	var err error
	if strings.TrimSpace(batch) != "" {
		rows, err = s.db.Pool.Query(ctx, query+` AND s.batch = $1 ORDER BY s.reg_no ASC`, strings.TrimSpace(batch))
	} else {
		rows, err = s.db.Pool.Query(ctx, query+` ORDER BY s.reg_no ASC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []UserResponse
	for rows.Next() {
		u, err := s.scanUser(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, toUserResponse(u))
	}
	return list, rows.Err()
}

func (s *PostgresStore) UpdateStudentProfile(ctx context.Context, userID, fullName, phone, hallName string) (*UserRecord, error) {
	_, err := s.db.Pool.Exec(ctx, `
		UPDATE students
		SET full_name = $1, phone = $2, hall_name = COALESCE(NULLIF($3, ''), hall_name), updated_at = NOW()
		WHERE user_id = $4
	`, strings.TrimSpace(fullName), strings.TrimSpace(phone), strings.TrimSpace(hallName), userID)
	if err != nil {
		return nil, err
	}
	return s.FindByID(ctx, userID)
}

func (s *PostgresStore) scanUser(row pgx.Row) (*UserRecord, error) {
	var rec UserRecord
	var stID, reg, name, sem, phone, hall *string
	var tID, tCode, tName, tDesig *string
	err := row.Scan(&rec.ID, &rec.Email, &rec.PasswordHash, &rec.Role, &rec.FailedAttempts, &rec.LockedUntil, &rec.CreatedAt, &rec.Pending,
		&stID, &reg, &name, &sem, &phone, &hall, &tID, &tCode, &tName, &tDesig)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if stID != nil {
		st := &StudentProfileBrief{
			StudentID:       *stID,
			RegNo:           *reg,
			FullName:        *name,
			CurrentSemester: *sem,
		}
		if phone != nil {
			st.Phone = *phone
		}
		if hall != nil {
			st.HallName = *hall
		}
		enrichStudentProfile(st)
		rec.Student = st
	}
	if tID != nil {
		rec.Teacher = &TeacherProfileBrief{TeacherID: *tID, TeacherCode: *tCode, FullName: *tName, Designation: *tDesig}
	}
	return &rec, nil
}

func (s *PostgresStore) SetLoginFailures(ctx context.Context, userID string, attempts int, lockedUntil *time.Time) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE users SET failed_login_attempts = $1, locked_until = $2 WHERE id = $3`,
		attempts, lockedUntil, userID)
	return err
}

func (s *PostgresStore) UpdatePasswordAndRevokeSessions(ctx context.Context, userID, newHash string) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2`, newHash, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked = TRUE WHERE user_id = $1`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) SaveRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := s.db.Pool.Exec(ctx, `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, tokenHash, expiresAt)
	return err
}

func (s *PostgresStore) FindRefreshToken(ctx context.Context, tokenHash string) (*RefreshRecord, error) {
	var rt RefreshRecord
	err := s.db.Pool.QueryRow(ctx, `SELECT user_id, revoked, expires_at FROM refresh_tokens WHERE token_hash = $1`, tokenHash).
		Scan(&rt.UserID, &rt.Revoked, &rt.ExpiresAt)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	return &rt, nil
}

func (s *PostgresStore) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE refresh_tokens SET revoked = TRUE WHERE token_hash = $1`, tokenHash)
	return err
}

func mapUniqueViolation(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if strings.Contains(pgErr.ConstraintName, "email") {
			return ErrEmailExists
		}
		return ErrRegNoExists
	}
	return err
}

// SetPending marks a student as waiting for (true) or approved by (false) their CR.
func (s *PostgresStore) SetPending(ctx context.Context, userID string, pending bool) error {
	tag, err := s.db.Pool.Exec(ctx, `UPDATE users SET pending = $1, updated_at = NOW() WHERE id = $2 AND role IN ('student', 'teacher')`, pending, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// DeletePendingUser deletes a rejected signup (the students/teachers row goes too: ON DELETE CASCADE).
func (s *PostgresStore) DeletePendingUser(ctx context.Context, userID string) error {
	tag, err := s.db.Pool.Exec(ctx, `DELETE FROM users WHERE id = $1 AND role IN ('student', 'teacher') AND pending`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

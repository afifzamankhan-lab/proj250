package auth

import (
	"context"
	"time"
)

// UserRecord is the full user row as stored in the database.
// It contains the bcrypt PasswordHash, so it must NEVER be sent to the client.
// Always convert it with toUserResponse() before writing a response.
type UserRecord struct {
	ID             string
	Email          string
	PasswordHash   string
	Role           string
	FailedAttempts int
	LockedUntil    *time.Time
	CreatedAt      time.Time
	Pending        bool                 // new student waiting for CR approval (cannot log in yet)
	Student        *StudentProfileBrief // nil for non-students
	Teacher        *TeacherProfileBrief // nil for non-teachers (Day 7)
}

// RefreshRecord is one stored refresh token (only its SHA-256 hash is stored).
type RefreshRecord struct {
	UserID    string
	Revoked   bool
	ExpiresAt time.Time
}

// Store is the "repository" the auth Service talks to.
// Two implementations exist:
//   - PostgresStore (store_postgres.go): the real database
//   - MemoryStore   (store_memory.go):   used when PostgreSQL is not running (demo mode)
//
// Because the Service only knows this interface, the login/signup logic is
// written once and works with either storage.
type Store interface {
	CreateStudent(ctx context.Context, email, passwordHash, regNo, fullName, authProvider string) (*UserRecord, error)
	// CreateTeacher is used only by the server seed (Day 7). There is NO public
	// signup for teachers, so nobody can make themselves a teacher.
	CreateTeacher(ctx context.Context, email, passwordHash, teacherCode, fullName, designation string) (*UserRecord, error)
	// CreateAdmin is also seed-only (Day 8). Admins cannot be created from the API.
	CreateAdmin(ctx context.Context, email, passwordHash string) (*UserRecord, error)
	// ListUsers returns every account, for the Admin Panel (Day 8).
	ListUsers(ctx context.Context) ([]UserRecord, error)
	FindByLogin(ctx context.Context, emailOrRegNo string) (*UserRecord, error)
	FindByEmail(ctx context.Context, email string) (*UserRecord, error)
	FindByID(ctx context.Context, userID string) (*UserRecord, error)
	ListStudents(ctx context.Context, batch string) ([]UserResponse, error)
	UpdateStudentProfile(ctx context.Context, userID, fullName, phone, hallName string) (*UserRecord, error)
	SetLoginFailures(ctx context.Context, userID string, attempts int, lockedUntil *time.Time) error
	UpdatePasswordAndRevokeSessions(ctx context.Context, userID, newHash string) error
	// CR approval (Afif): pending students cannot log in until approved.
	SetPending(ctx context.Context, userID string, pending bool) error
	// DeletePendingStudent removes a rejected signup. It never deletes an approved account.
	DeletePendingStudent(ctx context.Context, userID string) error

	SaveRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	FindRefreshToken(ctx context.Context, tokenHash string) (*RefreshRecord, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

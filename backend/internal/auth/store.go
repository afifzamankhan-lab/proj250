package auth

import (
	"context"
	"time"
)

// UserRecord: database e ja thake, pura user row.
// ete bcrypt PasswordHash ase, tai eta kokhono client e pathabi NA.
// response likhar age sob shomoy toUserResponse() diye bodlabi.
type UserRecord struct {
	ID             string
	Email          string
	PasswordHash   string
	Role           string
	FailedAttempts int
	LockedUntil    *time.Time
	CreatedAt      time.Time
	Pending        bool                 // notun student CR approval er opekkhay (ekhono login korte pare na)
	Student        *StudentProfileBrief // student na hole nil
	Teacher        *TeacherProfileBrief // teacher na hole nil (Day 7)
}

// RefreshRecord: ekta save kora refresh token (shudhu SHA-256 hash).
type RefreshRecord struct {
	UserID    string
	Revoked   bool
	ExpiresAt time.Time
}

// Store: auth Service ei "repository" er shathe kotha bole.
// duita implementation:
// - PostgresStore (store_postgres.go): asol database
// - MemoryStore   (store_memory.go):   PostgreSQL na cholle (demo mode)
//
// Service shudhu ei interface chine, tai login/signup er logic ekbar
// likhlei duita storage e i kaj kore.
type Store interface {
	CreateStudent(ctx context.Context, email, passwordHash, regNo, fullName, authProvider string) (*UserRecord, error)
	// CreateTeacher: shudhu server er seed use kore (Day 7). teacher er public
	// signup NAI, tai keu nije nije teacher hote pare na.
	CreateTeacher(ctx context.Context, email, passwordHash, teacherCode, fullName, designation string) (*UserRecord, error)
	// CreateAdmin: eta o shudhu seed (Day 8). API diye admin banano jay na.
	CreateAdmin(ctx context.Context, email, passwordHash string) (*UserRecord, error)
	// ListUsers: Admin Panel er jonno sob account (Day 8).
	ListUsers(ctx context.Context) ([]UserRecord, error)
	FindByLogin(ctx context.Context, emailOrRegNo string) (*UserRecord, error)
	FindByEmail(ctx context.Context, email string) (*UserRecord, error)
	FindByID(ctx context.Context, userID string) (*UserRecord, error)
	ListStudents(ctx context.Context, batch string) ([]UserResponse, error)
	UpdateStudentProfile(ctx context.Context, userID, fullName, phone, hallName string) (*UserRecord, error)
	SetLoginFailures(ctx context.Context, userID string, attempts int, lockedUntil *time.Time) error
	UpdatePasswordAndRevokeSessions(ctx context.Context, userID, newHash string) error
	// approval (Afif): pending student/teacher approve na hole login korte pare na.
	SetPending(ctx context.Context, userID string, pending bool) error
	// DeletePendingUser: reject kora signup muche. approve hoye jawa account kokhono muche na.
	DeletePendingUser(ctx context.Context, userID string) error

	SaveRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	FindRefreshToken(ctx context.Context, tokenHash string) (*RefreshRecord, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

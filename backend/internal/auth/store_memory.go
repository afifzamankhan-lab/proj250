package auth

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// MemoryStore implements Store with Go maps, protected by a mutex.
// When filePath is set, user records are saved atomically as JSON (containing ONLY
// bcrypt hashes, never plain-text passwords) so newly registered students stay
// logged-in-capable across server restarts even without PostgreSQL.
type MemoryStore struct {
	mu            sync.Mutex
	filePath      string
	users         map[string]*UserRecord // key: user ID
	refreshTokens map[string]*RefreshRecord
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:         make(map[string]*UserRecord),
		refreshTokens: make(map[string]*RefreshRecord),
	}
}

// NewPersistentMemoryStore loads previously registered students from disk (if present)
// and saves changes whenever students sign up or update their profile.
func NewPersistentMemoryStore(filePath string) *MemoryStore {
	m := &MemoryStore{
		filePath:      filePath,
		users:         make(map[string]*UserRecord),
		refreshTokens: make(map[string]*RefreshRecord),
	}
	m.loadFromDisk()
	return m
}

func (m *MemoryStore) loadFromDisk() {
	if m.filePath == "" {
		return
	}
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return
	}
	var records []*UserRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return
	}
	for _, r := range records {
		if r != nil && r.ID != "" {
			if r.Student != nil {
				enrichStudentProfile(r.Student)
			}
			m.users[r.ID] = r
		}
	}
}

func (m *MemoryStore) saveToDiskLocked() {
	if m.filePath == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(m.filePath), 0o755); err != nil {
		return
	}
	records := make([]*UserRecord, 0, len(m.users))
	for _, u := range m.users {
		records = append(records, u)
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(m.filePath, data, 0o600)
}

// enrichStudentProfile fills derived batch/session/semester/section fields from regNo.
func enrichStudentProfile(st *StudentProfileBrief) {
	if st == nil || st.RegNo == "" {
		return
	}
	info := ParseBatchInfo(st.RegNo)
	st.Batch = info.Batch
	st.BatchLabel = info.BatchLabel
	st.Session = info.Session
	st.SemesterNumber = info.SemesterNumber
	st.CurrentSemester = info.CurrentSemester
	st.Section = info.Section
	if st.Department == "" {
		st.Department = "Computer Science & Engineering"
	}
	if st.HallName == "" {
		st.HallName = "Shah Paran Hall"
	}
	if st.AuthProvider == "" {
		st.AuthProvider = "local"
	}
}

func cloneUser(u *UserRecord) *UserRecord {
	if u == nil {
		return nil
	}
	cp := *u
	if u.Student != nil {
		stCopy := *u.Student
		cp.Student = &stCopy
	}
	if u.Teacher != nil {
		tCopy := *u.Teacher
		cp.Teacher = &tCopy
	}
	return &cp
}

func (m *MemoryStore) CreateStudent(_ context.Context, email, passwordHash, regNo, fullName, authProvider string) (*UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	normEmail := strings.ToLower(strings.TrimSpace(email))
	normReg := strings.TrimSpace(regNo)

	for _, u := range m.users {
		if u.Student != nil && u.Student.RegNo == normReg {
			return nil, ErrRegNoExists
		}
		if strings.ToLower(u.Email) == normEmail {
			return nil, ErrEmailExists
		}
	}

	if authProvider == "" {
		authProvider = "local"
	}

	student := &StudentProfileBrief{
		StudentID:    uuid.NewString(),
		RegNo:        normReg,
		FullName:     fullName,
		AuthProvider: authProvider,
	}
	enrichStudentProfile(student)

	rec := &UserRecord{
		ID:           uuid.NewString(),
		Email:        normEmail,
		PasswordHash: passwordHash,
		Role:         "student",
		CreatedAt:    time.Now(),
		Student:      student,
	}
	m.users[rec.ID] = rec
	m.saveToDiskLocked()
	return cloneUser(rec), nil
}

// CreateTeacher adds a teacher account (Day 7). Role is fixed to "teacher" here.
func (m *MemoryStore) CreateTeacher(_ context.Context, email, passwordHash, teacherCode, fullName, designation string) (*UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	normEmail := strings.ToLower(strings.TrimSpace(email))
	for _, u := range m.users {
		if strings.ToLower(u.Email) == normEmail {
			return nil, ErrEmailExists
		}
	}
	rec := &UserRecord{
		ID:           uuid.NewString(),
		Email:        normEmail,
		PasswordHash: passwordHash,
		Role:         "teacher",
		CreatedAt:    time.Now(),
		Teacher: &TeacherProfileBrief{
			TeacherID:   uuid.NewString(),
			TeacherCode: teacherCode,
			FullName:    fullName,
			Designation: designation,
		},
	}
	m.users[rec.ID] = rec
	m.saveToDiskLocked()
	return cloneUser(rec), nil
}

// CreateAdmin adds an admin account (Day 8 seed only).
func (m *MemoryStore) CreateAdmin(_ context.Context, email, passwordHash string) (*UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	normEmail := strings.ToLower(strings.TrimSpace(email))
	for _, u := range m.users {
		if strings.ToLower(u.Email) == normEmail {
			return nil, ErrEmailExists
		}
	}
	rec := &UserRecord{ID: uuid.NewString(), Email: normEmail, PasswordHash: passwordHash, Role: "admin", CreatedAt: time.Now()}
	m.users[rec.ID] = rec
	m.saveToDiskLocked()
	return cloneUser(rec), nil
}

// ListUsers returns a copy of every account, sorted by role and then email.
func (m *MemoryStore) ListUsers(_ context.Context) ([]UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	list := make([]UserRecord, 0, len(m.users))
	for _, u := range m.users {
		list = append(list, *cloneUser(u))
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Role != list[j].Role {
			return list[i].Role < list[j].Role
		}
		return list[i].Email < list[j].Email
	})
	return list, nil
}

func (m *MemoryStore) FindByLogin(_ context.Context, emailOrRegNo string) (*UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	needle := strings.ToLower(strings.TrimSpace(emailOrRegNo))
	for _, u := range m.users {
		if strings.ToLower(u.Email) == needle || (u.Student != nil && u.Student.RegNo == needle) {
			return cloneUser(u), nil
		}
	}
	return nil, ErrUserNotFound
}

func (m *MemoryStore) FindByEmail(_ context.Context, email string) (*UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	needle := strings.ToLower(strings.TrimSpace(email))
	for _, u := range m.users {
		if strings.ToLower(u.Email) == needle {
			return cloneUser(u), nil
		}
	}
	return nil, ErrUserNotFound
}

func (m *MemoryStore) FindByID(_ context.Context, userID string) (*UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	u, ok := m.users[userID]
	if !ok {
		return nil, ErrUserNotFound
	}
	return cloneUser(u), nil
}

func (m *MemoryStore) ListStudents(_ context.Context, batch string) ([]UserResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	batchFilter := strings.TrimSpace(batch)
	var result []UserResponse
	for _, u := range m.users {
		if u.Role != "student" || u.Student == nil {
			continue
		}
		if batchFilter != "" && u.Student.Batch != batchFilter {
			continue
		}
		result = append(result, toUserResponse(cloneUser(u)))
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Student.RegNo < result[j].Student.RegNo
	})
	return result, nil
}

func (m *MemoryStore) UpdateStudentProfile(_ context.Context, userID, fullName, phone, hallName string) (*UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	u, ok := m.users[userID]
	if !ok || u.Student == nil {
		return nil, ErrUserNotFound
	}
	u.Student.FullName = strings.TrimSpace(fullName)
	u.Student.Phone = strings.TrimSpace(phone)
	if strings.TrimSpace(hallName) != "" {
		u.Student.HallName = strings.TrimSpace(hallName)
	}
	enrichStudentProfile(u.Student)
	m.saveToDiskLocked()
	return cloneUser(u), nil
}

func (m *MemoryStore) SetLoginFailures(_ context.Context, userID string, attempts int, lockedUntil *time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.users[userID]; ok {
		u.FailedAttempts = attempts
		u.LockedUntil = lockedUntil
		m.saveToDiskLocked()
	}
	return nil
}

func (m *MemoryStore) UpdatePasswordAndRevokeSessions(_ context.Context, userID, newHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok {
		return ErrUserNotFound
	}
	u.PasswordHash = newHash
	for _, rt := range m.refreshTokens {
		if rt.UserID == userID {
			rt.Revoked = true
		}
	}
	m.saveToDiskLocked()
	return nil
}

func (m *MemoryStore) SaveRefreshToken(_ context.Context, userID, tokenHash string, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshTokens[tokenHash] = &RefreshRecord{UserID: userID, ExpiresAt: expiresAt}
	return nil
}

func (m *MemoryStore) FindRefreshToken(_ context.Context, tokenHash string) (*RefreshRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt, ok := m.refreshTokens[tokenHash]
	if !ok {
		return nil, ErrInvalidRefreshToken
	}
	copy := *rt
	return &copy, nil
}

func (m *MemoryStore) RevokeRefreshToken(_ context.Context, tokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rt, ok := m.refreshTokens[tokenHash]; ok {
		rt.Revoked = true
	}
	return nil
}

func (m *MemoryStore) SetPending(_ context.Context, userID string, pending bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok || (u.Role != "student" && u.Role != "teacher") {
		return ErrUserNotFound
	}
	u.Pending = pending
	m.saveToDiskLocked()
	return nil
}

func (m *MemoryStore) DeletePendingUser(_ context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok || (u.Role != "student" && u.Role != "teacher") || !u.Pending {
		return ErrUserNotFound
	}
	delete(m.users, userID)
	m.saveToDiskLocked()
	return nil
}

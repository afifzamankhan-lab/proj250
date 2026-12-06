// Package discussion - Authored by Usama (2023331088) - Day 7
// Class discussion channels:
//   - "batch-2023" ... one channel per batch: that batch's students + teachers
//   - "cr-council"     CRs of every batch + teachers (CR management, lab clashes, class planning)
package discussion

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const CRCouncil = "cr-council"

var (
	ErrNoChannel       = errors.New("channel not found")
	ErrNoAccess        = errors.New("you are not a member of this channel")
	ErrBadBody         = errors.New("message must be between 1 and 1000 characters")
	ErrCannotDelete    = errors.New("you can only delete your own messages")
	ErrMessageNotFound = errors.New("message not found")
)

type Channel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Message struct {
	ID         string    `json:"id"`
	ChannelID  string    `json:"channel_id"`
	Body       string    `json:"body"`
	AuthorID   string    `json:"-"`
	AuthorName string    `json:"author_name"`
	AuthorRole string    `json:"author_role"`
	AuthorReg  string    `json:"author_reg"`
	IsCR       bool      `json:"is_cr"`
	CreatedAt  time.Time `json:"created_at"`
}

type Caller struct {
	UserID string
	Role   string
	RegNo  string
	Name   string
}

type PostRequest struct {
	Body string `json:"body"`
}

type Service struct {
	store          Store
	crs            map[string]bool
	crCheck        func(regNo string) bool
	runningBatches []string
}

func NewService(store Store, crRegNos, runningBatches []string) *Service {
	crs := map[string]bool{}
	for _, r := range crRegNos {
		crs[strings.TrimSpace(r)] = true
	}
	return &Service{store: store, crs: crs, runningBatches: runningBatches}
}

func isStaff(role string) bool { return role == "teacher" || role == "admin" }

func batchOf(regNo string) string {
	if len(regNo) >= 4 {
		return regNo[:4]
	}
	return ""
}

func (s *Service) IsCR(c Caller) bool { return c.Role == "student" && s.isCR(c.RegNo) }

// ChannelsFor lists the channels this user may open. The same rule is used by
// canAccess, so a student cannot read another batch's channel by typing its id.
func (s *Service) ChannelsFor(c Caller) []Channel {
	out := []Channel{}
	for _, b := range s.runningBatches {
		ch := Channel{ID: "batch-" + b, Name: "CSE " + b[2:] + " Class",
			Description: "Students of CSE " + b[2:] + ", their CR and teachers"}
		if s.canAccess(c, ch.ID) {
			out = append(out, ch)
		}
	}
	if s.canAccess(c, CRCouncil) {
		out = append(out, Channel{ID: CRCouncil, Name: "CR Council",
			Description: "Class Representatives of every batch + teachers: lab clashes, class planning"})
	}
	return out
}

func (s *Service) canAccess(c Caller, channelID string) bool {
	if isStaff(c.Role) {
		return true
	}
	if channelID == CRCouncil {
		return s.IsCR(c)
	}
	return c.Role == "student" && channelID == "batch-"+batchOf(c.RegNo)
}

func (s *Service) exists(channelID string) bool {
	if channelID == CRCouncil {
		return true
	}
	for _, b := range s.runningBatches {
		if channelID == "batch-"+b {
			return true
		}
	}
	return false
}

func (s *Service) check(c Caller, channelID string) error {
	if !s.exists(channelID) {
		return ErrNoChannel
	}
	if !s.canAccess(c, channelID) {
		return ErrNoAccess
	}
	return nil
}

// Messages returns the latest 100 messages of a channel, oldest first (chat order).
func (s *Service) Messages(ctx context.Context, c Caller, channelID string) ([]Message, error) {
	if err := s.check(c, channelID); err != nil {
		return nil, err
	}
	list, err := s.store.Latest(ctx, channelID, 100)
	if list == nil {
		list = []Message{}
	}
	return list, err
}

func (s *Service) Post(ctx context.Context, c Caller, channelID string, req PostRequest) (*Message, error) {
	if err := s.check(c, channelID); err != nil {
		return nil, err
	}
	body := cleanText(req.Body)
	if n := utf8.RuneCountInString(body); n < 1 || n > 1000 {
		return nil, ErrBadBody
	}
	m := &Message{ChannelID: channelID, Body: body, AuthorID: c.UserID, AuthorName: c.Name,
		AuthorRole: c.Role, AuthorReg: c.RegNo, IsCR: s.IsCR(c)}
	if err := s.store.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

// Delete: your own message, or any message if you are a teacher (moderation).
func (s *Service) Delete(ctx context.Context, c Caller, id string) error {
	m, err := s.store.Find(ctx, id)
	if err != nil {
		return err
	}
	if !isStaff(c.Role) && m.AuthorID != c.UserID {
		return ErrCannotDelete
	}
	return s.store.Delete(ctx, id)
}

// cleanText removes invisible control characters but keeps new lines.
func cleanText(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}

// SetCRChecker (Usama): CRs now live in the database and change every year.
// When set, this is asked instead of the fixed CR_REG_NOS list.
func (s *Service) SetCRChecker(isCR func(regNo string) bool) { s.crCheck = isCR }

func (s *Service) isCR(regNo string) bool {
	if s.crCheck != nil {
		return s.crCheck(regNo)
	}
	return s.crs[regNo]
}

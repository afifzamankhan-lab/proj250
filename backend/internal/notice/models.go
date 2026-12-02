// Package notice - Authored by Afif Zaman Khan (2023331020) - Day 6
// Batch-targeted notice board: CRs and teachers post, students read their batch's feed.
package notice

import "time"

// Notice is one announcement shown on the portal's notice board.
type Notice struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Category    string    `json:"category"`     // Academic, Exam, Class, Event, General
	TargetBatch string    `json:"target_batch"` // "2021".."2025" or "all"
	IsUrgent    bool      `json:"is_urgent"`
	AuthorID    string    `json:"-"` // internal only: never sent to the browser
	AuthorName  string    `json:"author_name"`
	AuthorRegNo string    `json:"author_reg_no,omitempty"`
	AuthorRole  string    `json:"author_role"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateRequest is the JSON body for POST /api/v1/notices.
// There is no "author" field: the author always comes from the verified JWT,
// so nobody can post a notice in someone else's name.
type CreateRequest struct {
	Title       string `json:"title" validate:"required"`
	Content     string `json:"content" validate:"required"`
	Category    string `json:"category" validate:"required"`
	TargetBatch string `json:"target_batch" validate:"required"`
	IsUrgent    bool   `json:"is_urgent"`
}

// Author is the logged-in user taken from the JWT (plus their display name).
type Author struct {
	UserID string
	Role   string
	RegNo  string
	Name   string
}

// Permissions tells the frontend whether to show the "Post Notice" form.
type Permissions struct {
	CanPost        bool     `json:"can_post"`
	IsCR           bool     `json:"is_cr"`
	AllowedBatches []string `json:"allowed_batches"`
}

// Categories accepted by the API (anything else is rejected).
var Categories = []string{"Academic", "Exam", "Class", "Event", "General"}

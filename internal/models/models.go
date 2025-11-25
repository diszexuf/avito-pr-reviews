package models

import "time"

type User struct {
	UserId   string `db:"user_id"`
	Username string `db:"username"`
	TeamName string `db:"team_name"`
	IsActive bool   `db:"is_active"`
}

type TeamMember struct {
	UserId   string `db:"user_id"`
	Username string `db:"username"`
	IsActive bool   `db:"is_active"`
}

type Team struct {
	TeamName string
	Members  []TeamMember
}

type PullRequest struct {
	PullRequestId     string
	PullRequestName   string
	AuthorId          string
	Status            string
	AssignedReviewers []string
	CreatedAt         *time.Time
	MergedAt          *time.Time
}

type PullRequestShort struct {
	PullRequestId   string
	PullRequestName string
	AuthorId        string
	Status          string
}

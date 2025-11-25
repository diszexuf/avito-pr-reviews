package service

import (
	"avito-pr-reviews/internal/api"
	"avito-pr-reviews/internal/models"
	"context"
)

type UserRepository interface {
	GetById(ctx context.Context, userID string) (*models.User, error)
	SetActive(ctx context.Context, userID string, active bool) error
	GetActiveTeamMembersExcept(ctx context.Context, teamName, excludeUserID string) ([]models.User, error)
	UserExists(ctx context.Context, userID string) (bool, error)
	GetReviewerStatistics(ctx context.Context, userID string) (int, error)
}

type PRRepository interface {
	GetPR(ctx context.Context, prID string) (*models.PullRequest, error)
	CreatePR(ctx context.Context, prID, prName, authorID string, reviewers []string) (*models.PullRequest, error)
	MergePR(ctx context.Context, prID string) error
	ReplaceReviewer(ctx context.Context, prID, oldReviewerID, newReviewerID string) error
	GetPRsByReviewer(ctx context.Context, userID string) ([]models.PullRequestShort, error)
	IsReviewerAssigned(ctx context.Context, prID, userID string) (bool, error)
	IsMerged(ctx context.Context, prID string) (bool, error)
	PRExists(ctx context.Context, prID string) (bool, error)
}

type TeamRepository interface {
	GetTeam(ctx context.Context, teamName string) (*models.Team, error)
	CreateTeam(ctx context.Context, team api.Team) error
	TeamExists(ctx context.Context, teamName string) (bool, error)
}

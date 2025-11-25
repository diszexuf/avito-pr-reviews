package handlers

import (
	"avito-pr-reviews/internal/api"
	"context"
)

type UserService interface {
	SetIsActive(ctx context.Context, userId string, isActive bool) (*api.User, error)
	GetReview(ctx context.Context, userId string) ([]api.PullRequestShort, error)
	GetStatistics(ctx context.Context, userId string) (int, error)
}

type TeamService interface {
	CreateTeam(ctx context.Context, team api.Team) (*api.Team, error)
	GetTeam(ctx context.Context, teamName string) (*api.Team, error)
}

type PRService interface {
	CreatePR(ctx context.Context, req api.PostPullRequestCreateJSONRequestBody) (*api.PullRequest, error)
	MergePR(ctx context.Context, prID string) (*api.PullRequest, error)
	ReassignReviewer(ctx context.Context, prID, oldUserID string) (*api.PullRequest, string, error)
}

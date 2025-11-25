package service

import (
	"avito-pr-reviews/internal/api"
	"avito-pr-reviews/internal/mappers"
	"context"
	"database/sql"
	"errors"
	"math/rand"
)

type PRService struct {
	prRepo   PRRepository
	userRepo UserRepository
}

func NewPRService(prRepo PRRepository, userRepo UserRepository) *PRService {
	return &PRService{prRepo: prRepo, userRepo: userRepo}
}

func (s *PRService) CreatePR(ctx context.Context, req api.PostPullRequestCreateJSONRequestBody) (*api.PullRequest, error) {
	if exists, err := s.prRepo.PRExists(ctx, req.PullRequestId); err != nil {
		return nil, err
	} else if exists {
		return nil, errors.New("PR_EXISTS")
	}

	author, err := s.userRepo.GetById(ctx, req.AuthorId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("NOT_FOUND")
		}
		return nil, err
	}

	candidates, err := s.userRepo.GetActiveTeamMembersExcept(ctx, author.TeamName, author.UserId)
	if err != nil {
		return nil, err
	}

	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	var reviewers []string
	for i := 0; i < min(2, len(candidates)); i++ {
		reviewers = append(reviewers, candidates[i].UserId)
	}

	pr, err := s.prRepo.CreatePR(ctx, req.PullRequestId, req.PullRequestName, req.AuthorId, reviewers)
	if err != nil {
		return nil, err
	}
	return mappers.ToApiPR(*pr), nil
}

func (s *PRService) MergePR(ctx context.Context, prID string) (*api.PullRequest, error) {
	err := s.prRepo.MergePR(ctx, prID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("NOT_FOUND")
		}
		return nil, err
	}

	pr, err := s.prRepo.GetPR(ctx, prID)
	if err != nil {
		return nil, err
	}

	return mappers.ToApiPR(*pr), nil
}

func (s *PRService) ReassignReviewer(ctx context.Context, prID, oldUserID string) (*api.PullRequest, string, error) {
	isMerged, err := s.prRepo.IsMerged(ctx, prID)
	if err != nil {
		return nil, "", err
	}
	if isMerged {
		return nil, "", errors.New("PR_MERGED")
	}

	assigned, err := s.prRepo.IsReviewerAssigned(ctx, prID, oldUserID)
	if err != nil {
		return nil, "", err
	}
	if !assigned {
		return nil, "", errors.New("NOT_ASSIGNED")
	}

	oldUser, err := s.userRepo.GetById(ctx, oldUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", errors.New("NOT_FOUND")
		}
		return nil, "", err
	}

	candidates, err := s.userRepo.GetActiveTeamMembersExcept(ctx, oldUser.TeamName, oldUserID)
	if err != nil {
		return nil, "", err
	}

	if len(candidates) == 0 {
		return nil, "", errors.New("NO_CANDIDATE")
	}

	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	newID := candidates[0].UserId

	if err := s.prRepo.ReplaceReviewer(ctx, prID, oldUserID, newID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", errors.New("NOT_ASSIGNED")
		}
		return nil, "", err
	}

	pr, err := s.prRepo.GetPR(ctx, prID)
	if err != nil {
		return nil, "", err
	}

	return mappers.ToApiPR(*pr), newID, nil
}

package service

import (
	"avito-pr-reviews/internal/api"
	"avito-pr-reviews/internal/mappers"
	"context"
)

type UserService struct {
	userRepository UserRepository
	prRepository   PRRepository
}

func NewUserService(userRepository UserRepository, prRepository PRRepository) *UserService {
	return &UserService{userRepository: userRepository, prRepository: prRepository}
}

func (s *UserService) SetIsActive(ctx context.Context, userId string, isActive bool) (*api.User, error) {
	user, err := s.userRepository.GetById(ctx, userId)
	if err != nil {
		return nil, err
	}

	if user.IsActive == isActive {
		return mappers.ToApiUser(*user), nil
	}

	err = s.userRepository.SetActive(ctx, userId, isActive)
	if err != nil {
		return nil, err
	}

	user.IsActive = isActive
	return mappers.ToApiUser(*user), nil
}

func (s *UserService) GetReview(ctx context.Context, userId string) ([]api.PullRequestShort, error) {
	exists, err := s.userRepository.UserExists(ctx, userId)
	if err != nil {
		return nil, err
	}

	if !exists {
		return []api.PullRequestShort{}, nil
	}

	prs, err := s.prRepository.GetPRsByReviewer(ctx, userId)
	if err != nil {
		return nil, err
	}

	return mappers.ToApiPRShorts(prs), nil
}

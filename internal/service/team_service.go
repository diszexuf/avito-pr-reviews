package service

import (
	"avito-pr-reviews/internal/api"
	"avito-pr-reviews/internal/mappers"
	"context"
	"errors"
)

type TeamService struct {
	teamRepository TeamRepository
}

func NewTeamService(teamRepository TeamRepository) *TeamService {
	return &TeamService{teamRepository: teamRepository}
}

func (s *TeamService) CreateTeam(ctx context.Context, team api.Team) (*api.Team, error) {
	exists, err := s.teamRepository.TeamExists(ctx, team.TeamName)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, errors.New("TEAM_EXISTS")
	}

	err = s.teamRepository.CreateTeam(ctx, team)
	if err != nil {
		return nil, err
	}

	return &team, nil
}

func (s *TeamService) GetTeam(ctx context.Context, teamName string) (*api.Team, error) {
	team, err := s.teamRepository.GetTeam(ctx, teamName)
	if err != nil {
		return nil, err
	}

	return mappers.ToApiTeam(*team), nil
}

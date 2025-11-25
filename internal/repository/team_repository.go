package repository

import (
	"avito-pr-reviews/internal/api"
	"avito-pr-reviews/internal/models"
	"context"
	"github.com/jmoiron/sqlx"
)

type TeamRepository struct {
	db *sqlx.DB
}

func NewTeamRepository(db *sqlx.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	var members []models.TeamMember

	err := r.db.SelectContext(ctx, &members, `select user_id, username, is_active from users where team_name = $1`, teamName)
	if err != nil {
		return nil, err
	}

	return &models.Team{
		TeamName: teamName,
		Members:  members,
	}, nil
}

func (r *TeamRepository) CreateTeam(ctx context.Context, team api.Team) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `insert into teams (team_name) values ($1)`, team.TeamName)
	if err != nil {
		return err
	}

	for _, member := range team.Members {
		_, err = tx.ExecContext(ctx,
			`insert into users (user_id, username, team_name, is_active) 
			 values ($1, $2, $3, $4)
			 on conflict (user_id) do update set
			     username = excluded.username, 
			     team_name = excluded.team_name, 
			     is_active = excluded.is_active`,
			member.UserId, member.Username, team.TeamName, member.IsActive)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *TeamRepository) TeamExists(ctx context.Context, teamName string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists,
		`select exists(select 1 from teams where team_name = $1)`, teamName)
	return exists, err
}

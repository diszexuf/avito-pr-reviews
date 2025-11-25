package repository

import (
	"avito-pr-reviews/internal/models"
	"context"
	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetById(ctx context.Context, userID string) (*models.User, error) {
	var user models.User

	err := r.db.GetContext(ctx, &user, `select user_id, username, team_name, is_active from users where user_id = $1`, userID)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) SetActive(ctx context.Context, userID string, active bool) error {
	_, err := r.db.ExecContext(ctx, `update users set is_active = $1 where user_id = $2`, active, userID)
	return err
}

func (r *UserRepository) GetActiveTeamMembersExcept(ctx context.Context, teamName, excludeUserID string) ([]models.User, error) {
	var users []models.User

	err := r.db.SelectContext(ctx, &users,
		`select user_id, username, team_name, is_active 
		 from users 
		 where team_name = $1 and is_active = true and user_id != $2 
		 order by random() 
		 limit 10`, teamName, excludeUserID)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserRepository) UserExists(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists, `select exists(select 1 from users where user_id = $1)`, userID)
	return exists, err
}

func (r *UserRepository) GetReviewerStatistics(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.db.GetContext(ctx, &count,
		`select count(*) from pr_reviewers where user_id = $1`, userID)
	return count, err
}

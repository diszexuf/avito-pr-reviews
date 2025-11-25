package repository

import (
	"avito-pr-reviews/internal/models"
	"context"
	"database/sql"
	"errors"
	"github.com/jmoiron/sqlx"
	"time"
)

type PRRepository struct {
	db *sqlx.DB
}

func NewPRRepository(db *sqlx.DB) *PRRepository {
	return &PRRepository{db: db}
}

func (r *PRRepository) CreatePR(ctx context.Context, prId, prName, authorId string, reviewers []string) (*models.PullRequest, error) {
	exists, err := r.PRExists(ctx, prId)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("pull request with this Id already exists")
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	now := time.Now()
	_, err = tx.ExecContext(ctx,
		`insert into pull_requests (pull_request_id, pull_request_name, author_id, status, created_at) 
		 values ($1, $2, $3, $4, $5)`,
		prId, prName, authorId, "OPEN", now)
	if err != nil {
		return nil, err
	}

	for i, reviewerId := range reviewers {
		if i >= 2 {
			break
		}
		_, err = tx.ExecContext(ctx,
			`insert into pr_reviewers (pull_request_id, user_id) values ($1, $2)`,
			prId, reviewerId)
		if err != nil {
			return nil, err
		}
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return &models.PullRequest{
		PullRequestId:     prId,
		PullRequestName:   prName,
		AuthorId:          authorId,
		Status:            "OPEN",
		AssignedReviewers: reviewers,
		CreatedAt:         &now,
	}, nil
}

func (r *PRRepository) GetPR(ctx context.Context, prID string) (*models.PullRequest, error) {
	var dbPR struct {
		PullRequestId   string       `db:"pull_request_id"`
		PullRequestName string       `db:"pull_request_name"`
		AuthorId        string       `db:"author_id"`
		Status          string       `db:"status"`
		CreatedAt       time.Time    `db:"created_at"`
		MergedAt        sql.NullTime `db:"merged_at"`
	}

	err := r.db.GetContext(ctx, &dbPR,
		`select pull_request_id, pull_request_name, author_id, status, created_at, merged_at 
		 from pull_requests where pull_request_id = $1`, prID)
	if err != nil {
		return nil, err
	}

	var reviewers []string
	err = r.db.SelectContext(ctx, &reviewers,
		`select user_id from pr_reviewers where pull_request_id = $1 order by user_id`, prID)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if reviewers == nil {
		reviewers = []string{}
	}

	pr := &models.PullRequest{
		PullRequestId:     dbPR.PullRequestId,
		PullRequestName:   dbPR.PullRequestName,
		AuthorId:          dbPR.AuthorId,
		Status:            dbPR.Status,
		AssignedReviewers: reviewers,
		CreatedAt:         &dbPR.CreatedAt,
	}

	if dbPR.MergedAt.Valid {
		pr.MergedAt = &dbPR.MergedAt.Time
	}

	return pr, nil
}

func (r *PRRepository) MergePR(ctx context.Context, prId string) error {
	result, err := r.db.ExecContext(ctx,
		`update pull_requests 
		 set status = 'MERGED', merged_at = coalesce(merged_at, $1)
		 where pull_request_id = $2`,
		time.Now(), prId)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *PRRepository) ReplaceReviewer(ctx context.Context, prId, oldReviewerId, newReviewerId string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		`delete from pr_reviewers where pull_request_id = $1 and user_id = $2`,
		prId, oldReviewerId)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("reviewer not assigned")
	}

	_, err = tx.ExecContext(ctx,
		`insert into pr_reviewers (pull_request_id, user_id) values ($1, $2)
		 on conflict (pull_request_id, user_id) do nothing `,
		prId, newReviewerId)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PRRepository) GetPRsByReviewer(ctx context.Context, userID string) ([]models.PullRequestShort, error) {
	var dbPRs []struct {
		PullRequestId   string `db:"pull_request_id"`
		PullRequestName string `db:"pull_request_name"`
		AuthorId        string `db:"author_id"`
		Status          string `db:"status"`
	}

	err := r.db.SelectContext(ctx, &dbPRs,
		`select pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status
		 from pull_requests pr
		 inner join pr_reviewers rev on pr.pull_request_id = rev.pull_request_id
		 where rev.user_id = $1
		 order by pr.created_at desc`, userID)
	if err != nil {
		return nil, err
	}

	prs := make([]models.PullRequestShort, len(dbPRs))
	for i, p := range dbPRs {
		prs[i] = models.PullRequestShort{
			PullRequestId:   p.PullRequestId,
			PullRequestName: p.PullRequestName,
			AuthorId:        p.AuthorId,
			Status:          p.Status,
		}
	}

	return prs, nil
}

func (r *PRRepository) IsReviewerAssigned(ctx context.Context, prId, userId string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists,
		`select exists(select 1 from pr_reviewers where pull_request_id = $1 and user_id = $2)`,
		prId, userId)
	return exists, err
}

func (r *PRRepository) IsMerged(ctx context.Context, id string) (bool, error) {
	var status string
	err := r.db.GetContext(ctx, &status,
		`select status from pull_requests where pull_request_id = $1`, id)
	if err != nil {
		return false, err
	}
	return status == "MERGED", nil
}

func (r *PRRepository) PRExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists,
		`select exists(select 1 from pull_requests where pull_request_id = $1)`, id)
	return exists, err
}

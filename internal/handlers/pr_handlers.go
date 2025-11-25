package handlers

import (
	"avito-pr-reviews/internal/api"
	"context"
	"database/sql"
	"errors"
)

type PRHandlers struct {
	service PRService
}

func NewPRHandlers(service PRService) *PRHandlers {
	return &PRHandlers{service: service}
}

func (h *PRHandlers) PostPullRequestCreate(ctx context.Context, request api.PostPullRequestCreateRequestObject) (api.PostPullRequestCreateResponseObject, error) {
	pr, err := h.service.CreatePR(ctx, *request.Body)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			return api.PostPullRequestCreate404JSONResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.NOTFOUND,
					Message: "Author not found",
				},
			}, nil
		}

		if err.Error() == "PR_EXISTS" {
			return api.PostPullRequestCreate409JSONResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.PREXISTS,
					Message: "PR id already exists",
				},
			}, nil
		}

		return nil, err
	}

	return api.PostPullRequestCreate201JSONResponse{
		Pr: pr,
	}, nil
}

func (h *PRHandlers) PostPullRequestMerge(ctx context.Context, request api.PostPullRequestMergeRequestObject) (api.PostPullRequestMergeResponseObject, error) {
	pr, err := h.service.MergePR(ctx, request.Body.PullRequestId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return api.PostPullRequestMerge404JSONResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.NOTFOUND,
					Message: "PR not found",
				},
			}, nil
		}

		return nil, err
	}

	return api.PostPullRequestMerge200JSONResponse{
		Pr: pr,
	}, nil
}

func (h *PRHandlers) PostPullRequestReassign(ctx context.Context, request api.PostPullRequestReassignRequestObject) (api.PostPullRequestReassignResponseObject, error) {
	pr, newReviewerId, err := h.service.ReassignReviewer(ctx, request.Body.PullRequestId, request.Body.OldUserId)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			return api.PostPullRequestReassign404JSONResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.NOTFOUND,
					Message: "PR or user not found",
				},
			}, nil
		}

		if err.Error() == "PR_MERGED" {
			return api.PostPullRequestReassign409JSONResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.PRMERGED,
					Message: "cannot reassign on merged PR",
				},
			}, nil
		}

		if err.Error() == "NOT_ASSIGNED" {
			return api.PostPullRequestReassign409JSONResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.NOTASSIGNED,
					Message: "reviewer is not assigned to this PR",
				},
			}, nil
		}

		if err.Error() == "NO_CANDIDATE" {
			return api.PostPullRequestReassign409JSONResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.NOCANDIDATE,
					Message: "no active replacement candidate in team",
				},
			}, nil
		}

		return nil, err
	}

	return api.PostPullRequestReassign200JSONResponse{
		Pr:         *pr,
		ReplacedBy: newReviewerId,
	}, nil
}

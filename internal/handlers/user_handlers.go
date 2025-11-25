package handlers

import (
	"avito-pr-reviews/internal/api"
	"context"
)

type UserHandlers struct {
	service UserService
}

func NewUserHandlers(service UserService) *UserHandlers {
	return &UserHandlers{service: service}
}

func (h *UserHandlers) PostUsersSetIsActive(ctx context.Context, request api.PostUsersSetIsActiveRequestObject) (api.PostUsersSetIsActiveResponseObject, error) {
	user, err := h.service.SetIsActive(ctx, request.Body.UserId, request.Body.IsActive)
	if err != nil {
		return api.PostUsersSetIsActive404JSONResponse{
			Error: struct {
				Code    api.ErrorResponseErrorCode `json:"code"`
				Message string                     `json:"message"`
			}{
				Code:    api.NOTFOUND,
				Message: "User not found",
			},
		}, nil
	}

	return api.PostUsersSetIsActive200JSONResponse{
		User: user,
	}, nil
}

func (h *UserHandlers) GetUsersGetReview(ctx context.Context, request api.GetUsersGetReviewRequestObject) (api.GetUsersGetReviewResponseObject, error) {
	prs, err := h.service.GetReview(ctx, request.Params.UserId)
	if err != nil {
		return api.GetUsersGetReview200JSONResponse{
			UserId:       request.Params.UserId,
			PullRequests: []api.PullRequestShort{},
		}, nil
	}

	return api.GetUsersGetReview200JSONResponse{
		UserId:       request.Params.UserId,
		PullRequests: prs,
	}, nil
}

func (h *UserHandlers) GetUsersStatistics(ctx context.Context, request api.GetUsersStatisticsRequestObject) (api.GetUsersStatisticsResponseObject, error) {
	count, err := h.service.GetStatistics(ctx, request.Params.UserId)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			return api.GetUsersStatistics404JSONResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.NOTFOUND,
					Message: "User not found",
				},
			}, nil
		}
		return nil, err
	}

	return api.GetUsersStatistics200JSONResponse{
		UserId:           request.Params.UserId,
		TotalAssignments: count,
	}, nil
}

package handlers

import (
	"avito-pr-reviews/internal/api"
	"context"
)

type Router struct {
	teamHandlers *TeamHandlers
	userHandlers *UserHandlers
	prHandlers   *PRHandlers
}

func NewRouter(teamHandlers *TeamHandlers, userHandlers *UserHandlers, prHandlers *PRHandlers) *Router {
	return &Router{
		teamHandlers: teamHandlers,
		userHandlers: userHandlers,
		prHandlers:   prHandlers,
	}
}

func (r *Router) PostTeamAdd(ctx context.Context, request api.PostTeamAddRequestObject) (api.PostTeamAddResponseObject, error) {
	return r.teamHandlers.PostTeamAdd(ctx, request)
}

func (r *Router) GetTeamGet(ctx context.Context, request api.GetTeamGetRequestObject) (api.GetTeamGetResponseObject, error) {
	return r.teamHandlers.GetTeamGet(ctx, request)
}

func (r *Router) PostUsersSetIsActive(ctx context.Context, request api.PostUsersSetIsActiveRequestObject) (api.PostUsersSetIsActiveResponseObject, error) {
	return r.userHandlers.PostUsersSetIsActive(ctx, request)
}

func (r *Router) GetUsersGetReview(ctx context.Context, request api.GetUsersGetReviewRequestObject) (api.GetUsersGetReviewResponseObject, error) {
	return r.userHandlers.GetUsersGetReview(ctx, request)
}

func (r *Router) PostPullRequestCreate(ctx context.Context, request api.PostPullRequestCreateRequestObject) (api.PostPullRequestCreateResponseObject, error) {
	return r.prHandlers.PostPullRequestCreate(ctx, request)
}

func (r *Router) PostPullRequestMerge(ctx context.Context, request api.PostPullRequestMergeRequestObject) (api.PostPullRequestMergeResponseObject, error) {
	return r.prHandlers.PostPullRequestMerge(ctx, request)
}

func (r *Router) PostPullRequestReassign(ctx context.Context, request api.PostPullRequestReassignRequestObject) (api.PostPullRequestReassignResponseObject, error) {
	return r.prHandlers.PostPullRequestReassign(ctx, request)
}

func (r *Router) GetUsersStatistics(ctx context.Context, request api.GetUsersStatisticsRequestObject) (api.GetUsersStatisticsResponseObject, error) {
	return r.userHandlers.GetUsersStatistics(ctx, request)
}

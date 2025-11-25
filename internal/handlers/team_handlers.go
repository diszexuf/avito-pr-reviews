package handlers

import (
	"avito-pr-reviews/internal/api"
	"context"
)

type TeamHandlers struct {
	service TeamService
}

func NewTeamHandlers(service TeamService) *TeamHandlers {
	return &TeamHandlers{service: service}
}

func (h *TeamHandlers) PostTeamAdd(ctx context.Context, request api.PostTeamAddRequestObject) (api.PostTeamAddResponseObject, error) {
	team, err := h.service.CreateTeam(ctx, *request.Body)
	if err != nil {
		if err.Error() == "TEAM_EXISTS" {
			return api.PostTeamAdd400JSONResponse{
				Error: struct {
					Code    api.ErrorResponseErrorCode `json:"code"`
					Message string                     `json:"message"`
				}{
					Code:    api.TEAMEXISTS,
					Message: "team_name already exists",
				},
			}, nil
		}
		return nil, err
	}

	return api.PostTeamAdd201JSONResponse{
		Team: team,
	}, nil
}

func (h *TeamHandlers) GetTeamGet(ctx context.Context, request api.GetTeamGetRequestObject) (api.GetTeamGetResponseObject, error) {
	team, err := h.service.GetTeam(ctx, request.Params.TeamName)
	if err != nil {
		return api.GetTeamGet404JSONResponse{
			Error: struct {
				Code    api.ErrorResponseErrorCode `json:"code"`
				Message string                     `json:"message"`
			}{
				Code:    api.NOTFOUND,
				Message: "Team not found",
			},
		}, nil
	}

	return api.GetTeamGet200JSONResponse(*team), nil
}

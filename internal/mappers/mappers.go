package mappers

import (
	"avito-pr-reviews/internal/api"
	"avito-pr-reviews/internal/models"
)

func ToApiUser(user models.User) *api.User {
	return &api.User{
		IsActive: user.IsActive,
		TeamName: user.TeamName,
		UserId:   user.UserId,
		Username: user.Username,
	}
}

func ToApiPRShort(pr models.PullRequestShort) *api.PullRequestShort {
	return &api.PullRequestShort{
		AuthorId:        pr.AuthorId,
		PullRequestId:   pr.PullRequestId,
		PullRequestName: pr.PullRequestName,
		Status:          api.PullRequestShortStatus(pr.Status),
	}
}

func ToApiPRShorts(prs []models.PullRequestShort) []api.PullRequestShort {
	result := make([]api.PullRequestShort, len(prs))
	for i, pr := range prs {
		result[i] = *ToApiPRShort(pr)
	}
	return result
}

func ToApiTeamMember(member models.TeamMember) *api.TeamMember {
	return &api.TeamMember{
		IsActive: member.IsActive,
		UserId:   member.UserId,
		Username: member.Username,
	}
}

func ToApiTeamMembers(members []models.TeamMember) []api.TeamMember {
	result := make([]api.TeamMember, len(members))
	for i, member := range members {
		result[i] = *ToApiTeamMember(member)
	}
	return result
}

func ToApiTeam(team models.Team) *api.Team {
	return &api.Team{
		Members:  ToApiTeamMembers(team.Members),
		TeamName: team.TeamName,
	}
}

func ToApiPR(pr models.PullRequest) *api.PullRequest {
	return &api.PullRequest{
		PullRequestId:     pr.PullRequestId,
		PullRequestName:   pr.PullRequestName,
		AuthorId:          pr.AuthorId,
		Status:            api.PullRequestStatus(pr.Status),
		AssignedReviewers: pr.AssignedReviewers,
		CreatedAt:         pr.CreatedAt,
	}
}

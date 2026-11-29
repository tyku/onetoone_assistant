package domain

import "context"

// LocalOwnerID identifies the owner of the offline workspace in team_members.
const LocalOwnerID = "local-owner"

type Team struct {
	ID   string
	Name string
}

type TeamMember struct {
	ID       string
	Name     string
	Position string
	TeamID   string
}

type Repository interface {
	List(context.Context) ([]Team, []TeamMember, error)
	AddTeam(context.Context, Team) error
	AddMember(context.Context, TeamMember) error
}

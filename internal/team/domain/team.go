package domain

import "context"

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

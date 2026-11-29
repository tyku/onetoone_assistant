package wails

import (
	"context"

	"oneonone/internal/team/application"
	"oneonone/internal/team/domain"
)

type Service struct {
	directory *application.Directory
}

func NewService(directory *application.Directory) *Service {
	return &Service{directory: directory}
}

type Team struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Member struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Position string `json:"position"`
	TeamID   string `json:"teamId"`
}

type Directory struct {
	Teams   []Team   `json:"teams"`
	Members []Member `json:"members"`
}

func (s *Service) List(ctx context.Context) (Directory, error) {
	teams, members, err := s.directory.List(ctx)
	if err != nil {
		return Directory{}, err
	}
	out := Directory{Teams: make([]Team, 0, len(teams)), Members: make([]Member, 0, len(members))}
	for _, team := range teams {
		out.Teams = append(out.Teams, Team(team))
	}
	for _, member := range members {
		out.Members = append(out.Members, asMember(member))
	}
	return out, nil
}

func (s *Service) AddTeam(ctx context.Context, name string) (Team, error) {
	team, err := s.directory.AddTeam(ctx, name)
	return Team(team), err
}

func (s *Service) AddMember(ctx context.Context, name, position, teamID string) (Member, error) {
	member, err := s.directory.AddMember(ctx, name, position, teamID)
	return asMember(member), err
}

func asMember(member domain.TeamMember) Member {
	return Member(member)
}

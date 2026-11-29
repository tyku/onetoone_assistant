package application

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"oneonone/internal/team/domain"
)

type Directory struct {
	repository domain.Repository
}

func NewDirectory(repository domain.Repository) *Directory {
	return &Directory{repository: repository}
}

func (d *Directory) List(ctx context.Context) ([]domain.Team, []domain.TeamMember, error) {
	return d.repository.List(ctx)
}

func (d *Directory) AddTeam(ctx context.Context, name string) (domain.Team, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Team{}, errors.New("укажите название команды")
	}
	team := domain.Team{ID: rand.Text(), Name: name}
	return team, d.repository.AddTeam(ctx, team)
}

func (d *Directory) AddMember(ctx context.Context, name, position, teamID string) (domain.TeamMember, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.TeamMember{}, errors.New("укажите имя сотрудника")
	}
	member := domain.TeamMember{ID: rand.Text(), Name: name, Position: strings.TrimSpace(position), TeamID: teamID}
	return member, d.repository.AddMember(ctx, member)
}

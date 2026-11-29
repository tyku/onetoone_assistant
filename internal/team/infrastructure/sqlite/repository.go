package sqlite

import (
	"context"
	"database/sql"

	"oneonone/internal/team/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context) ([]domain.Team, []domain.TeamMember, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	teams, err := listTeams(ctx, tx)
	if err != nil {
		return nil, nil, err
	}
	members, err := listMembers(ctx, tx)
	if err != nil {
		return nil, nil, err
	}
	return teams, members, tx.Commit()
}

func listTeams(ctx context.Context, tx *sql.Tx) ([]domain.Team, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id, name FROM teams ORDER BY name, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	teams := []domain.Team{}
	for rows.Next() {
		var team domain.Team
		if err := rows.Scan(&team.ID, &team.Name); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}
	return teams, rows.Err()
}

func listMembers(ctx context.Context, tx *sql.Tx) ([]domain.TeamMember, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id, name, COALESCE(position, ''), COALESCE(team_id, '') FROM team_members WHERE id <> ? ORDER BY name, id", domain.LocalOwnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := []domain.TeamMember{}
	for rows.Next() {
		var member domain.TeamMember
		if err := rows.Scan(&member.ID, &member.Name, &member.Position, &member.TeamID); err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	return members, rows.Err()
}

func (r *Repository) AddTeam(ctx context.Context, team domain.Team) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO teams (id, name) VALUES (?, ?)", team.ID, team.Name)
	return err
}

func (r *Repository) AddMember(ctx context.Context, member domain.TeamMember) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO team_members (id, name, position, team_id) VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''))", member.ID, member.Name, member.Position, member.TeamID)
	return err
}

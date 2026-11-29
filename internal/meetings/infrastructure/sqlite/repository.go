package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"oneonone/internal/meetings/domain"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Add(ctx context.Context, meeting domain.Meeting) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO meetings (id, lead_id, employee_id, meeting_date, template_key, template_version, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		meeting.ID, meeting.LeadID, meeting.EmployeeID, meeting.Date.Format(time.DateOnly),
		meeting.Template.Key, meeting.Template.Version, meeting.Status)
	return err
}

func (r *Repository) Get(ctx context.Context, id string) (domain.Meeting, error) {
	var meeting domain.Meeting
	var date string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, lead_id, employee_id, meeting_date, template_key, template_version, status
		FROM meetings WHERE id = ?`, id).Scan(
		&meeting.ID, &meeting.LeadID, &meeting.EmployeeID, &date,
		&meeting.Template.Key, &meeting.Template.Version, &meeting.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Meeting{}, errors.New("встреча не найдена")
	}
	if err != nil {
		return domain.Meeting{}, err
	}
	meeting.Date, err = time.Parse(time.DateOnly, date)
	return meeting, err
}

func (r *Repository) FindRating(ctx context.Context, meetingID, metricKey string) (*domain.MetricRating, error) {
	rating := domain.MetricRating{MetricKey: metricKey}
	err := r.db.QueryRowContext(ctx, `
		SELECT score FROM metric_ratings WHERE meeting_id = ? AND metric_key = ?`,
		meetingID, metricKey).Scan(&rating.Score)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rating, nil
}

func (r *Repository) SaveRating(ctx context.Context, meetingID string, rating domain.MetricRating) error {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO metric_ratings (meeting_id, metric_key, score)
		SELECT id, ?, ? FROM meetings WHERE id = ? AND status = ?
		ON CONFLICT (meeting_id, metric_key) DO UPDATE SET score = excluded.score`,
		rating.MetricKey, rating.Score, meetingID, domain.Draft)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return errors.New("черновик встречи недоступен")
	}
	return err
}

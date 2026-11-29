package application

import (
	"context"
	"crypto/rand"
	"time"

	"oneonone/internal/meetings/domain"
)

type Meetings struct {
	repository domain.MeetingRepository
	template   domain.MeetingTemplate
	leadID     string
}

func NewMeetings(repository domain.MeetingRepository, template domain.MeetingTemplate, leadID string) *Meetings {
	return &Meetings{repository: repository, template: template, leadID: leadID}
}

func (m *Meetings) StartMeeting(ctx context.Context, employeeID string) (domain.Meeting, error) {
	now := time.Now()
	date := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	meeting, err := domain.NewMeeting(rand.Text(), m.leadID, employeeID, date, m.template.Ref)
	if err != nil {
		return domain.Meeting{}, err
	}
	if err := m.repository.Add(ctx, meeting); err != nil {
		return domain.Meeting{}, err
	}
	return meeting, nil
}

func (m *Meetings) GetMeeting(ctx context.Context, id string) (domain.Meeting, error) {
	return m.repository.Get(ctx, id)
}

func (m *Meetings) FindRating(ctx context.Context, meetingID, metricKey string) (*domain.MetricRating, error) {
	return m.repository.FindRating(ctx, meetingID, metricKey)
}

func (m *Meetings) RateMetric(ctx context.Context, meetingID, metricKey string, score int) error {
	meeting, err := m.repository.Get(ctx, meetingID)
	if err != nil {
		return err
	}
	rating, err := meeting.RateMetric(m.template, metricKey, score)
	if err != nil {
		return err
	}
	return m.repository.SaveRating(ctx, meeting.ID, rating)
}

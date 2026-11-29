package wails

import (
	"context"
	"errors"
	"time"

	"oneonone/internal/meetings/application"
	"oneonone/internal/meetings/domain"
)

type MeetingService struct {
	meetings *application.Meetings
	template domain.TemplateRef
	process  ProcessRating
}

type Meeting struct {
	ID   string `json:"id"`
	Date string `json:"date"`
}

type ProcessRating struct {
	Title     string `json:"title"`
	MetricKey string `json:"metricKey"`
	Question  string `json:"question"`
	Min       int    `json:"min"`
	Max       int    `json:"max"`
	Score     *int   `json:"score"`
}

func NewMeetingService(meetings *application.Meetings, template domain.MeetingTemplate) (*MeetingService, error) {
	for _, block := range template.Interview {
		if block.Key == "work_process" && len(block.Metrics) == 1 {
			metric := block.Metrics[0]
			return &MeetingService{
				meetings: meetings,
				template: template.Ref,
				process: ProcessRating{
					Title: block.Title, MetricKey: metric.Key, Question: metric.Question,
					Min: domain.MinRating, Max: domain.MaxRating,
				},
			}, nil
		}
	}
	return nil, errors.New("в шаблоне отсутствует показатель организации работы")
}

func (s *MeetingService) StartMeeting(ctx context.Context, employeeID string) (Meeting, error) {
	meeting, err := s.meetings.StartMeeting(ctx, employeeID)
	if err != nil {
		return Meeting{}, err
	}
	return Meeting{ID: meeting.ID, Date: meeting.Date.Format(time.DateOnly)}, nil
}

func (s *MeetingService) GetProcessRating(ctx context.Context, meetingID string) (ProcessRating, error) {
	meeting, err := s.meetings.GetMeeting(ctx, meetingID)
	if err != nil {
		return ProcessRating{}, err
	}
	if meeting.Template != s.template {
		return ProcessRating{}, errors.New("версия шаблона встречи недоступна")
	}
	process := s.process
	rating, err := s.meetings.FindRating(ctx, meetingID, process.MetricKey)
	if rating != nil {
		process.Score = &rating.Score
	}
	return process, err
}

func (s *MeetingService) RateMetric(ctx context.Context, meetingID, metricKey string, score int) error {
	return s.meetings.RateMetric(ctx, meetingID, metricKey, score)
}

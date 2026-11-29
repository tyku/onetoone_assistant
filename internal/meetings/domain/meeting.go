package domain

import (
	"errors"
	"time"
)

type MeetingStatus string

const Draft MeetingStatus = "draft"

type Meeting struct {
	ID         string
	LeadID     string
	EmployeeID string
	Date       time.Time
	Template   TemplateRef
	Status     MeetingStatus
}

type MetricRating struct {
	MetricKey string
	Score     int
}

func NewMeeting(id, leadID, employeeID string, date time.Time, template TemplateRef) (Meeting, error) {
	if leadID == "" || employeeID == "" || leadID == employeeID {
		return Meeting{}, errors.New("укажите двух разных участников встречи")
	}
	return Meeting{
		ID: id, LeadID: leadID, EmployeeID: employeeID, Date: date,
		Template: template, Status: Draft,
	}, nil
}

func (m Meeting) RateMetric(template MeetingTemplate, metricKey string, score int) (MetricRating, error) {
	if m.Status != Draft {
		return MetricRating{}, errors.New("изменить оценку можно только в черновике")
	}
	if m.Template != template.Ref {
		return MetricRating{}, errors.New("версия шаблона встречи недоступна")
	}
	if score < MinRating || score > MaxRating {
		return MetricRating{}, errors.New("оценка должна быть от 1 до 5")
	}
	for _, blocks := range [][]BlockDefinition{template.Preparation, template.Interview} {
		for _, block := range blocks {
			for _, metric := range block.Metrics {
				if metric.Key == metricKey {
					return MetricRating{MetricKey: metricKey, Score: score}, nil
				}
			}
		}
	}
	return MetricRating{}, errors.New("показатель отсутствует в шаблоне встречи")
}

package domain

import "context"

type MeetingRepository interface {
	Add(context.Context, Meeting) error
	Get(context.Context, string) (Meeting, error)
	FindRating(ctx context.Context, meetingID, metricKey string) (*MetricRating, error)
	SaveRating(ctx context.Context, meetingID string, rating MetricRating) error
}

package domain

const (
	MinRating = 1
	MaxRating = 5
)

// TemplateRef identifies the definition used by a meeting.
type TemplateRef struct {
	Key     string
	Version int
}

type MeetingTemplate struct {
	Ref         TemplateRef
	Preparation []BlockDefinition
	Interview   []BlockDefinition
}

type BlockDefinition struct {
	Key       string
	Title     string
	Prompt    string
	FollowUps []string
	Metrics   []MetricDefinition
	Questions []QuestionDefinition
	Labels    []LabelDefinition
}

type RatingSource string

const (
	RatingSourceLead     RatingSource = "lead"
	RatingSourceEmployee RatingSource = "employee"
)

type MetricDefinition struct {
	Key       string
	Title     string
	Source    RatingSource
	Question  string
	FollowUps []string

	// ScoreDescriptions lists optional anchors in ascending score order, starting at MinRating.
	ScoreDescriptions []string
}

type QuestionDefinition struct {
	Text      string
	MetricKey string // Empty when the question applies to the whole block.
}

type LabelDefinition struct {
	Key   string
	Title string
}

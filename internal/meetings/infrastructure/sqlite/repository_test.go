package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	bridge "oneonone/internal/meetings/adapters/wails"
	"oneonone/internal/meetings/application"
	"oneonone/internal/meetings/domain"
	"oneonone/internal/meetings/infrastructure/sqlite"
	"oneonone/internal/meetings/infrastructure/templates"
	platform "oneonone/internal/platform/sqlite"
	teamapp "oneonone/internal/team/application"
	teamdomain "oneonone/internal/team/domain"
	teamstore "oneonone/internal/team/infrastructure/sqlite"
)

func TestDraftAndFirstRating(t *testing.T) {
	ctx := context.Background()
	db, err := platform.Open(filepath.Join(t.TempDir(), "oneonone.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	directory := teamapp.NewDirectory(teamstore.NewRepository(db))
	anna, err := directory.AddMember(ctx, "Анна", "backend-разработчик", "")
	if err != nil {
		t.Fatal(err)
	}
	_, members, err := directory.List(ctx)
	if err != nil || len(members) != 1 || members[0].ID != anna.ID {
		t.Fatalf("directory members = %v, err = %v", members, err)
	}

	template := templates.V1()
	repository := sqlite.NewRepository(db)
	meetings := application.NewMeetings(repository, template, teamdomain.LocalOwnerID)
	service, err := bridge.NewMeetingService(meetings, template)
	if err != nil {
		t.Fatal(err)
	}
	today := time.Now().Format(time.DateOnly)
	draft, err := service.StartMeeting(ctx, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	meeting, err := repository.Get(ctx, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if meeting.Status != domain.Draft || meeting.Template != template.Ref ||
		meeting.LeadID != teamdomain.LocalOwnerID || meeting.EmployeeID != anna.ID ||
		(meeting.Date.Format(time.DateOnly) != today && meeting.Date.Format(time.DateOnly) != time.Now().Format(time.DateOnly)) {
		t.Fatalf("unexpected draft: %+v", meeting)
	}
	process, err := service.GetProcessRating(ctx, draft.ID)
	if err != nil || process.Score != nil || process.MetricKey != "process_convenience" {
		t.Fatalf("initial process rating = %+v, err = %v", process, err)
	}

	for _, score := range []int{3, 4} {
		if err := service.RateMetric(ctx, draft.ID, process.MetricKey, score); err != nil {
			t.Fatal(err)
		}
		saved, err := service.GetProcessRating(ctx, draft.ID)
		if err != nil || saved.Score == nil || *saved.Score != score {
			t.Fatalf("saved score = %+v, want %d, err = %v", saved, score, err)
		}
	}

	for _, invalid := range []struct {
		key   string
		score int
	}{{process.MetricKey, 0}, {process.MetricKey, 6}, {"unknown_metric", 4}} {
		if err := meetings.RateMetric(ctx, draft.ID, invalid.key, invalid.score); err == nil {
			t.Fatalf("accepted %q with score %d", invalid.key, invalid.score)
		}
	}
	var count, score int
	err = db.QueryRow("SELECT count(*), coalesce(max(score), 0) FROM metric_ratings WHERE meeting_id = ?", draft.ID).Scan(&count, &score)
	if err != nil || count != 1 || score != 4 {
		t.Fatalf("rating count = %d, score = %d, err = %v", count, score, err)
	}
}

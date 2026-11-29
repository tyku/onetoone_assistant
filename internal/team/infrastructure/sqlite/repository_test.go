package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"

	platform "oneonone/internal/platform/sqlite"
	"oneonone/internal/team/adapters/wails"
	"oneonone/internal/team/application"
	"oneonone/internal/team/infrastructure/sqlite"
)

func TestDirectorySurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "oneonone.sqlite")

	open := func() (*wails.Service, func()) {
		t.Helper()
		db, err := platform.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		service := wails.NewService(application.NewDirectory(sqlite.NewRepository(db)))
		return service, func() {
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}

	service, closeDB := open()
	defer closeDB()
	team, err := service.AddTeam(ctx, " Core ")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddTeam(ctx, "Growth"); err != nil {
		t.Fatal(err)
	}
	anna, err := service.AddMember(ctx, "Анна", "Backend-разработчик", team.ID)
	if err != nil {
		t.Fatal(err)
	}
	other, err := service.AddMember(ctx, "Борис", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddMember(ctx, "Вера", "", "missing"); err == nil {
		t.Fatal("expected unknown team to be rejected")
	}
	closeDB()

	service, closeReopened := open()
	defer closeReopened()
	directory, err := service.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(directory.Teams) != 2 || directory.Teams[0] != team || team.Name != "Core" {
		t.Fatalf("unexpected teams: %+v", directory.Teams)
	}
	if len(directory.Members) != 2 || directory.Members[0] != anna || directory.Members[1] != other {
		t.Fatalf("unexpected members: %+v", directory.Members)
	}
}

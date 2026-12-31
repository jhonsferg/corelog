package app

import (
	"io"
	"log/slog"
	"testing"

	"github.com/jhonsferg/corelog/platform/jobs"
)

func TestRegisterKanbanJobs(t *testing.T) {
	scheduler := jobs.NewScheduler(nil, nil)
	registerKanbanJobs(scheduler, jobDeps{Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	for _, job := range scheduler.Jobs() {
		if job.Name == "kanban-due-reminders" {
			if job.Schedule != "every 5m" {
				t.Fatalf("schedule = %q, want every 5m", job.Schedule)
			}
			return
		}
	}
	t.Fatal("kanban-due-reminders is not registered")
}

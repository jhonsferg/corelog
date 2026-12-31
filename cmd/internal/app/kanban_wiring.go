package app

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/jhonsferg/corelog/modules/kanban/application/usecase"
	"github.com/jhonsferg/corelog/platform/jobs"
)

// currentKanban is the Kanban service of the process; buildApp sets it. The due date reminder job reads it.
var currentKanban atomic.Pointer[usecase.Service]

func init() { registerJobs(registerKanbanJobs) }

// registerKanbanJobs adds the due date reminders of the Kanban cards. The scheduler runs it on one API instance
// at a time, and the reminders are claimed in the database, so a second instance never sends the same one.
func registerKanbanJobs(s *jobs.Scheduler, d jobDeps) {
	mustRegister(s, d.Log, "kanban-due-reminders", "every 5m", func(ctx context.Context) error {
		svc := currentKanban.Load()
		if svc == nil {
			return nil
		}
		return svc.SendDueReminders(ctx, time.Now().UTC())
	})
}

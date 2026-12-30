package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/internal/dashboard/application/port"
)

type DashboardService struct {
	reader port.Reader
	now    func() time.Time
}

func NewDashboardService(reader port.Reader) *DashboardService {
	return &DashboardService{reader: reader, now: func() time.Time { return time.Now().UTC() }}
}

var _ port.Service = (*DashboardService)(nil)

// Me returns the personal summary with the current time, which decides which issues are overdue.
func (s *DashboardService) Me(ctx context.Context, userID uuid.UUID) (port.Summary, error) {
	return s.reader.Summary(ctx, userID, s.now())
}

package domain

import (
	"testing"
	"time"
)

func TestIncidentIsOverdueAtDeadline(t *testing.T) {
	base := time.Date(2026, 8, 16, 8, 0, 0, 0, time.UTC)
	incident := &Incident{Type: IncidentTypeFire, Status: IncidentStatusReported}
	incident.SetDeadline(base, 5*time.Minute, 4*time.Hour)
	if incident.IsOverdue(base.Add(5*time.Minute - time.Nanosecond)) {
		t.Fatal("incident should not be overdue before its deadline")
	}
	if !incident.IsOverdue(base.Add(5 * time.Minute)) {
		t.Fatal("unacknowledged incident should be overdue when its SLA deadline is reached")
	}
}

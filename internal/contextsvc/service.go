package contextsvc

import (
	"context"
	"time"

	"github.com/aegisops/aegis/internal/incident"
)

type Builder interface {
	Build(context.Context, incident.Incident) (incident.Context, error)
}

type StaticBuilder struct{}

func NewStaticBuilder() *StaticBuilder {
	return &StaticBuilder{}
}

func (b *StaticBuilder) Build(_ context.Context, in incident.Incident) (incident.Context, error) {
	return incident.Context{
		ServiceProfile: incident.ServiceProfile{
			Owner:     "platform@example.com",
			Repo:      "github.com/example/" + in.Service,
			Namespace: in.Environment,
		},
		RecentChanges: []incident.Change{
			{
				Revision:  "HEAD~1",
				Author:    "system",
				Timestamp: time.Now().Add(-20 * time.Minute),
				Summary:   "placeholder recent change",
			},
		},
		Telemetry: incident.TelemetrySummary{
			ErrorRate:        "2.1%",
			LatencyP95:       "1.4s",
			TopErrors:        []string{"timeout while calling dependency"},
			DominantTraceOps: []string{"POST /checkout", "db.query.orders"},
		},
		RunbookRefs:     []string{"runbooks/" + in.Service + ".md"},
		CandidateFiles:  []string{"services/" + in.Service + "/handler.go"},
		KnownSignatures: []string{},
	}, nil
}

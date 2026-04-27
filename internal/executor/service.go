package executor

import (
	"context"

	"github.com/aegisops/aegis/internal/incident"
)

type Service interface {
	Execute(context.Context, incident.Incident, incident.ActionProposal) (incident.ExecutionResult, error)
}

type NoopService struct{}

func NewNoopService() *NoopService {
	return &NoopService{}
}

func (s *NoopService) Execute(_ context.Context, _ incident.Incident, proposal incident.ActionProposal) (incident.ExecutionResult, error) {
	return incident.ExecutionResult{
		ActionType: proposal.Type,
		Status:     "dry-run",
		Details:    "executor not wired yet",
	}, nil
}

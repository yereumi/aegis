package workflow

import (
	"context"

	"github.com/aegisops/aegis/internal/audit"
	"github.com/aegisops/aegis/internal/contextsvc"
	"github.com/aegisops/aegis/internal/executor"
	"github.com/aegisops/aegis/internal/incident"
	"github.com/aegisops/aegis/internal/policy"
)

type Orchestrator struct {
	audit   audit.Store
	context contextsvc.Builder
	policy  policy.Engine
	exec    executor.Service
}

type AlertResult struct {
	Incident  incident.Incident         `json:"incident"`
	Context   incident.Context          `json:"context"`
	Proposal  incident.ActionProposal   `json:"proposal"`
	Decision  incident.Decision         `json:"decision"`
	Execution *incident.ExecutionResult `json:"execution,omitempty"`
}

func NewOrchestrator(auditStore audit.Store, builder contextsvc.Builder, policyEngine policy.Engine, executorSvc executor.Service) *Orchestrator {
	return &Orchestrator{
		audit:   auditStore,
		context: builder,
		policy:  policyEngine,
		exec:    executorSvc,
	}
}

func (o *Orchestrator) HandleAlert(ctx context.Context, in incident.Incident) (AlertResult, error) {
	contextData, err := o.context.Build(ctx, in)
	if err != nil {
		return AlertResult{}, err
	}

	// Placeholder proposal until the reasoning service is wired.
	proposal := incident.ActionProposal{
		Type:        "restart_workload",
		Description: "Restart the affected workload to recover from a transient failure",
		Risk:        "low",
	}

	decision := o.policy.Decide(in, contextData, proposal)
	o.audit.Append(audit.RecordFromDecision(in, decision))

	result := AlertResult{
		Incident: in,
		Context:  contextData,
		Proposal: proposal,
		Decision: decision,
	}

	if decision.ShouldExecute {
		execution, err := o.exec.Execute(ctx, in, proposal)
		if err != nil {
			return AlertResult{}, err
		}
		result.Execution = &execution
	}

	return result, nil
}

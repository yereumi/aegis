package policy

import "github.com/aegisops/aegis/internal/incident"

type Engine interface {
	Decide(incident.Incident, incident.Context, incident.ActionProposal) incident.Decision
}

type DefaultEngine struct{}

func NewDefaultEngine() *DefaultEngine {
	return &DefaultEngine{}
}

func (e *DefaultEngine) Decide(in incident.Incident, _ incident.Context, proposal incident.ActionProposal) incident.Decision {
	if proposal.Risk != "low" {
		return incident.Decision{
			ShouldExecute:   false,
			RequiresApproval: true,
			Reason:          "medium-risk and high-risk actions require developer approval",
		}
	}

	if !isAutoRecoverable(proposal.Type) {
		return incident.Decision{
			ShouldExecute:   false,
			RequiresApproval: true,
			Reason:          "action is low-risk but not in the auto-recovery allowlist",
		}
	}

	return incident.Decision{
		ShouldExecute:   true,
		RequiresApproval: false,
		Reason:          "default policy allows this low-risk auto-recovery action",
	}
}

func isAutoRecoverable(actionType string) bool {
	switch actionType {
	case "restart_workload", "disable_feature_flag", "pause_canary":
		return true
	default:
		return false
	}
}

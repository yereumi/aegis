package incident

import "time"

type Incident struct {
	ID          string
	Service     string
	Environment string
	Severity    string
	Summary     string
	Source      string
	Labels      map[string]string
	StartedAt   time.Time
}

type Context struct {
	ServiceProfile  ServiceProfile
	RecentChanges   []Change
	Telemetry       TelemetrySummary
	RunbookRefs     []string
	CandidateFiles  []string
	KnownSignatures []string
}

type ServiceProfile struct {
	Owner     string
	Repo      string
	Namespace string
}

type Change struct {
	Revision  string
	Author    string
	Timestamp time.Time
	Summary   string
}

type TelemetrySummary struct {
	ErrorRate        string
	LatencyP95       string
	TopErrors        []string
	DominantTraceOps []string
}

type ActionProposal struct {
	Type        string
	Description string
	Risk        string
}

type Decision struct {
	ShouldExecute   bool
	RequiresApproval bool
	Reason          string
}

type ExecutionResult struct {
	ActionType string
	Status     string
	Details    string
}

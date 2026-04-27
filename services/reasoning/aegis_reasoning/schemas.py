from dataclasses import dataclass, field


@dataclass
class CauseHypothesis:
    title: str
    confidence: float
    evidence: list[str] = field(default_factory=list)


@dataclass
class ActionProposal:
    action_type: str
    description: str
    risk: str


@dataclass
class IncidentAnalysis:
    summary: str
    hypotheses: list[CauseHypothesis] = field(default_factory=list)
    recommended_actions: list[ActionProposal] = field(default_factory=list)
    unknowns: list[str] = field(default_factory=list)

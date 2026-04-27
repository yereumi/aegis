package audit

import (
	"sync"

	"github.com/aegisops/aegis/internal/incident"
)

type Record struct {
	IncidentID string `json:"incident_id"`
	Message    string `json:"message"`
}

type Store interface {
	Append(Record)
	List() []Record
}

type InMemoryStore struct {
	mu      sync.Mutex
	records []Record
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{}
}

func (s *InMemoryStore) Append(record Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, record)
}

func (s *InMemoryStore) List() []Record {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]Record, len(s.records))
	copy(out, s.records)
	return out
}

func RecordFromDecision(in incident.Incident, decision incident.Decision) Record {
	return Record{
		IncidentID: in.ID,
		Message:    decision.Reason,
	}
}

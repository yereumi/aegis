package alertmanager

import (
	"time"

	"github.com/aegisops/aegis/internal/incident"
)

type Webhook struct {
	Status       string  `json:"status"`
	GroupKey     string  `json:"groupKey"`
	Receiver     string  `json:"receiver"`
	GroupLabels  Labels  `json:"groupLabels"`
	CommonLabels Labels  `json:"commonLabels"`
	Alerts       []Alert `json:"alerts"`
}

type Alert struct {
	Status       string    `json:"status"`
	StartsAt     time.Time `json:"startsAt"`
	Labels       Labels    `json:"labels"`
	Annotations  Labels    `json:"annotations"`
	GeneratorURL string    `json:"generatorURL"`
}

type Labels map[string]string

func (w Webhook) ToIncident() incident.Incident {
	first := Alert{}
	if len(w.Alerts) > 0 {
		first = w.Alerts[0]
	}

	service := coalesce(
		first.Labels["service"],
		w.CommonLabels["service"],
		w.GroupLabels["service"],
		"unknown-service",
	)

	return incident.Incident{
		ID:          coalesce(w.GroupKey, service),
		Service:     service,
		Environment: coalesce(first.Labels["environment"], w.CommonLabels["environment"], "unknown"),
		Severity:    coalesce(first.Labels["severity"], w.CommonLabels["severity"], "unknown"),
		Summary:     coalesce(first.Annotations["summary"], first.Annotations["description"], "alert received"),
		Source:      "alertmanager",
		Labels:      map[string]string(w.CommonLabels),
		StartedAt:   first.StartsAt,
	}
}

func coalesce(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

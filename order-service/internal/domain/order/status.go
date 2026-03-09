package order

import "time"

type WorkflowStatus struct {
	Position int32
	Code     string
	Name     string
}

type StatusHistoryItem struct {
	Position  int32
	Code      string
	Name      string
	ChangedAt time.Time
}

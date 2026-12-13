package protocol

// structured communication language for gundo
type GundoMessage struct {
	Type   string `json:"type"`
	TaskID string `json:"task_id,omitempty"`

	// used in going from controller to client
	TargetClientID string `json:"target_client_id,omitempty"`

	// used in going from client to controller
	ClientID string `json:"client_id,omitempty"`

	Action string `json:"action,omitempty"`
	Input  string `json:"input,omitempty"`

	//using command to have cleaner field for custom commands
	Command string `json:"command,omitempty"`

	Output string `json:"output,omitempty"`
	Status string `json:"status,omitempty"`

	OS            string `json:"os,omitempty"`
	Version       string `json:"version,omitempty"`
	StartedAt     string `json:"started_at,omitempty"`
	UptimeSeconds int64  `json:"uptime_seconds,omitempty"`

	Timestamp string `json:"timestamp"`
}

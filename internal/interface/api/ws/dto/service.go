package dto

type Service struct {
	ID                 string        `json:"id"`
	Name               string        `json:"name"`
	Description        *string       `json:"description"`
	Enabled            bool          `json:"enabled"`
	PingTimeoutMs      int32         `json:"ping_timeout_ms"`
	PollIntervalSec    int32         `json:"poll_interval_sec"`
	GroupID            *string       `json:"group_id"`
	AlertsMuted        bool          `json:"alerts_muted"`
	AlertsMutedUntil   *string       `json:"alerts_muted_until"`
	AlertAfterFailures int32         `json:"alert_after_failures"`
	CreatedAt          string        `json:"created_at"`
	UpdatedAt          string        `json:"updated_at"`
	Hosts              []Host        `json:"hosts"`
	Endpoints          []Endpoint    `json:"endpoints"`
	State              *ServiceState `json:"state"`
}

type Host struct {
	ID        string `json:"id"`
	Value     string `json:"value"`
	Enabled   bool   `json:"enabled"`
	SortOrder int32  `json:"sort_order"`
}

type Endpoint struct {
	ID                      string  `json:"id"`
	Name                    string  `json:"name"`
	Path                    string  `json:"path"`
	Enabled                 bool    `json:"enabled"`
	ExpectedHTTPStatusCodes []int32 `json:"expected_http_status_codes"`
}

type ServiceState struct {
	Status              string  `json:"status"`
	LastCheckAt         *string `json:"last_check_at"`
	LastSuccessAt       *string `json:"last_success_at"`
	LastFailureAt       *string `json:"last_failure_at"`
	ActiveHostID        *string `json:"active_host_id"`
	ActiveEndpointID    *string `json:"active_endpoint_id"`
	ConsecutiveFailures int32   `json:"consecutive_failures"`
	UpdatedAt           string  `json:"updated_at"`
}

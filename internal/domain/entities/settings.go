package entities

import (
	"encoding/json"
	"time"
)

const SettingIDBranding = "branding"

type Setting struct {
	ID        string
	Data      json.RawMessage
	CreatedAt time.Time
	UpdatedAt time.Time
}

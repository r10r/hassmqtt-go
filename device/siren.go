package device

import (
	hassmqtt "example.com/hassmqtt"
)

// SirenConfig represents the discovery payload for a siren.
type SirenConfig struct {
	Name                 string              `json:"name"`
	UniqueID             string              `json:"unique_id"`
	CommandTopic         string              `json:"command_topic"`
	StateTopic           string              `json:"state_topic,omitempty"`
	DurationStateTopic   string              `json:"duration_state_topic,omitempty"`
	DurationCommandTopic string              `json:"duration_command_topic,omitempty"`
	AvailabilityTopic    string              `json:"availability_topic,omitempty"`
	PayloadAvailable     string              `json:"payload_available,omitempty"`
	PayloadNotAvailable  string              `json:"payload_not_available,omitempty"`
	Device               hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for siren).
func (sr SirenConfig) Component() string {
	return "siren"
}

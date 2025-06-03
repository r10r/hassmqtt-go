package device

import (
	hassmqtt "example.com/hassmqtt"
)

// CoverConfig represents the discovery payload for a cover.
type CoverConfig struct {
	Name                string              `json:"name"`
	UniqueID            string              `json:"unique_id"`
	CommandTopic        string              `json:"command_topic"`
	StateTopic          string              `json:"state_topic"`
	PositionTopic       string              `json:"position_topic,omitempty"`
	SetPositionTopic    string              `json:"set_position_topic,omitempty"`
	AvailabilityTopic   string              `json:"availability_topic,omitempty"`
	PayloadAvailable    string              `json:"payload_available,omitempty"`
	PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
	Device              hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for cover).
func (cov CoverConfig) Component() string {
	return "cover"
}

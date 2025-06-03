package device

import (
	hassmqtt "example.com/hassmqtt"
)

// VacuumConfig represents the discovery payload for a vacuum.
type VacuumConfig struct {
	Name                string              `json:"name"`
	UniqueID            string              `json:"unique_id"`
	CommandTopic        string              `json:"command_topic"`
	StateTopic          string              `json:"state_topic,omitempty"`
	AvailabilityTopic   string              `json:"availability_topic,omitempty"`
	PayloadAvailable    string              `json:"payload_available,omitempty"`
	PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
	Device              hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for vacuum).
func (v VacuumConfig) Component() string {
	return "vacuum"
}

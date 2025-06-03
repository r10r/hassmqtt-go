package device

import (
	hassmqtt "example.com/hassmqtt"
)

// FanConfig represents the discovery payload for a fan.
type FanConfig struct {
	Name                    string              `json:"name"`
	UniqueID                string              `json:"unique_id"`
	CommandTopic            string              `json:"command_topic"`
	SpeedStateTopic         string              `json:"speed_state_topic,omitempty"`
	SpeedCommandTopic       string              `json:"speed_command_topic,omitempty"`
	OscillationStateTopic   string              `json:"oscillation_state_topic,omitempty"`
	OscillationCommandTopic string              `json:"oscillation_command_topic,omitempty"`
	AvailabilityTopic       string              `json:"availability_topic,omitempty"`
	PayloadAvailable        string              `json:"payload_available,omitempty"`
	PayloadNotAvailable     string              `json:"payload_not_available,omitempty"`
	Device                  hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for fan).
func (f FanConfig) Component() string {
	return "fan"
}

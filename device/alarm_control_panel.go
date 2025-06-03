package device

import (
	hassmqtt "example.com/hassmqtt"
)

// AlarmControlPanelConfig represents the discovery payload for an alarm control panel.
type AlarmControlPanelConfig struct {
	Name                string              `json:"name"`
	UniqueID            string              `json:"unique_id"`
	StateTopic          string              `json:"state_topic"`
	CommandTopic        string              `json:"command_topic"`
	AvailabilityTopic   string              `json:"availability_topic,omitempty"`
	PayloadAvailable    string              `json:"payload_available,omitempty"`
	PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
	Device              hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for alarm_control_panel).
func (ac AlarmControlPanelConfig) Component() string {
	return "alarm_control_panel"
}

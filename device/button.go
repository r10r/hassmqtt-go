package device

import (
	hassmqtt "example.com/hassmqtt"
)

// ButtonConfig represents the discovery payload for a button.
type ButtonConfig struct {
	Name                string              `json:"name"`
	UniqueID            string              `json:"unique_id"`
	CommandTopic        string              `json:"command_topic"`
	PayloadPress        string              `json:"payload_press,omitempty"`
	AvailabilityTopic   string              `json:"availability_topic,omitempty"`
	PayloadAvailable    string              `json:"payload_available,omitempty"`
	PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
	Device              hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for button).
func (btn ButtonConfig) Component() string {
	return "button"
}

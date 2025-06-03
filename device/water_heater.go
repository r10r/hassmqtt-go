package device

import (
	hassmqtt "example.com/hassmqtt"
)

// WaterHeaterConfig represents the discovery payload for a water heater.
type WaterHeaterConfig struct {
	Name                    string              `json:"name"`
	UniqueID                string              `json:"unique_id"`
	CurrentTemperatureTopic string              `json:"current_temperature_topic,omitempty"`
	TemperatureCommandTopic string              `json:"temperature_command_topic,omitempty"`
	ModeStateTopic          string              `json:"mode_state_topic,omitempty"`
	ModeCommandTopic        string              `json:"mode_command_topic,omitempty"`
	AvailabilityTopic       string              `json:"availability_topic,omitempty"`
	PayloadAvailable        string              `json:"payload_available,omitempty"`
	PayloadNotAvailable     string              `json:"payload_not_available,omitempty"`
	Device                  hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for water_heater).
func (wh WaterHeaterConfig) Component() string {
	return "water_heater"
}

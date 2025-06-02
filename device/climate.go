// File: device/climate.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// ClimateConfig represents the discovery payload for a climate/HVAC entity.
type ClimateConfig struct {
    Name                    string              `json:"name"`
    UniqueID                string              `json:"unique_id"`
    CurrentTemperatureTopic string              `json:"current_temperature_topic,omitempty"`
    TemperatureCommandTopic string              `json:"temperature_command_topic,omitempty"`
    ModeStateTopic          string              `json:"mode_state_topic,omitempty"`
    ModeCommandTopic        string              `json:"mode_command_topic,omitempty"`
    FanModeStateTopic       string              `json:"fan_mode_state_topic,omitempty"`
    FanModeCommandTopic     string              `json:"fan_mode_command_topic,omitempty"`
    SwingModeStateTopic     string              `json:"swing_mode_state_topic,omitempty"`
    SwingModeCommandTopic   string              `json:"swing_mode_command_topic,omitempty"`
    AvailabilityTopic       string              `json:"availability_topic,omitempty"`
    PayloadAvailable        string              `json:"payload_available,omitempty"`
    PayloadNotAvailable     string              `json:"payload_not_available,omitempty"`
    Device                  hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this climate.
func (c ClimateConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/climate/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}

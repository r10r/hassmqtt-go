// File: device/fan.go
package device

import (
    "fmt"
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

// Topic returns the MQTT discovery topic for this fan.
func (f FanConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/fan/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}

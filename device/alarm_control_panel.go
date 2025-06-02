// File: device/alarm_control_panel.go
package device

import (
    "fmt"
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

// Topic returns the MQTT discovery topic for this alarm control panel.
func (ac AlarmControlPanelConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/alarm_control_panel/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}

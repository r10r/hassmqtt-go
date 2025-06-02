// File: device/light.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// LightConfig represents the discovery payload for a light.
type LightConfig struct {
    Name                   string              `json:"name"`
    UniqueID               string              `json:"unique_id"`
    CommandTopic           string              `json:"command_topic"`
    StateTopic             string              `json:"state_topic,omitempty"`
    BrightnessStateTopic   string              `json:"brightness_state_topic,omitempty"`
    BrightnessCommandTopic string              `json:"brightness_command_topic,omitempty"`
    ColorTempStateTopic    string              `json:"color_temp_state_topic,omitempty"`
    ColorTempCommandTopic  string              `json:"color_temp_command_topic,omitempty"`
    RGBStateTopic          string              `json:"rgb_state_topic,omitempty"`
    RGBCommandTopic        string              `json:"rgb_command_topic,omitempty"`
    AvailabilityTopic      string              `json:"availability_topic,omitempty"`
    PayloadAvailable       string              `json:"payload_available,omitempty"`
    PayloadNotAvailable    string              `json:"payload_not_available,omitempty"`
    Device                 hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this light.
func (l LightConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/light/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}

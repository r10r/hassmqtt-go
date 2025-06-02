// File: device/scene.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// SceneConfig represents the discovery payload for a scene.
type SceneConfig struct {
    Name         string              `json:"name"`
    UniqueID     string              `json:"unique_id"`
    CommandTopic string              `json:"command_topic"`
    Device       hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this scene.
func (sc SceneConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/scene/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}

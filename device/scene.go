package device

import (
	hassmqtt "example.com/hassmqtt"
)

// SceneConfig represents the discovery payload for a scene.
type SceneConfig struct {
	Name         string              `json:"name"`
	UniqueID     string              `json:"unique_id"`
	CommandTopic string              `json:"command_topic"`
	Device       hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for scene).
func (sc SceneConfig) Component() string {
	return "scene"
}

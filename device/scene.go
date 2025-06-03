package device

// SceneConfig represents the discovery payload for a scene.
type SceneConfig struct {
    BaseDevice
    CommandTopic string `json:"command_topic"`
}

// Component returns the device type (constant for scene).
func (sc SceneConfig) Component() string {
    return "scene"
}

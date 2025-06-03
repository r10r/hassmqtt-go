package device

// UpdateConfig represents the discovery payload for an update entity.
type UpdateConfig struct {
    BaseDevice
    CommandTopic string   `json:"command_topic"`
    StateTopic   string   `json:"state_topic,omitempty"`
    VersionTopic string   `json:"version_topic,omitempty"`
    ValuesTopic  string   `json:"values_topic,omitempty"`
}

// Component returns the device type (constant for update).
func (u UpdateConfig) Component() string {
    return "update"
}

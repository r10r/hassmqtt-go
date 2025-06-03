package device

// TextConfig represents the discovery payload for a text entity.
type TextConfig struct {
    BaseDevice
    StateTopic    string `json:"state_topic"`
    CommandTopic  string `json:"command_topic"`
}

// Component returns the device type (constant for text).
func (t TextConfig) Component() string {
    return "text"
}

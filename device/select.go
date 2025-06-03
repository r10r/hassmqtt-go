package device

// SelectConfig represents the discovery payload for a select entity.
type SelectConfig struct {
    BaseDevice
    StateTopic      string   `json:"state_topic"`
    CommandTopic    string   `json:"command_topic"`
    Options         []string `json:"options,omitempty"`
}

// Component returns the device type (constant for select).
func (s SelectConfig) Component() string {
    return "select"
}

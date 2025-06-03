package device

// CoverConfig represents the discovery payload for a cover.
type CoverConfig struct {
    BaseDevice
    CommandTopic      string `json:"command_topic"`
    StateTopic        string `json:"state_topic"`
    PositionTopic     string `json:"position_topic,omitempty"`
    SetPositionTopic  string `json:"set_position_topic,omitempty"`
}

// Component returns the device type (constant for cover).
func (cov CoverConfig) Component() string {
    return "cover"
}

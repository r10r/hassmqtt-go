package device

// SirenConfig represents the discovery payload for a siren.
type SirenConfig struct {
    BaseDevice
    CommandTopic         string `json:"command_topic"`
    StateTopic           string `json:"state_topic,omitempty"`
    DurationStateTopic   string `json:"duration_state_topic,omitempty"`
    DurationCommandTopic string `json:"duration_command_topic,omitempty"`
}

// Component returns the device type (constant for siren).
func (sr SirenConfig) Component() string {
    return "siren"
}

package device

// VacuumConfig represents the discovery payload for a vacuum.
type VacuumConfig struct {
    BaseDevice
    CommandTopic string `json:"command_topic"`
    StateTopic   string `json:"state_topic,omitempty"`
}

// Component returns the device type (constant for vacuum).
func (v VacuumConfig) Component() string {
    return "vacuum"
}

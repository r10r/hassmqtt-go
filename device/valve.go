package device

// ValveConfig represents the discovery payload for a valve.
type ValveConfig struct {
    BaseDevice
    CommandTopic      string `json:"command_topic"`
    StateTopic        string `json:"state_topic,omitempty"`
    PositionTopic     string `json:"position_topic,omitempty"`
    SetPositionTopic  string `json:"set_position_topic,omitempty"`
}

// Component returns the device type (constant for valve).
func (vl ValveConfig) Component() string {
    return "valve"
}

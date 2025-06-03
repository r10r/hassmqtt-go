package device

// SwitchConfig represents the discovery payload for a switch.
type SwitchConfig struct {
    BaseDevice
    CommandTopic        string `json:"command_topic"`
    StateTopic          string `json:"state_topic,omitempty"`
    PayloadOn           string `json:"payload_on,omitempty"`
    PayloadOff          string `json:"payload_off,omitempty"`
}

// Component returns the device type (constant for switch).
func (sw SwitchConfig) Component() string {
    return "switch"
}

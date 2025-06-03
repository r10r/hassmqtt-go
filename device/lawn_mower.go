package device

// LawnMowerConfig represents the discovery payload for a lawn mower.
type LawnMowerConfig struct {
    BaseDevice
    CommandTopic        string `json:"command_topic"`
    StateTopic          string `json:"state_topic,omitempty"`
    BatteryStateTopic   string `json:"battery_state_topic,omitempty"`
}

// Component returns the device type (constant for lawn_mower).
func (lm LawnMowerConfig) Component() string {
    return "lawn_mower"
}

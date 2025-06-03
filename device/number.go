package device

// NumberConfig represents the discovery payload for a number entity.
type NumberConfig struct {
    BaseDevice
    StateTopic        string  `json:"state_topic"`
    CommandTopic      string  `json:"command_topic"`
    Min               float64 `json:"min,omitempty"`
    Max               float64 `json:"max,omitempty"`
    Step              float64 `json:"step,omitempty"`
    UnitOfMeasurement string  `json:"unit_of_measurement,omitempty"`
}

// Component returns the device type (constant for number).
func (n NumberConfig) Component() string {
    return "number"
}

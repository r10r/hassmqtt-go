package device

// BinarySensorConfig represents the discovery payload for a binary sensor.
type BinarySensorConfig struct {
    BaseDevice
    StateTopic  string `json:"state_topic"`
    DeviceClass string `json:"device_class,omitempty"`
    PayloadOn   string `json:"payload_on,omitempty"`
    PayloadOff  string `json:"payload_off,omitempty"`
}

// Component returns the device type (constant for binary_sensor).
func (bs BinarySensorConfig) Component() string {
    return "binary_sensor"
}

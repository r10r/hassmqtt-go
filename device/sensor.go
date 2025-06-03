package device

// SensorConfig represents the discovery payload for a sensor.
type SensorConfig struct {
    BaseDevice
    StateTopic        string `json:"state_topic"`
    UnitOfMeasurement string `json:"unit_of_measurement,omitempty"`
    DeviceClass       string `json:"device_class,omitempty"`
    ValueTemplate     string `json:"value_template,omitempty"`
}

// Component returns the device type (constant for sensor).
func (s SensorConfig) Component() string {
    return "sensor"
}

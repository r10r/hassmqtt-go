package device

// DeviceTrackerConfig represents the discovery payload for a device tracker.
type DeviceTrackerConfig struct {
    BaseDevice
    StateTopic     string `json:"state_topic"`
    PayloadHome    string `json:"payload_home,omitempty"`
    PayloadNotHome string `json:"payload_not_home,omitempty"`
}

// Component returns the device type (constant for device_tracker).
func (dt DeviceTrackerConfig) Component() string {
    return "device_tracker"
}

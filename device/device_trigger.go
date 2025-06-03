package device

// DeviceTriggerConfig represents the discovery payload for a device trigger.
type DeviceTriggerConfig struct {
    BaseDevice
    TriggerTopic    string `json:"trigger_topic"`
    PayloadTriggered string `json:"payload_triggered,omitempty"`
}

// Component returns the device type (constant for device_trigger).
func (dt DeviceTriggerConfig) Component() string {
    return "device_trigger"
}

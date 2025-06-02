// File: entity/device_tracker.go
package entity

// DeviceTrackerConfig represents the discovery payload for a device tracker.
type DeviceTrackerConfig struct {
    Name               string     ` + "`json:\"name\"`" + `
    UniqueID           string     ` + "`json:\"unique_id\"`" + `
    StateTopic         string     ` + "`json:\"state_topic\"`" + `
    PayloadHome        string     ` + "`json:\"payload_home,omitempty\"`" + `
    PayloadNotHome     string     ` + "`json:\"payload_not_home,omitempty\"`" + `
    AvailabilityTopic  string     ` + "`json:\"availability_topic,omitempty\"`" + `
    PayloadAvailable   string     ` + "`json:\"payload_available,omitempty\"`" + `
    PayloadNotAvailable string    ` + "`json:\"payload_not_available,omitempty\"`" + `
    Device             BaseDevice ` + "`json:\"device\"`" + `
}

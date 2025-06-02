// File: entity/binary_sensor.go
package entity

// BinarySensorConfig represents the discovery payload for a binary sensor.
type BinarySensorConfig struct {
    Name               string     ` + "`json:\"name\"`" + `
    UniqueID           string     ` + "`json:\"unique_id\"`" + `
    StateTopic         string     ` + "`json:\"state_topic\"`" + `
    DeviceClass        string     ` + "`json:\"device_class,omitempty\"`" + `
    PayloadOn          string     ` + "`json:\"payload_on,omitempty\"`" + `
    PayloadOff         string     ` + "`json:\"payload_off,omitempty\"`" + `
    AvailabilityTopic  string     ` + "`json:\"availability_topic,omitempty\"`" + `
    PayloadAvailable   string     ` + "`json:\"payload_available,omitempty\"`" + `
    PayloadNotAvailable string    ` + "`json:\"payload_not_available,omitempty\"`" + `
    Device             BaseDevice ` + "`json:\"device\"`" + `
}

// File: entity/sensor.go
package entity

// SensorConfig represents the discovery payload for a sensor.
type SensorConfig struct {
    Name               string     ` + "`json:\"name\"`" + `
    UniqueID           string     ` + "`json:\"unique_id\"`" + `
    StateTopic         string     ` + "`json:\"state_topic\"`" + `
    UnitOfMeasurement  string     ` + "`json:\"unit_of_measurement,omitempty\"`" + `
    DeviceClass        string     ` + "`json:\"device_classomitempty\"`" + `
    ValueTemplate      string     ` + "`json:\"value_templateomitempty\"`" + `
    AvailabilityTopic  string     ` + "`json:\"availability_topicomitempty\"`" + `
    PayloadAvailable   string     ` + "`json:\"payload_availableomitempty\"`" + `
    PayloadNotAvailable string    ` + "`json:\"payload_not_availableomitempty\"`" + `
    Device             BaseDevice ` + "`json:\"device\"`" + `
}

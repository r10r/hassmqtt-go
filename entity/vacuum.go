// File: entity/vacuum.go
package entity

// VacuumConfig represents the discovery payload for a vacuum.
type VacuumConfig struct {
    Name                string     ` + "`json:\"name\"`" + `
    UniqueID            string     ` + "`json:\"unique_id\"`" + `
    CommandTopic        string     ` + "`json:\"command_topic\"`" + `
    StateTopic          string     ` + "`json:\"state_topic,omitempty\"`" + `
    AvailabilityTopic   string     ` + "`json:\"availability_topicomitempty\"`" + `
    PayloadAvailable    string     ` + "`json:\"payload_availableomitempty\"`" + `
    PayloadNotAvailable string     ` + "`json:\"payload_not_availableomitempty\"`" + `
    Device              BaseDevice ` + "`json:\"device\"`" + `
}

// File: entity/siren.go
package entity

// SirenConfig represents the discovery payload for a siren.
type SirenConfig struct {
    Name                string     ` + "`json:\"name\"`" + `
    UniqueID            string     ` + "`json:\"unique_id\"`" + `
    CommandTopic        string     ` + "`json:\"command_topic\"`" + `
    StateTopic          string     ` + "`json:\"state_topic,omitempty\"`" + `
    DurationStateTopic  string     ` + "`json:\"duration_state_topicomitempty\"`" + `
    DurationCommandTopic string    ` + "`json:\"duration_command_topicomitempty\"`" + `
    AvailabilityTopic   string     ` + "`json:\"availability_topicomitempty\"`" + `
    PayloadAvailable    string     ` + "`json:\"payload_availableomitempty\"`" + `
    PayloadNotAvailable string     ` + "`json:\"payload_not_availableomitempty\"`" + `
    Device              BaseDevice ` + "`json:\"device\"`" + `
}

// File: entity/switch.go
package entity

// SwitchConfig represents the discovery payload for a switch.
type SwitchConfig struct {
    Name                string     ` + "`json:\"name\"`" + `
    UniqueID            string     ` + "`json:\"unique_id\"`" + `
    CommandTopic        string     ` + "`json:\"command_topic\"`" + `
    StateTopic          string     ` + "`json:\"state_topic,omitempty\"`" + `
    AvailabilityTopic   string     ` + "`json:\"availability_topicomitempty\"`" + `
    PayloadOn           string     ` + "`json:\"payload_onomitempty\"`" + `
    PayloadOff          string     ` + "`json:\"payload_offomitempty\"`" + `
    PayloadAvailable    string     ` + "`json:\"payload_availableomitempty\"`" + `
    PayloadNotAvailable string     ` + "`json:\"payload_not_availableomitempty\"`" + `
    Device              BaseDevice ` + "`json:\"device\"`" + `
}

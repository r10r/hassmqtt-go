// File: entity/valve.go
package entity

// ValveConfig represents the discovery payload for a valve.
type ValveConfig struct {
    Name                string     ` + "`json:\"name\"`" + `
    UniqueID            string     ` + "`json:\"unique_id\"`" + `
    CommandTopic        string     ` + "`json:\"command_topic\"`" + `
    StateTopic          string     ` + "`json:\"state_topic,omitempty\"`" + `
    PositionTopic       string     ` + "`json:\"position_topicomitempty\"`" + `
    SetPositionTopic    string     ` + "`json:\"set_position_topicomitempty\"`" + `
    AvailabilityTopic   string     ` + "`json:\"availability_topicomitempty\"`" + `
    PayloadAvailable    string     ` + "`json:\"payload_availableomitempty\"`" + `
    PayloadNotAvailable string     ` + "`json:\"payload_not_availableomitempty\"`" + `
    Device              BaseDevice ` + "`json:\"device\"`" + `
}

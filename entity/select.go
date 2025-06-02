// File: entity/select.go
package entity

// SelectConfig represents the discovery payload for a select entity.
type SelectConfig struct {
    Name                string     ` + "`json:\"name\"`" + `
    UniqueID            string     ` + "`json:\"unique_id\"`" + `
    StateTopic          string     ` + "`json:\"state_topic\"`" + `
    CommandTopic        string     ` + "`json:\"command_topic\"`" + `
    Options             []string   ` + "`json:\"options,omitempty\"`" + `
    AvailabilityTopic   string     ` + "`json:\"availability_topic,omitempty\"`" + `
    PayloadAvailable    string     ` + "`json:\"payload_available,omitempty\"`" + `
    PayloadNotAvailable string     ` + "`json:\"payload_not_available,omitempty\"`" + `
    Device              BaseDevice ` + "`json:\"device\"`" + `
}

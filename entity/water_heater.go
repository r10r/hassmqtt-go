// File: entity/water_heater.go
package entity

// WaterHeaterConfig represents the discovery payload for a water heater.
type WaterHeaterConfig struct {
    Name                   string     ` + "`json:\"name\"`" + `
    UniqueID               string     ` + "`json:\"unique_id\"`" + `
    CurrentTemperatureTopic string    ` + "`json:\"current_temperature_topic,omitempty`" + `
    TemperatureCommandTopic string    ` + "`json:\"temperature_command_topic,omitempty`" + `
    ModeStateTopic          string    ` + "`json:\"mode_state_topic,omitempty`" + `
    ModeCommandTopic        string    ` + "`json:\"mode_command_topic,omitempty`" + `
    AvailabilityTopic       string    ` + "`json:\"availability_topic,omitempty`" + `
    PayloadAvailable        string    ` + "`json:\"payload_available,omitempty`" + `
    PayloadNotAvailable     string    ` + "`json:\"payload_not_available,omitempty`" + `
    Device                  BaseDevice ` + "`json:\"device\"`" + `
}

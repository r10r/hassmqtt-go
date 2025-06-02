// File: entity/water_heater.go
package entity

// WaterHeaterConfig represents the discovery payload for a water heater.
type WaterHeaterConfig struct {
    Name                   string     ` + "`json:\"name\"`" + `
    UniqueID               string     ` + "`json:\"unique_id\"`" + `
    CurrentTemperatureTopic string    ` + "`json:\"current_temperature_topicomitempty\"`" + `
    TemperatureCommandTopic string    ` + "`json:\"temperature_command_topicomitempty\"`" + `
    ModeStateTopic          string    ` + "`json:\"mode_state_topicomitempty\"`" + `
    ModeCommandTopic        string    ` + "`json:\"mode_command_topicomitempty\"`" + `
    AvailabilityTopic       string    ` + "`json:\"availability_topicomitempty\"`" + `
    PayloadAvailable        string    ` + "`json:\"payload_availableomitempty\"`" + `
    PayloadNotAvailable     string    ` + "`json:\"payload_not_availableomitempty\"`" + `
    Device                  BaseDevice ` + "`json:\"device\"`" + `
}

// File: hassmqtt.go
package hassmqtt

import (
    "encoding/json"
    "fmt"
    mqtt "github.com/eclipse/paho.mqtt.golang"
    "example.com/hassmqtt/entity"
)

// Config holds the MQTT client, discovery prefix, and device identifier.
type Config struct {
    Client          mqtt.Client
    DiscoveryPrefix string // usually "homeassistant"
    DeviceID        string // unique ID for the device
}

// BaseDevice holds common device information for discovery payloads.
type BaseDevice struct {
    Identifiers  []string ` + "`json:\"identifiers\"`" + `
    Manufacturer string   ` + "`json:\"manufacturer,omitempty\"`" + `
    Model        string   ` + "`json:\"model,omitempty\"`" + `
    Name         string   ` + "`json:\"name,omitempty\"`" + `
}

// publishDiscovery marshals payload into JSON and publishes to discovery topic.
func (cfg *Config) publishDiscovery(topicSuffix string, payload interface{}) error {
    topic := fmt.Sprintf("%s/%s/%s/config", cfg.DiscoveryPrefix, topicSuffix, cfg.DeviceID)
    data, err := json.Marshal(payload)
    if err != nil {
        return err
    }
    token := cfg.Client.Publish(topic, 0, true, data)
    token.Wait()
    return token.Error()
}

// PublishAlarmControlPanel registers an alarm control panel.
func (cfg *Config) PublishAlarmControlPanel(panelID, name, stateTopic, commandTopic string, device BaseDevice) error {
    ac := entity.AlarmControlPanelConfig{
        Name:             name,
        UniqueID:         fmt.Sprintf("%s_%s", cfg.DeviceID, panelID),
        StateTopic:       stateTopic,
        CommandTopic:     commandTopic,
        AvailabilityTopic: fmt.Sprintf("%s/alarm_control_panel/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:  "online",
        PayloadNotAvailable: "offline",
        Device:           convertBaseDevice(device),
    }
    return cfg.publishDiscovery("alarm_control_panel", ac)
}

// PublishBinarySensor registers a binary sensor.
func (cfg *Config) PublishBinarySensor(sensorID, name, stateTopic, deviceClass string, device BaseDevice) error {
    bs := entity.BinarySensorConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, sensorID),
        StateTopic:         stateTopic,
        DeviceClass:        deviceClass,
        PayloadOn:          "ON",
        PayloadOff:         "OFF",
        AvailabilityTopic:  fmt.Sprintf("%s/binary_sensor/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("binary_sensor", bs)
}

// PublishButton registers a button component.
func (cfg *Config) PublishButton(buttonID, name, commandTopic string, device BaseDevice) error {
    btn := entity.ButtonConfig{
        Name:              name,
        UniqueID:          fmt.Sprintf("%s_%s", cfg.DeviceID, buttonID),
        CommandTopic:      commandTopic,
        PayloadPress:      "PRESS",
        AvailabilityTopic: fmt.Sprintf("%s/button/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:  "online",
        PayloadNotAvailable: "offline",
        Device:            convertBaseDevice(device),
    }
    return cfg.publishDiscovery("button", btn)
}

// PublishCamera registers a camera component.
func (cfg *Config) PublishCamera(cameraID, name, topic string, device BaseDevice) error {
    cam := entity.CameraConfig{
        Name:             name,
        UniqueID:         fmt.Sprintf("%s_%s", cfg.DeviceID, cameraID),
        Topic:            topic,
        AvailabilityTopic: fmt.Sprintf("%s/camera/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:  "online",
        PayloadNotAvailable: "offline",
        Device:           convertBaseDevice(device),
    }
    return cfg.publishDiscovery("camera", cam)
}

// PublishCover registers a cover component.
func (cfg *Config) PublishCover(coverID, name, stateTopic, commandTopic string, device BaseDevice) error {
    cov := entity.CoverConfig{
        Name:             name,
        UniqueID:         fmt.Sprintf("%s_%s", cfg.DeviceID, coverID),
        StateTopic:       stateTopic,
        CommandTopic:     commandTopic,
        AvailabilityTopic: fmt.Sprintf("%s/cover/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:  "online",
        PayloadNotAvailable: "offline",
        Device:           convertBaseDevice(device),
    }
    return cfg.publishDiscovery("cover", cov)
}

// PublishDeviceTracker registers a device tracker.
func (cfg *Config) PublishDeviceTracker(trackerID, name, stateTopic string, device BaseDevice) error {
    dt := entity.DeviceTrackerConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, trackerID),
        StateTopic:         stateTopic,
        PayloadHome:        "home",
        PayloadNotHome:     "not_home",
        AvailabilityTopic:  fmt.Sprintf("%s/device_tracker/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("device_tracker", dt)
}

// PublishFan registers a fan component.
func (cfg *Config) PublishFan(fanID, name, commandTopic string, device BaseDevice) error {
    f := entity.FanConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, fanID),
        CommandTopic:       commandTopic,
        AvailabilityTopic:  fmt.Sprintf("%s/fan/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("fan", f)
}

// PublishClimate registers a climate/HVAC component.
func (cfg *Config) PublishClimate(climateID, name string, device BaseDevice) error {
    c := entity.ClimateConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, climateID),
        AvailabilityTopic:  fmt.Sprintf("%s/climate/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:            convertBaseDevice(device),
    }
    return cfg.publishDiscovery("climate", c)
}

// PublishLight registers a light component.
func (cfg *Config) PublishLight(lightID, name, stateTopic, commandTopic string, device BaseDevice) error {
    l := entity.LightConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, lightID),
        StateTopic:         stateTopic,
        CommandTopic:       commandTopic,
        AvailabilityTopic:  fmt.Sprintf("%s/light/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("light", l)
}

// PublishLock registers a lock component.
func (cfg *Config) PublishLock(lockID, name, stateTopic, commandTopic string, device BaseDevice) error {
    lk := entity.LockConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, lockID),
        StateTopic:         stateTopic,
        CommandTopic:       commandTopic,
        AvailabilityTopic:  fmt.Sprintf("%s/lock/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("lock", lk)
}

// PublishNumber registers a number entity.
func (cfg *Config) PublishNumber(numberID, name, stateTopic, commandTopic string, min, max, step float64, unit string, device BaseDevice) error {
    n := entity.NumberConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, numberID),
        StateTopic:         stateTopic,
        CommandTopic:       commandTopic,
        Min:                min,
        Max:                max,
        Step:               step,
        UnitOfMeasurement:  unit,
        AvailabilityTopic:  fmt.Sprintf("%s/number/%s/availability", cfg.DiscoveryPrefix,	cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("number", n)
}

// PublishSelect registers a select entity.
func (cfg *Config) PublishSelect(selectID, name, stateTopic, commandTopic string, options []string, device BaseDevice) error {
    s := entity.SelectConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, selectID),
        StateTopic:         stateTopic,
        CommandTopic:       commandTopic,
        Options:            options,
        AvailabilityTopic:  fmt.Sprintf("%s/select/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("select", s)
}

// PublishScene registers a scene.
func (cfg *Config) PublishScene(sceneID, name, commandTopic string, device BaseDevice) error {
    sc := entity.SceneConfig{
        Name:         name,
        UniqueID:     fmt.Sprintf("%s_%s", cfg.DeviceID, sceneID),
        CommandTopic: commandTopic,
        Device:       convertBaseDevice(device),
    }
    return cfg.publishDiscovery("scene", sc)
}

// PublishSensorConfig registers a sensor.
func (cfg *Config) PublishSensorConfig(sensorID, name, stateTopic, unit, deviceClass string, device BaseDevice) error {
    s := entity.SensorConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, sensorID),
        StateTopic:         stateTopic,
        UnitOfMeasurement:  unit,
        DeviceClass:        deviceClass,
        AvailabilityTopic:  fmt.Sprintf("%s/sensor/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("sensor", s)
}

// PublishSiren registers a siren component.
func (cfg *Config) PublishSiren(sirenID, name, commandTopic, stateTopic string, device BaseDevice) error {
    sr := entity.SirenConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, sirenID),
        CommandTopic:       commandTopic,
        StateTopic:         stateTopic,
        AvailabilityTopic:  fmt.Sprintf("%s/siren/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("siren", sr)
}

// PublishSwitch registers a switch component.
func (cfg *Config) PublishSwitch(switchID, name, stateTopic, commandTopic string, device BaseDevice) error {
    sw := entity.SwitchConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, switchID),
        StateTopic:         stateTopic,
        CommandTopic:       commandTopic,
        PayloadOn:          "ON",
        PayloadOff:         "OFF",
        AvailabilityTopic:  fmt.Sprintf("%s/switch/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("switch", sw)
}

// PublishVacuum registers a vacuum component.
func (cfg *Config) PublishVacuum(vacID, name, stateTopic, commandTopic string, device BaseDevice) error {
    v := entity.VacuumConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, vacID),
        StateTopic:         stateTopic,
        CommandTopic:       commandTopic,
        AvailabilityTopic:  fmt.Sprintf("%s/vacuum/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("vacuum", v)
}

// PublishValve registers a valve component.
func (cfg *Config) PublishValve(valveID, name, stateTopic, commandTopic string, device BaseDevice) error {
    vl := entity.ValveConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, valveID),
        StateTopic:         stateTopic,
        CommandTopic:       commandTopic,
        AvailabilityTopic:  fmt.Sprintf("%s/valve/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("valve", vl)
}

// PublishWaterHeater registers a water heater component.
func (cfg *Config) PublishWaterHeater(whID, name string, device BaseDevice) error {
    wh := entity.WaterHeaterConfig{
        Name:               name,
        UniqueID:           fmt.Sprintf("%s_%s", cfg.DeviceID, whID),
        AvailabilityTopic:  fmt.Sprintf("%s/water_heater/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:   "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("water_heater", wh)
}

// PublishNotification registers a notification component.
func (cfg *Config) PublishNotification(notifyID, name, messageTopic, titleTopic string, device BaseDevice) error {
    nt := entity.NotificationConfig{
        Name:              name,
        UniqueID:          fmt.Sprintf("%s_%s", cfg.DeviceID, notifyID),
        MessageTopic:      messageTopic,
        TitleTopic:        titleTopic,
        AvailabilityTopic: fmt.Sprintf("%s/notify/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:  "online",
        PayloadNotAvailable: "offline",
        Device:            convertBaseDevice(device),
    }
    return cfg.publishDiscovery("notify", nt)
}

// PublishTagScanner registers a tag scanner component.
func (cfg *Config) PublishTagScanner(tsID, name, topic string, device BaseDevice) error {
    ts := entity.TagScannerConfig{
        Name:              name,
        UniqueID:          fmt.Sprintf("%s_%s", cfg.DeviceID, tsID),
        Topic:             topic,
        AvailabilityTopic: fmt.Sprintf("%s/tag_scanner/%s/availability", cfg.DiscoveryPrefix, cfg.DeviceID),
        PayloadAvailable:  "online",
        PayloadNotAvailable: "offline",
        Device:             convertBaseDevice(device),
    }
    return cfg.publishDiscovery("tag_scanner", ts)
}

// convertBaseDevice converts BaseDevice from main package to entity.BaseDevice
func convertBaseDevice(d BaseDevice) entity.BaseDevice {
    return entity.BaseDevice{
        Identifiers:  d.Identifiers,
        Manufacturer: d.Manufacturer,
        Model:        d.Model,
        Name:         d.Name,
    }
}

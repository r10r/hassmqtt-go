package device

import (
    "fmt"
    "testing"
    hassmqtt "example.com/hassmqtt"
)

// Helper to create a dummy config
func dummyConfig() *hassmqtt.Config {
    return &hassmqtt.Config{
        DiscoveryPrefix: "homeassistant",
        DeviceID:        "test_device",
    }
}

func TestAlarmControlPanelTopic(t *testing.T) {
    cfg := dummyConfig()
    ac := AlarmControlPanelConfig{
        Name:       "Test Alarm",
        UniqueID:   "alarm_1",
        StateTopic: "state/alarm",
        CommandTopic: "cmd/alarm",
        Device: hassmqtt.BaseDevice{
            Identifiers: []string{"test_device"},
        },
    }
    expected := fmt.Sprintf("%s/alarm_control_panel/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
    if ac.Topic(cfg) != expected {
        t.Errorf("AlarmControlPanelConfig.Topic = %s; want %s", ac.Topic(cfg), expected)
    }
}

func TestBinarySensorTopic(t *testing.T) {
    cfg := dummyConfig()
    bs := BinarySensorConfig{
        Name:       "Test Sensor",
        UniqueID:   "sensor_1",
        StateTopic: "state/sensor",
        DeviceClass: "motion",
        Device: hassmqtt.BaseDevice{
            Identifiers: []string{"test_device"},
        },
    }
    expected := fmt.Sprintf("%s/binary_sensor/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
    if bs.Topic(cfg) != expected {
        t.Errorf("BinarySensorConfig.Topic = %s; want %s", bs.Topic(cfg), expected)
    }
}

func TestLightTopic(t *testing.T) {
    cfg := dummyConfig()
    light := LightConfig{
        Name:       "Test Light",
        UniqueID:   "light_1",
        CommandTopic: "cmd/light",
        StateTopic:   "state/light",
        Device: hassmqtt.BaseDevice{
            Identifiers: []string{"test_device"},
        },
    }
    expected := fmt.Sprintf("%s/light/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
    if light.Topic(cfg) != expected {
        t.Errorf("LightConfig.Topic = %s; want %s", light.Topic(cfg), expected)
    }
}

func TestLockTopic(t *testing.T) {
    cfg := dummyConfig()
    lock := LockConfig{
        Name:       "Test Lock",
        UniqueID:   "lock_1",
        CommandTopic: "cmd/lock",
        StateTopic:   "state/lock",
        Device: hassmqtt.BaseDevice{
            Identifiers: []string{"test_device"},
        },
    }
    expected := fmt.Sprintf("%s/lock/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
    if lock.Topic(cfg) != expected {
        t.Errorf("LockConfig.Topic = %s; want %s", lock.Topic(cfg), expected)
    }
}

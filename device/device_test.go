package device

import (
    "encoding/json"
    "testing"
)

func TestAlarmControlPanelComponent(t *testing.T) {
    ac := AlarmControlPanelConfig{BaseDevice: BaseDevice{Name: "Test Alarm", UniqueID: "alarm1"}, StateTopic: "state", CommandTopic: "cmd"}
    if ac.Component() != "alarm_control_panel" {
        t.Errorf("Expected component 'alarm_control_panel', got '%s'", ac.Component())
    }
    data, err := json.Marshal(ac)
    if err != nil {
        t.Fatalf("JSON marshal failed: %v", err)
    }
    var result map[string]interface{}
    if err := json.Unmarshal(data, &result); err != nil {
        t.Fatalf("JSON unmarshal failed: %v", err)
    }
    if result["unique_id"] != "alarm1" {
        t.Errorf("Expected unique_id 'alarm1', got '%v'", result["unique_id"])
    }
}

func TestBinarySensorComponent(t *testing.T) {
    bs := BinarySensorConfig{BaseDevice: BaseDevice{Name: "Test Sensor", UniqueID: "sensor1"}, StateTopic: "state", DeviceClass: "motion", PayloadOn: "ON", PayloadOff: "OFF"}
    if bs.Component() != "binary_sensor" {
        t.Errorf("Expected component 'binary_sensor', got '%s'", bs.Component())
    }
}

func TestButtonComponent(t *testing.T) {
    btn := ButtonConfig{BaseDevice: BaseDevice{Name: "Test Button", UniqueID: "btn1"}, CommandTopic: "cmd"}
    if btn.Component() != "button" {
        t.Errorf("Expected component 'button', got '%s'", btn.Component())
    }
}

func TestCameraComponent(t *testing.T) {
    cam := CameraConfig{BaseDevice: BaseDevice{Name: "Test Camera", UniqueID: "cam1"}, URL: "http://example.com", Framerate: 30}
    if cam.Component() != "camera" {
        t.Errorf("Expected component 'camera', got '%s'", cam.Component())
    }
}

func TestCoverComponent(t *testing.T) {
    cov := CoverConfig{BaseDevice: BaseDevice{Name: "Test Cover", UniqueID: "cover1"}, CommandTopic: "cmd", StateTopic: "st"}
    if cov.Component() != "cover" {
        t.Errorf("Expected component 'cover', got '%s'", cov.Component())
    }
}

func TestDeviceTrackerComponent(t *testing.T) {
    dt := DeviceTrackerConfig{BaseDevice: BaseDevice{Name: "Test Tracker", UniqueID: "dt1"}, StateTopic: "state"}
    if dt.Component() != "device_tracker" {
        t.Errorf("Expected component 'device_tracker', got '%s'", dt.Component())
    }
}

func TestDeviceTriggerComponent(t *testing.T) {
    dtr := DeviceTriggerConfig{BaseDevice: BaseDevice{Name: "Test Trigger", UniqueID: "tr1"}, TriggerTopic: "topic"}
    if dtr.Component() != "device_trigger" {
        t.Errorf("Expected component 'device_trigger', got '%s'", dtr.Component())
    }
}

func TestEventComponent(t *testing.T) {
    ec := EventConfig{BaseDevice: BaseDevice{Name: "Test Event", UniqueID: "ev1"}, EventTopic: "topic"}
    if ec.Component() != "event" {
        t.Errorf("Expected component 'event', got '%s'", ec.Component())
    }
}

func TestFanComponent(t *testing.T) {
    f := FanConfig{BaseDevice: BaseDevice{Name: "Test Fan", UniqueID: "fan1"}, CommandTopic: "cmd"}
    if f.Component() != "fan" {
        t.Errorf("Expected component 'fan', got '%s'", f.Component())
    }
}

func TestHumidifierComponent(t *testing.T) {
    h := HumidifierConfig{BaseDevice: BaseDevice{Name: "Test Humidifier", UniqueID: "hum1"}, CommandTopic: "cmd"}
    if h.Component() != "humidifier" {
        t.Errorf("Expected component 'humidifier', got '%s'", h.Component())
    }
}

func TestImageComponent(t *testing.T) {
    img := ImageConfig{BaseDevice: BaseDevice{Name: "Test Image", UniqueID: "img1"}, UrlTopic: "topic"}
    if img.Component() != "image" {
        t.Errorf("Expected component 'image', got '%s'", img.Component())
    }
}

func TestLawnMowerComponent(t *testing.T) {
    lm := LawnMowerConfig{BaseDevice: BaseDevice{Name: "Test Lawn Mower", UniqueID: "lm1"}, CommandTopic: "cmd"}
    if lm.Component() != "lawn_mower" {
        t.Errorf("Expected component 'lawn_mower', got '%s'", lm.Component())
    }
}

func TestClimateComponent(t *testing.T) {
    c := ClimateConfig{BaseDevice: BaseDevice{Name: "Test Climate", UniqueID: "cl1"}}
    if c.Component() != "climate" {
        t.Errorf("Expected component 'climate', got '%s'", c.Component())
    }
}

func TestLightComponent(t *testing.T) {
    l := LightConfig{BaseDevice: BaseDevice{Name: "Test Light", UniqueID: "light1"}, CommandTopic: "cmd"}
    if l.Component() != "light" {
        t.Errorf("Expected component 'light', got '%s'", l.Component())
    }
}

func TestLockComponent(t *testing.T) {
    lk := LockConfig{BaseDevice: BaseDevice{Name: "Test Lock", UniqueID: "lock1"}, CommandTopic: "cmd"}
    if lk.Component() != "lock" {
        t.Errorf("Expected component 'lock', got '%s'", lk.Component())
    }
}

func TestNumberComponent(t *testing.T) {
    n := NumberConfig{BaseDevice: BaseDevice{Name: "Test Number", UniqueID: "num1"}, StateTopic: "st", CommandTopic: "cmd", Min: 0, Max: 10, Step: 1}
    if n.Component() != "number" {
        t.Errorf("Expected component 'number', got '%s'", n.Component())
    }
}

func TestSelectComponent(t *testing.T) {
    s := SelectConfig{BaseDevice: BaseDevice{Name: "Test Select", UniqueID: "sel1"}, StateTopic: "st", CommandTopic: "cmd", Options: []string{"opt1", "opt2"}}
    if s.Component() != "select" {
        t.Errorf("Expected component 'select', got '%s'", s.Component())
    }
}

func TestSceneComponent(t *testing.T) {
    sc := SceneConfig{BaseDevice: BaseDevice{Name: "Test Scene", UniqueID: "scene1"}, CommandTopic: "cmd"}
    if sc.Component() != "scene" {
        t.Errorf("Expected component 'scene', got '%s'", sc.Component())
    }
}

func TestSensorComponent(t *testing.T) {
    s := SensorConfig{BaseDevice: BaseDevice{Name: "Test Sensor", UniqueID: "sens1"}, StateTopic: "st"}
    if s.Component() != "sensor" {
        t.Errorf("Expected component 'sensor', got '%s'", s.Component())
    }
}

func TestSirenComponent(t *testing.T) {
    sr := SirenConfig{BaseDevice: BaseDevice{Name: "Test Siren", UniqueID: "sir1"}, CommandTopic: "cmd"}
    if sr.Component() != "siren" {
        t.Errorf("Expected component 'siren', got '%s'", sr.Component())
    }
}

func TestSwitchComponent(t *testing.T) {
    sw := SwitchConfig{BaseDevice: BaseDevice{Name: "Test Switch", UniqueID: "sw1"}, CommandTopic: "cmd"}
    if sw.Component() != "switch" {
        t.Errorf("Expected component 'switch', got '%s'", sw.Component())
    }
}

func TestTextComponent(t *testing.T) {
    tct := TextConfig{BaseDevice: BaseDevice{Name: "Test Text", UniqueID: "txt1"}, StateTopic: "st", CommandTopic: "cmd"}
    if tct.Component() != "text" {
        t.Errorf("Expected component 'text', got '%s'", tct.Component())
    }
}

func TestUpdateComponent(t *testing.T) {
    up := UpdateConfig{BaseDevice: BaseDevice{Name: "Test Update", UniqueID: "up1"}, CommandTopic: "cmd"}
    if up.Component() != "update" {
        t.Errorf("Expected component 'update', got '%s'", up.Component())
    }
}

func TestVacuumComponent(t *testing.T) {
    v := VacuumConfig{BaseDevice: BaseDevice{Name: "Test Vacuum", UniqueID: "vac1"}, CommandTopic: "cmd"}
    if v.Component() != "vacuum" {
        t.Errorf("Expected component 'vacuum', got '%s'", v.Component())
    }
}

func TestValveComponent(t *testing.T) {
    vl := ValveConfig{BaseDevice: BaseDevice{Name: "Test Valve", UniqueID: "val1"}, CommandTopic: "cmd"}
    if vl.Component() != "valve" {
        t.Errorf("Expected component 'valve', got '%s'", vl.Component())
    }
}

func TestWaterHeaterComponent(t *testing.T) {
    wh := WaterHeaterConfig{BaseDevice: BaseDevice{Name: "Test Water Heater", UniqueID: "wh1"}}
    if wh.Component() != "water_heater" {
        t.Errorf("Expected component 'water_heater', got '%s'", wh.Component())
    }
}

func TestNotificationComponent(t *testing.T) {
    nt := NotificationConfig{BaseDevice: BaseDevice{Name: "Test Notify", UniqueID: "not1"}, MessageTopic: "msg"}
    if nt.Component() != "notify" {
        t.Errorf("Expected component 'notify', got '%s'", nt.Component())
    }
}

func TestTagScannerComponent(t *testing.T) {
    ts := TagScannerConfig{BaseDevice: BaseDevice{Name: "Test Tag", UniqueID: "tag1"}, Topic: "topic"}
    if ts.Component() != "tag_scanner" {
        t.Errorf("Expected component 'tag_scanner', got '%s'", ts.Component())
    }
}

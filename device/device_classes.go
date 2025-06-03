package device

// SensorDeviceClass defines supported device_class values for SensorConfig.
// Documentation: https://www.home-assistant.io/integrations/sensor.mqtt/#device-class
//
// The following are common sensor device classes:
const (
    SensorDeviceClassTemperature    = "temperature"
    SensorDeviceClassHumidity       = "humidity"
    SensorDeviceClassPressure       = "pressure"
    SensorDeviceClassPower          = "power"
    SensorDeviceClassEnergy         = "energy"
    SensorDeviceClassBattery        = "battery"
    SensorDeviceClassVoltage        = "voltage"
    SensorDeviceClassCurrent        = "current"
    SensorDeviceClassSignalStrength = "signal_strength"
)

// BinarySensorDeviceClass defines supported device_class values for BinarySensorConfig.
// Documentation: https://www.home-assistant.io/integrations/binary_sensor.mqtt/#device-class
//
// The following are common binary sensor device classes:
const (
    BinarySensorDeviceClassMotion    = "motion"
    BinarySensorDeviceClassDoor      = "door"
    BinarySensorDeviceClassWindow    = "window"
    BinarySensorDeviceClassSmoke     = "smoke"
    BinarySensorDeviceClassGas       = "gas"
    BinarySensorDeviceClassTamper    = "tamper"
    BinarySensorDeviceClassBattery   = "battery"
    BinarySensorDeviceClassProblem   = "problem"
    BinarySensorDeviceClassOccupancy = "occupancy"
    BinarySensorDeviceClassPower     = "power"
)

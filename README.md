# HassMQTT Go Module

`hassmqtt` is a Go helper package for publishing device configurations to Home Assistant via MQTT Discovery. It provides a `Config` struct to manage the MQTT client and discovery namespace, and interfaces for various device types (e.g., sensors, switches, lights). Each device config implements a `Topic` method that returns its discovery topic.

## Features

- Unified `Config.Register(Publisher)` method to publish any device config
- Predefined device configs in the `device` package:
  - Alarm Control Panel
  - Binary Sensor
  - Button
  - Camera
  - Cover
  - Device Tracker
  - Fan
  - Climate/HVAC
  - Light
  - Lock
  - Number
  - Select
  - Scene
  - Sensor
  - Siren
  - Switch
  - Vacuum
  - Valve
  - Water Heater
  - Notification
  - Tag Scanner

## Installation

```sh
go get example.com/hassmqtt
```

## Usage

1. Create an MQTT client (e.g., using Paho MQTT).
2. Construct a `hassmqtt.Config` with client, discovery prefix, and your unique device ID.
3. Instantiate a device config from the `device` package.
4. Call `cfg.Register(myDeviceConfig)` to publish the discovery payload.

## Example
See `examples/example.go` for a complete demonstration.

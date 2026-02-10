package parser

import (
	"fmt"
	"os"
	"strings"

	"github.com/ApexCorse/vera"
)

// ParsedSensor represents a sensor extracted from DBC with its hierarchy info
type ParsedSensor struct {
	Name       string // Sensor name (last part of MQTT topic)
	SignalName string // Original DBC signal name
	Section    string // Section name (first part of MQTT topic)
	Module     string // Module name (second part of MQTT topic)
	Topic      string // Full MQTT topic

	// CAN message info
	CanID     uint32
	StartBit  uint8
	BitLength uint8
	Factor    float64
	Offset    float64
}

// ParseResult holds all parsed sensors from the DBC file
type ParseResult struct {
	Sensors []ParsedSensor
}

// ParseFile parses a DBC file and extracts sensors with MQTT topics
func ParseFile(filepath string) (*ParseResult, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open DBC file: %w", err)
	}
	defer file.Close()

	config, err := vera.Parse(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse DBC file: %w", err)
	}

	// Build map of signal name -> topic from TP_ entries
	signalTopics := make(map[string]string)
	for _, st := range config.Topics {
		signalTopics[st.Signal] = st.Topic
	}

	var sensors []ParsedSensor

	// Iterate through all messages and signals
	for _, msg := range config.Messages {
		for _, sig := range msg.Signals {
			// Check if this signal has a topic
			topic, hasTopic := signalTopics[sig.Name]
			if !hasTopic {
				continue // Skip signals without topics
			}

			// Parse topic to get Section/Module/Sensor
			section, module, sensorName, err := parseTopic(topic)
			if err != nil {
				return nil, fmt.Errorf("signal '%s': %w", sig.Name, err)
			}

			sensor := ParsedSensor{
				Name:       sensorName,
				SignalName: sig.Name,
				Section:    section,
				Module:     module,
				Topic:      topic,
				CanID:      msg.ID,
				StartBit:   sig.StartBit,
				BitLength:  sig.Length,
				Factor:     float64(sig.Factor),
				Offset:     float64(sig.Offset),
			}

			sensors = append(sensors, sensor)
		}
	}

	return &ParseResult{Sensors: sensors}, nil
}

// parseTopic splits a topic like "Section/Module/SensorName" into its components
func parseTopic(topic string) (section, module, sensorName string, err error) {
	parts := strings.Split(topic, "/")
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("invalid topic format '%s': expected 3 levels (Section/Module/Sensor)", topic)
	}

	return parts[0], parts[1], parts[2], nil
}

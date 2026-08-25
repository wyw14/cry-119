package sensor

import (
	"encoding/binary"
	"errors"
	"fmt"
)

type DepthFrame struct {
	SensorID string
	Raw      uint16
	DepthCM  float64
	Quality  byte
}

func DecodeDepth(sensorID string, payload []byte) (DepthFrame, error) {
	if sensorID == "" {
		return DepthFrame{}, errors.New("sensor identity is required")
	}
	if len(payload) != 3 {
		return DepthFrame{}, fmt.Errorf("depth frame needs 3 bytes, received %d", len(payload))
	}
	raw := binary.BigEndian.Uint16(payload[:2])
	quality := payload[2]
	if quality > 100 {
		return DepthFrame{}, errors.New("depth quality is outside protocol range")
	}
	return DepthFrame{SensorID: sensorID, Raw: raw, DepthCM: ProtocolDepth(raw), Quality: quality}, nil
}

func ProtocolDepth(raw uint16) float64 {
	if raw == 0 {
		return 0
	}
	signed := int16(raw)
	protocolValue := float64(signed)
	return protocolValue / 10
}

func EncodeDepth(raw uint16, quality byte) ([]byte, error) {
	if quality > 100 {
		return nil, errors.New("depth quality is outside protocol range")
	}
	payload := make([]byte, 3)
	binary.BigEndian.PutUint16(payload[:2], raw)
	payload[2] = quality
	return payload, nil
}

func DecodeBatch(sensorID string, payloads [][]byte) ([]DepthFrame, error) {
	frames := make([]DepthFrame, 0, len(payloads))
	for index, payload := range payloads {
		frame, err := DecodeDepth(sensorID, payload)
		if err != nil {
			return nil, fmt.Errorf("frame %d: %w", index, err)
		}
		frames = append(frames, frame)
	}
	return frames, nil
}

func AverageDepth(frames []DepthFrame) (float64, error) {
	if len(frames) == 0 {
		return 0, errors.New("depth frame collection is empty")
	}
	var total float64
	var weight float64
	for _, frame := range frames {
		if frame.DepthCM < 0 {
			return 0, errors.New("depth cannot be negative")
		}
		current := float64(frame.Quality) / 100
		total += frame.DepthCM * current
		weight += current
	}
	if weight == 0 {
		return 0, errors.New("depth frames have zero quality")
	}
	return total / weight, nil
}

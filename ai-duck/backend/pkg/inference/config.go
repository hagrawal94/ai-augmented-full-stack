package inference

type InferenceConfig struct {
	Temperature float64
	TopP        float64
}

// Default config ensures non-zero temperature
var DefaultConfig = InferenceConfig{
	Temperature: 0.7,
	TopP:        0.9,
}

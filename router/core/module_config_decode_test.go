package core

import (
	"testing"
	"time"
)

type moduleConfigDecodeTestConfig struct {
	Enabled bool
	Timeout time.Duration
	Value   string
}

func TestDecodeModuleConfigParsesDuration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input map[string]any
		want  moduleConfigDecodeTestConfig
	}{
		{
			name: "duration field",
			input: map[string]any{
				"enabled": true,
				"timeout": "60s",
			},
			want: moduleConfigDecodeTestConfig{
				Enabled: true,
				Timeout: time.Minute,
			},
		},
		{
			name: "string field",
			input: map[string]any{
				"value": "60s",
			},
			want: moduleConfigDecodeTestConfig{
				Value: "60s",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got moduleConfigDecodeTestConfig
			if err := decodeModuleConfig(tt.input, &got); err != nil {
				t.Fatalf("decodeModuleConfig(%v) error = %v, want nil", tt.input, err)
			}

			if got != tt.want {
				t.Errorf("decodeModuleConfig(%v) = %+v, want %+v", tt.input, got, tt.want)
			}
		})
	}
}

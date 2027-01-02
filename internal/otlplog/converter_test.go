package otlplog

import (
	"testing"

	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
)

func TestConvertJSONNumericLevel(t *testing.T) {
	tests := []struct {
		name string
		line string
		want logspb.SeverityNumber
	}{
		// The numeric levels of pino and bunyan
		{"trace", `{"level":10,"time":1766664000000,"msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_TRACE},
		{"debug", `{"level":20,"time":1766664000000,"msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_DEBUG},
		{"info", `{"level":30,"time":1766664000000,"msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_INFO},
		{"warn", `{"level":40,"time":1766664000000,"msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_WARN},
		{"error", `{"level":50,"time":1766664000000,"msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_ERROR},
		{"fatal", `{"level":60,"time":1766664000000,"msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_FATAL},
		{"custom level", `{"level":35,"time":1766664000000,"msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_INFO},
		// OTLP severity numbers
		{"OTLP number in level", `{"level":17,"msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_ERROR},
		{"OTLP number in severity", `{"severity":10,"msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_INFO2},
		{"text level", `{"level":"error","msg":"a"}`, logspb.SeverityNumber_SEVERITY_NUMBER_ERROR},
	}

	converter := NewLogConverter()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record, err := converter.ConvertToOTLP(tt.line, FormatJSON)
			if err != nil {
				t.Fatalf("ConvertToOTLP() error = %v", err)
			}
			if record.SeverityNumber != tt.want {
				t.Errorf("SeverityNumber = %v, want %v", record.SeverityNumber, tt.want)
			}
		})
	}
}

package config

import "testing"

func TestLogConfigValidate(t *testing.T) {
	testCases := []struct {
		name     string
		settings LogConfig
		wantErr  bool
	}{
		{name: "valid", settings: LogConfig{File: "log/service.log", MaxSizeMB: 1, MaxBackups: 0, MaxAgeDays: 0}},
		{name: "missing file", settings: LogConfig{MaxSizeMB: 1}, wantErr: true},
		{name: "invalid size", settings: LogConfig{File: "log/service.log", MaxSizeMB: 0}, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.settings.Validate()
			if (err != nil) != testCase.wantErr {
				t.Fatalf("Validate error = %v, want error = %t", err, testCase.wantErr)
			}
		})
	}
}

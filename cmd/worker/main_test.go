package main

import "testing"

func TestConfigValidate(t *testing.T) {
	// These cases exercise accepted settings and each invalid polling boundary.
	tests := []struct {
		name    string
		config  config
		wantErr bool
	}{
		{
			name: "positive settings",
			config: config{
				PollDelay:   100,
				WorkerLimit: 4,
			},
		},
		{
			name: "zero poll delay",
			config: config{
				PollDelay:   0,
				WorkerLimit: 4,
			},
			wantErr: true,
		},
		{
			name: "negative poll delay",
			config: config{
				PollDelay:   -1,
				WorkerLimit: 4,
			},
			wantErr: true,
		},
		{
			name: "zero worker limit",
			config: config{
				PollDelay:   100,
				WorkerLimit: 0,
			},
			wantErr: true,
		},
		{
			name: "negative worker limit",
			config: config{
				PollDelay:   100,
				WorkerLimit: -1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Validate the same configuration contract for each boundary case.
			err := tt.config.validate()

			// Valid settings pass; non-positive polling settings are rejected.
			if (err != nil) != tt.wantErr {
				t.Fatalf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

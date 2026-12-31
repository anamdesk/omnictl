package main

import "testing"

func TestParseDevicesArgs(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantOnline bool
		wantErr    bool
	}{
		{name: "no args", args: nil, wantOnline: false},
		{name: "online flag", args: []string{"--online"}, wantOnline: true},
		{name: "duplicate online flag", args: []string{"--online", "--online"}, wantOnline: true},
		{name: "unknown flag", args: []string{"--all"}, wantErr: true},
		{name: "positional arg", args: []string{"online"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotOnline, err := parseDevicesArgs(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseDevicesArgs(%v) returned nil error, want error", tc.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseDevicesArgs(%v) returned error: %v", tc.args, err)
			}
			if gotOnline != tc.wantOnline {
				t.Fatalf("parseDevicesArgs(%v) online = %v, want %v", tc.args, gotOnline, tc.wantOnline)
			}
		})
	}
}

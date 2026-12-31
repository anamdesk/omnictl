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

func TestParseBlockArgs(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantTarget string
		wantForce  bool
		wantErr    bool
	}{
		{name: "target", args: []string{"192.168.18.65"}, wantTarget: "192.168.18.65"},
		{name: "target with yes", args: []string{"192.168.18.65", "--yes"}, wantTarget: "192.168.18.65", wantForce: true},
		{name: "yes before target", args: []string{"--yes", "aa:bb:cc:dd:ee:ff"}, wantTarget: "aa:bb:cc:dd:ee:ff", wantForce: true},
		{name: "missing target", args: nil, wantErr: true},
		{name: "unknown flag", args: []string{"--force", "target"}, wantErr: true},
		{name: "extra target", args: []string{"a", "b"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			target, force, err := parseBlockArgs(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseBlockArgs(%v) returned nil error, want error", tc.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseBlockArgs(%v) returned error: %v", tc.args, err)
			}
			if target != tc.wantTarget || force != tc.wantForce {
				t.Fatalf("parseBlockArgs(%v) = %q, %v; want %q, %v", tc.args, target, force, tc.wantTarget, tc.wantForce)
			}
		})
	}
}

func TestParseTargetArg(t *testing.T) {
	if _, err := parseTargetArg("unblock", []string{"192.168.18.65"}); err != nil {
		t.Fatalf("parseTargetArg returned error: %v", err)
	}
	for _, args := range [][]string{nil, []string{"--yes"}, []string{"a", "b"}} {
		if _, err := parseTargetArg("unblock", args); err == nil {
			t.Fatalf("parseTargetArg(%v) returned nil error, want error", args)
		}
	}
}

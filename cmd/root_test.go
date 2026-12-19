package cmd

import (
	"bytes"
	"testing"

	helper "github.com/home-assistant/cli/client"
)

func TestDefaultEndpoint(t *testing.T) {
	tests := []struct {
		name   string
		socket string
		want   string
	}{
		{"socket unset", "", "supervisor"},
		{"socket set", "/run/supervisor/api/supervisor.sock", "unix:///run/supervisor/api/supervisor.sock"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SUPERVISOR_SOCKET", tt.socket)
			if got := defaultEndpoint(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVersionFlag(t *testing.T) {
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"--version"})
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetArgs(nil)
	})

	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), rootCmd.Name()+" version "+helper.CLIVersion()+"\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

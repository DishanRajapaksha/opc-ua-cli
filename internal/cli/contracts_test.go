package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/DishanRajapaksha/industrial-cli-kit/contracttest"
	"github.com/DishanRajapaksha/industrial-cli-kit/exitcode"
	"github.com/DishanRajapaksha/opc-ua-cli/internal/config"
	"github.com/DishanRajapaksha/opc-ua-cli/internal/output"
	"github.com/DishanRajapaksha/opc-ua-cli/internal/uaclient"
)

func runContractCLI(args ...string) contracttest.Result {
	var out, errOut bytes.Buffer
	code := NewApp(&out, &errOut).Run(args)
	return contracttest.Result{Code: code, Stdout: out.String(), Stderr: errOut.String()}
}

func writeContractConfig(t *testing.T) string {
	t.Helper()
	contents, err := config.StarterConfigYAML()
	if err != nil {
		t.Fatalf("render starter config: %v", err)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatalf("write contract config: %v", err)
	}
	return path
}

func TestSharedGlobalFlagContract(t *testing.T) {
	configPath := writeContractConfig(t)
	contracttest.GlobalFlagPositioning(t, runContractCLI, contracttest.GlobalFlagOptions{
		Success: []string{"validate-config", "--config", configPath},
		Probes:  []contracttest.GlobalFlagProbe{{Name: "config", Value: configPath}, {Name: "verbose"}},
	})
	contracttest.RejectsUnsupportedGlobalFlag(t, runContractCLI)
}

func TestSharedSnapshotFormatContract(t *testing.T) {
	configPath := writeContractConfig(t)
	// status validates the format before contacting the configured loopback
	// endpoint, which refuses offline.
	contracttest.Formats(t, runContractCLI, contracttest.FormatOptions{
		Command:      []string{"status", "--config", configPath},
		Kind:         contracttest.SnapshotFormats,
		AcceptedCode: int(exitcode.Connection),
	})
}

func TestSharedStreamFormatContract(t *testing.T) {
	configPath := writeContractConfig(t)
	contracttest.Formats(t, runContractCLI, contracttest.FormatOptions{
		Command:      []string{"watch", "--config", configPath, "--node", "i=2258", "--duration", "1s"},
		Kind:         contracttest.StreamFormats,
		AcceptedCode: int(exitcode.Connection),
	})
}

func TestSharedOutputSeparation(t *testing.T) {
	contracttest.OutputSeparation(t, runContractCLI, []string{"completions", "bash"})
	contracttest.ErrorSeparation(t, runContractCLI, []string{"definitely-not-a-command"}, exitcode.Config)
}

func TestSharedUsageExitCodeContract(t *testing.T) {
	contracttest.ExitCodes(t, runContractCLI, contracttest.UsageExitCodeScenarios())
}

func TestSharedMutatingSafetyContract(t *testing.T) {
	configPath := writeContractConfig(t)
	args := []string{"write", "--config", configPath, "--node", "i=2258", "--type", "string", "--value", "x"}
	run := func(extra ...string) contracttest.Result {
		return runContractCLI(append(append([]string{}, args...), extra...)...)
	}
	dryRun := run()
	if dryRun.Code != int(exitcode.Success) || dryRun.Stderr != "" {
		t.Fatalf("default write = %+v, want dry-run success without diagnostics", dryRun)
	}
	explicit := run("--dry-run")
	if explicit.Code != int(exitcode.Success) {
		t.Fatalf("explicit --dry-run exit = %d, want 0; stderr=%s", explicit.Code, explicit.Stderr)
	}
	conflict := run("--yes", "--dry-run")
	if conflict.Code != int(exitcode.Config) {
		t.Fatalf("--yes --dry-run exit = %d, want 2; stderr=%s", conflict.Code, conflict.Stderr)
	}
	authorized := run("--yes")
	if authorized.Code != int(exitcode.Connection) {
		t.Fatalf("--yes exit = %d, want %d (offline connect); stderr=%s", authorized.Code, int(exitcode.Connection), authorized.Stderr)
	}
}

func TestSnapshotFormatContract(t *testing.T) {
	for _, format := range []string{"table", "text", "json", "csv"} {
		if err := validateSnapshotFormat(format); err != nil {
			t.Fatalf("snapshot format %q rejected: %v", format, err)
		}
	}
	if err := validateSnapshotFormat("jsonl"); err == nil {
		t.Fatal("snapshot commands must reject jsonl")
	}
}

func TestStreamFormatContract(t *testing.T) {
	for _, format := range []string{"text", "jsonl", "csv"} {
		if err := validateStreamFormat(format); err != nil {
			t.Fatalf("stream format %q rejected: %v", format, err)
		}
	}
	for _, format := range []string{"table", "json"} {
		if err := validateStreamFormat(format); err == nil {
			t.Fatalf("stream format %q must be rejected", format)
		}
	}
}

func TestSharedExitCodeContract(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{uaclient.ErrConnection, 3},
		{uaclient.ErrBadStatusCode, 4},
		{uaclient.ErrAuthSecurity, 5},
		{uaclient.ErrNodeNotFound, 6},
		{uaclient.ErrWriteRejected, 7},
		{context.DeadlineExceeded, 8},
		{output.ErrOutput, 9},
	}
	for _, tc := range cases {
		if got := mapExitCode(tc.err); got != tc.want {
			t.Fatalf("mapExitCode(%v) = %d, want %d", tc.err, got, tc.want)
		}
	}
}

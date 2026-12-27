package udev

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
)

// TestGeneratePrintsTheRules proves the `generate` row writes the rule content to the command's
// standard output (D-PROTO-10): a plugin never writes the process's own stdout.
func TestGeneratePrintsTheRules(t *testing.T) {
	var out, errOut bytes.Buffer
	err := runUdev(context.Background(), sdk.Command{Stdout: &out, Stderr: &errOut}, udevArgs{Generate: &struct{}{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`SUBSYSTEM=="drm", KERNEL=="card[0-9]*", GROUP="render", MODE="0660"`,
		`SUBSYSTEM=="kfd", KERNEL=="kfd", GROUP="render", MODE="0660"`,
		`SUBSYSTEM=="vfio", GROUP="kvm", MODE="0660"`,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("generate wrote no %q:\n%s", want, out.String())
		}
	}
	if errOut.Len() != 0 {
		t.Errorf("generate wrote to standard error: %s", errOut.String())
	}
}

// TestStatusReportsDevicesGroupsAndRules proves the `status` row reports the three sections on the
// command's standard output, on a host with no GPU device (D-PROTO-10).
func TestStatusReportsDevicesGroupsAndRules(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := runUdev(context.Background(), sdk.Command{Stdout: &out, Stderr: &errOut}, udevArgs{Status: &struct{}{}}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"GPU Devices:", "User Groups:", "Udev Rules:"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("status wrote no %q:\n%s", want, out.String())
		}
	}
}

// TestOneRowIsNeeded proves the run row refuses a config that names none of its rows or two (D-CLI-8).
func TestOneRowIsNeeded(t *testing.T) {
	for name, a := range map[string]udevArgs{
		"none":            {},
		"generate+status": {Generate: &struct{}{}, Status: &struct{}{}},
	} {
		if err := runUdev(context.Background(), sdk.Command{Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}, a); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestInstallWritesTheRulesAndReloadsUdev proves the `install` row dispatches to its handler
// (D-CLI-8): it writes the rule file with `sudo tee` and reloads udev. The command runner is
// replaced, so `sudo` is not invoked.
func TestInstallWritesTheRulesAndReloadsUdev(t *testing.T) {
	ruleFile := filepath.Join(t.TempDir(), "99-charly-container-access.rules")
	prevFile, prevRun := udevRuleFile, runCommand
	udevRuleFile = ruleFile
	var ran [][]string
	runCommand = func(name string, args ...string) *exec.Cmd {
		ran = append(ran, append([]string{name}, args...))
		return exec.Command("true")
	}
	t.Cleanup(func() { udevRuleFile, runCommand = prevFile, prevRun })

	var out, errOut bytes.Buffer
	if err := runUdev(context.Background(), sdk.Command{Stdout: &out, Stderr: &errOut}, udevArgs{Install: &struct{}{}}); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"sudo", "tee", ruleFile},
		{"sudo", "udevadm", "control", "--reload-rules"},
		{"sudo", "udevadm", "trigger", "--subsystem-match=drm"},
		{"sudo", "udevadm", "trigger", "--subsystem-match=kfd"},
	}
	if !reflect.DeepEqual(ran, want) {
		t.Errorf("install ran %v, want %v", ran, want)
	}
}

// TestRemoveDeletesTheRulesAndReloadsUdev proves the `remove` row dispatches to its handler
// (D-CLI-8): it deletes the rule file with `sudo rm` and reloads udev. The command runner is
// replaced, so `sudo` is not invoked.
func TestRemoveDeletesTheRulesAndReloadsUdev(t *testing.T) {
	ruleFile := filepath.Join(t.TempDir(), "99-charly-container-access.rules")
	if err := os.WriteFile(ruleFile, []byte(udevRuleContent), 0o644); err != nil {
		t.Fatal(err)
	}
	prevFile, prevRun := udevRuleFile, runCommand
	udevRuleFile = ruleFile
	var ran [][]string
	runCommand = func(name string, args ...string) *exec.Cmd {
		ran = append(ran, append([]string{name}, args...))
		return exec.Command("true")
	}
	t.Cleanup(func() { udevRuleFile, runCommand = prevFile, prevRun })

	var out, errOut bytes.Buffer
	if err := runUdev(context.Background(), sdk.Command{Stdout: &out, Stderr: &errOut}, udevArgs{Remove: &struct{}{}}); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"sudo", "rm", "-f", ruleFile},
		{"sudo", "udevadm", "control", "--reload-rules"},
		{"sudo", "udevadm", "trigger", "--subsystem-match=drm"},
		{"sudo", "udevadm", "trigger", "--subsystem-match=kfd"},
	}
	if !reflect.DeepEqual(ran, want) {
		t.Errorf("remove ran %v, want %v", ran, want)
	}
}

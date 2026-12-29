package notifier

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/vitorhugo-java/organizerv2/internal/config"
)

func TestPopupChildCommandUsesSameExecutableAndPreservesArguments(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "Organizer working 日本語", "organizer.exe")
	popupArgs := []string{"--file", filepath.Join(t.TempDir(), "Downloads", "日本語 file.zip"), "--choices", `[{"id":"current","name":"Downloads"}]`}
	cmd := popupChildCommand(executable, popupArgs)
	want := append([]string{executable, "--internal-popup"}, popupArgs...)
	if !reflect.DeepEqual(cmd.Args, want) {
		t.Fatalf("child argv = %#v, want %#v", cmd.Args, want)
	}
}

func TestPopupMissingExecutableFallsBackWithoutSidecarLookup(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "organizer.exe")
	launcher := newCustomPopupLauncher(executable, &windowsNotificationActionHandler{})
	err := launcher.Show(notificationEvent{CurrentPath: filepath.Join(t.TempDir(), "test.txt")}, config.Default().Notifications, nil)
	if err == nil || !strings.Contains(err.Error(), "cannot start custom popup") || strings.Contains(err.Error(), "not installed") {
		t.Fatalf("expected self-spawn failure (not sidecar lookup) for native fallback: %v", err)
	}
	if len(launcher.slots) != 0 {
		t.Fatal("capacity token leaked after failed popup")
	}
}

func TestPopupClosedRejectsNewSessions(t *testing.T) {
	launcher := newCustomPopupLauncher(filepath.Join(t.TempDir(), "organizer"), &windowsNotificationActionHandler{})
	launcher.Close()
	if err := launcher.Show(notificationEvent{}, config.Default().Notifications, nil); err == nil || !strings.Contains(err.Error(), "closing") {
		t.Fatalf("closed launcher accepted event: %v", err)
	}
}

func TestPopupCapacityFallsBackWithoutBlocking(t *testing.T) {
	launcher := newCustomPopupLauncher(filepath.Join(t.TempDir(), "organizer"), &windowsNotificationActionHandler{})
	for i := 0; i < cap(launcher.slots); i++ {
		launcher.slots <- struct{}{}
	}
	if err := launcher.Show(notificationEvent{}, config.Default().Notifications, nil); err == nil || !strings.Contains(err.Error(), "capacity") {
		t.Fatalf("expected capacity fallback: %v", err)
	}
}

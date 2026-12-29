//go:build windows

package notifier

import (
	"github.com/vitorhugo-java/organizerv2/internal/config"
	"path/filepath"
	"strings"
	"testing"
)

func TestCustomPopupMissingExecutable(t *testing.T) {
	l := newCustomPopupLauncher(filepath.Join(t.TempDir(), "organizer.exe"), &windowsNotificationActionHandler{})
	err := l.Show(notificationEvent{CurrentPath: filepath.Join(t.TempDir(), "file.txt")}, config.Default().Notifications, nil)
	if err == nil || !strings.Contains(err.Error(), "cannot start custom popup") || strings.Contains(err.Error(), "not installed") {
		t.Fatalf("expected self-spawn failure for native fallback: %v", err)
	}
}

package platform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"

	"github.com/gastonlarap-a11y/coraflow/backend/platform"
)

// The app under its old name holds Wails' single-instance mutex while it runs (BOOT-033).
func TestTheAppUnderItsOldNameIsSeenByItsMutex(t *testing.T) {
	assert.False(t, platform.LegacyRunning(), "no mutex: nothing runs")

	name, err := windows.UTF16PtrFromString("wails-app-" + platform.LegacyUniqueID + "-sim")
	require.NoError(t, err)
	handle, err := windows.CreateMutex(nil, false, name)
	require.NoError(t, err)
	assert.True(t, platform.LegacyRunning(), "held, as a running app holds it")

	require.NoError(t, windows.CloseHandle(handle))
	assert.False(t, platform.LegacyRunning(), "gone with the process that held it")
}

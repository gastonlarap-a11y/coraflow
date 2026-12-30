package platform

import "golang.org/x/sys/windows"

// legacyMutexName is the mutex Wails creates for the single-instance id of the app before 4.0.0 and
// holds for the life of the process (v3.1.0, single_instance_windows.go).
const legacyMutexName = "wails-app-" + LegacyUniqueID + "-sim"

// LegacyRunning reports whether the app under its name before 4.0.0 is running.
//
// The mutex exists while a process holds it and is gone when the last one ends, so opening it is the
// question itself. Not being able to open it says nothing is running, as on macOS.
func LegacyRunning() bool {
	name, err := windows.UTF16PtrFromString(legacyMutexName)
	if err != nil {
		return false
	}
	handle, err := windows.OpenMutex(windows.SYNCHRONIZE, false, name)
	if err != nil {
		return false
	}
	_ = windows.CloseHandle(handle) // only opened to see that it is there
	return true
}

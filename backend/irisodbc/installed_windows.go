package irisodbc

import (
	"errors"
	"fmt"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// driversKey lists the ODBC drivers registered for 64-bit programs, one value per driver.
const driversKey = `SOFTWARE\ODBC\ODBCINST.INI\ODBC Drivers`

// installedLibraries answers Windows' driver manager and InterSystems' registered driver. Read on
// every connection, so a driver installed while CoraFlow runs is found without a restart.
var installedLibraries = func() (Libraries, error) {
	names, err := registeredDrivers()
	if err != nil {
		return Libraries{}, err
	}
	driver := pickDriver(names)
	if driver == "" {
		return Libraries{}, ErrDriverMissing
	}
	// By its full path: a bare name is also looked for beside the program and in the working folder.
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return Libraries{}, fmt.Errorf("find the Windows system folder: %w", err)
	}
	return Libraries{Manager: filepath.Join(system, "odbc32.dll"), Driver: driver}, nil
}

func registeredDrivers() ([]string, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, driversKey, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(err, registry.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the registered ODBC drivers: %w", err)
	}
	defer func() { _ = key.Close() }()
	names, err := key.ReadValueNames(0)
	if err != nil {
		return nil, fmt.Errorf("read the registered ODBC drivers: %w", err)
	}
	return names, nil
}

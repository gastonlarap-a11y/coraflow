//go:build !windows

package irisodbc

// installedLibraries is nil where the kit is what connections go through.
var installedLibraries func() (Libraries, error)

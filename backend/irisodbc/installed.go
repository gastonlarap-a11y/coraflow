package irisodbc

import "strings"

// registeredPrefix is what InterSystems' installer calls every IRIS driver it registers; what
// follows it names the ODBC version (`InterSystems IRIS ODBC35`).
const registeredPrefix = "InterSystems IRIS"

// pickDriver chooses among the ODBC drivers registered on the machine: InterSystems' for IRIS, the
// last by name when there are several, which is the newest ODBC version. "" when there is none.
func pickDriver(names []string) string {
	picked := ""
	for _, name := range names {
		if strings.HasPrefix(name, registeredPrefix) && name > picked {
			picked = name
		}
	}
	return picked
}

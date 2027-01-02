// Package version holds the build's version.
package version

import (
	"cmp"
	"os"
)

// Command is the subcommand that prints Build and ends.
const Command = "version"

// Build is the release this program is, "dev" where nothing says it: an image is built and tested before it has a
// number, and gets it in the variable BUILD_VERSION when it is published.
var Build = take("BUILD_VERSION")

// take reads the variable and removes it, so that no agent or shell marotte starts inherits it: a program built and run
// there can read the same name and would call itself marotte's version.
func take(name string) string {
	v := cmp.Or(os.Getenv(name), "dev")
	_ = os.Unsetenv(name)
	return v
}

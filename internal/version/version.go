// Package version reports the build's version stamp.
package version

// These are set at link time by the release build.
var (
	version  = "dev"
	revision = ""
)

// String returns the version, with the revision appended when one is known.
func String() string {
	if revision == "" {
		return version
	}
	return version + " (" + revision + ")"
}

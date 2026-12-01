package buildmeta

// unknown is the default for metadata the build did not inject.
const unknown = "unknown"

// Injected via -ldflags "-X github.com/asphaltbuffet/elf/internal/buildmeta.<Var>=...".
// The linker silently ignores an -X for a symbol that does not exist, so a
// typo in the path reverts the binary to these defaults with no build error
// (see ADR-0013). CI asserts the commit reaches `elf --version`.
var (
	// Version is the release version (e.g. "0.6.3"); "dev" when not injected.
	Version = "dev"

	// GitCommit is the short commit hash; "unknown" when not injected.
	GitCommit = unknown

	// BuildDate is the build (or commit) timestamp, RFC 3339 UTC; "unknown"
	// when not injected.
	BuildDate = unknown
)

// Commit returns GitCommit, or "" when it was not injected, so callers that
// render a commit suffix (fang's --version) omit it instead of showing
// "(unknown)".
func Commit() string {
	if GitCommit == unknown {
		return ""
	}

	return GitCommit
}

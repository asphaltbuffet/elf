package buildmeta

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommit(t *testing.T) {
	tests := []struct {
		name      string
		gitCommit string
		want      string
	}{
		// fang appends " (<commit[:7]>)" when len(commit) >= 7, and "unknown"
		// is exactly 7 chars: an un-injected build must yield "" so --version
		// prints "dev", not "dev (unknown)".
		{name: "not injected", gitCommit: unknown, want: ""},
		{name: "empty", gitCommit: "", want: ""},
		{name: "injected short sha", gitCommit: "abc1234", want: "abc1234"},
		{name: "injected long sha", gitCommit: "abc1234def5678", want: "abc1234def5678"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := GitCommit
			t.Cleanup(func() { GitCommit = orig })

			GitCommit = tt.gitCommit

			assert.Equal(t, tt.want, Commit())
		})
	}
}

func TestDefaults(t *testing.T) {
	assert.Equal(t, "dev", Version)
	assert.Equal(t, unknown, GitCommit)
	assert.Equal(t, unknown, BuildDate)
}

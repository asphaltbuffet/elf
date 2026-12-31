package download

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/elf/pkg/config"
)

func TestGetDownloadCmd(t *testing.T) {
	t.Cleanup(func() { downloadCmd = nil })

	t.Run("new command", func(t *testing.T) {
		assert.NotNil(t, GetDownloadCmd())
	})

	t.Run("existing command", func(t *testing.T) {
		cmd := GetDownloadCmd()
		assert.Equal(t, cmd, GetDownloadCmd())
	})
}

// Test_runDownloadCmd covers the cmd-level concerns: flag/arg parsing and config
// construction. The download operation itself (fetch + scaffold) is exercised in
// pkg/app (App.Add) and pkg/exercise (Adder); see ADR-0005.
func Test_runDownloadCmd(t *testing.T) {
	origMakeConfig := makeConfig

	t.Cleanup(func() {
		downloadCmd = nil
		language = ""
		forceInput = false
		makeConfig = origMakeConfig
	})

	t.Run("config error", func(t *testing.T) {
		makeConfig = func(_ string) (config.Config, error) {
			return config.Config{}, errors.New("bad config")
		}

		cmd := GetDownloadCmd()
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})

		err := runDownloadCmd(cmd, []string{"https://adventofcode.com/2023/day/1"})
		assert.ErrorContains(t, err, "bad config")
	})
}

func Test_downloadAcceptsTwoArgs(t *testing.T) {
	origMakeConfig := makeConfig
	t.Cleanup(func() {
		downloadCmd = nil
		language = ""
		forceInput = false
		makeConfig = origMakeConfig
	})

	makeConfig = func(_ string) (config.Config, error) {
		return config.Config{}, errors.New("stub config error")
	}

	cmd := GetDownloadCmd()
	cmd.SetArgs([]string{"2015", "1"})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})

	err := cmd.Execute()
	// Two args are now accepted by Args, so we reach RunE and hit the stubbed
	// config error — NOT a cobra "accepts 1 arg(s)" argument-count error.
	require.Error(t, err)
	assert.Contains(t, err.Error(), "stub config error")
}

func TestDownloadValidatesBeforeConfig(t *testing.T) {
	orig, lang, force := makeConfig, language, forceInput
	t.Cleanup(func() {
		downloadCmd = nil
		makeConfig, language, forceInput = orig, lang, force
	})

	makeConfig = func(string) (config.Config, error) { return config.Config{}, errStub }

	cmd := GetDownloadCmd()
	cmd.SetErr(&bytes.Buffer{})

	for _, args := range [][]string{{"2025", "13"}, {"https://adventofcode.com/2025/day/13"}} {
		require.ErrorContains(t, runDownloadCmd(cmd, args), "out of range for 2025 (1–12)")
	}
	for _, args := range [][]string{{"2024", "25"}, {"https://adventofcode.com/2025/day/12"}} {
		require.ErrorIs(t, runDownloadCmd(cmd, args), errStub)
	}
}

var errStub = errors.New("stub")

func TestDownload_PrintsDeprecationNotice(t *testing.T) {
	cmd := GetDownloadCmd()
	var errBuf bytes.Buffer
	cmd.SetErr(&errBuf)

	// stub makeConfig so we do not touch the real filesystem/network; restore after.
	orig := makeConfig
	t.Cleanup(func() { makeConfig = orig })
	makeConfig = func(string) (config.Config, error) { return config.Config{}, errStub }

	_ = runDownloadCmd(cmd, []string{"https://adventofcode.com/2015/day/1"})

	assert.Contains(t, errBuf.String(), `use "elf add aoc" instead`)
}

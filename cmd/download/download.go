// Package download is the download subcommand.
package download

import (
	"fmt"

	"github.com/spf13/cobra"

	appPkg "github.com/asphaltbuffet/elf/pkg/app"
	"github.com/asphaltbuffet/elf/pkg/config"
	"github.com/asphaltbuffet/elf/pkg/exercise"
)

var (
	downloadCmd *cobra.Command
	language    string
	forceInput  bool

	// makeConfig is the sanctioned config seam tests stub to avoid touching the real
	// filesystem/env; the domain operation itself is exercised in pkg/app (see ADR-0005).
	makeConfig = func(cf string) (config.Config, error) {
		return config.NewConfig(config.WithFile(cf))
	}
)

const maxDownload = 2 // <url> or <year> <day>

const exampleDownloadText = `elf download https://adventofcode.com/2015/day/1 --lang=go
elf download 2015 1 --lang=go
elf download 2015 1 --force-input`

// GetDownloadCmd returns the cobra command for downloading a challenge from a URL.
func GetDownloadCmd() *cobra.Command {
	if downloadCmd == nil {
		downloadCmd = &cobra.Command{
			Use:        "download (<url> | <year> <day>)",
			Aliases:    []string{"d"},
			Example:    exampleDownloadText,
			Args:       cobra.RangeArgs(1, maxDownload),
			Short:      "download challenge info from url",
			Deprecated: `use "elf add aoc" instead`,
			RunE:       runDownloadCmd,
		}

		downloadCmd.Flags().StringVarP(&language, "lang", "l", "", "solution language")
		downloadCmd.Flags().BoolVarP(&forceInput, "force-input", "I", false, "overwrite existing input file")

		downloadCmd.Flags().StringP("config-file", "c", "", "configuration file")
	}

	return downloadCmd
}

func runDownloadCmd(cmd *cobra.Command, args []string) error {
	_, _ = fmt.Fprintln(cmd.ErrOrStderr(), `download is deprecated; use "elf add aoc" instead`)

	target, err := exercise.ResolveAoCTarget(args)
	if err != nil {
		return err
	}

	cf, _ := cmd.Flags().GetString("config-file")

	cfg, err := makeConfig(cf)
	if err != nil {
		return err
	}

	if err = appPkg.RegisterRunners(cfg); err != nil {
		return err
	}

	forced := &exercise.Overwrites{
		Input: forceInput,
	}

	report, path, err := appPkg.New(cfg).Add(target, language, forced)
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	_, _ = fmt.Fprintln(out, path)
	exercise.RenderReport(out, report)

	return nil
}

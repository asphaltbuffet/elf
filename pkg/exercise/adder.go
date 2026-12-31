package exercise

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/lmittmann/tint"
	"github.com/spf13/afero"
	"golang.org/x/net/html"

	"github.com/asphaltbuffet/elf/internal/utilities"
	"github.com/asphaltbuffet/elf/pkg/config"
)

const (
	// dirPerm is the permission mode for directories (rwxr-x---).
	dirPerm = 0o750
)

// Sentinel errors for Adder construction and HTTP operations.
var (
	ErrNotConfigured   = errors.New("not configured")
	ErrHTTPRequest     = errors.New("http request")
	ErrHTTPResponse    = errors.New("http response")
	ErrEmptyInput      = errors.New("empty puzzle input")
	ErrInvalidURL      = errors.New("invalid URL")
	ErrInvalidLanguage = errors.New("invalid language")
)

// Adder coordinates fetching a challenge from the AoC website and laying it out on disk. It
// assembles a finished Exercise value (via the page fetcher or an existing info.json) and hands it
// to the scaffold to write — it never builds an Exercise up in place.
type Adder struct {
	exerciseBaseDir string
	cfgDir          string
	language        string
	url             string
	skipImpl        bool
	appFs           afero.Fs
	logger          *slog.Logger

	fetcher  *pageFetcher
	scaffold *exerciseScaffold

	// path is the resolved exercise directory, set once Add assembles or loads the Exercise.
	path string

	// report is the per-file scaffold outcome, set once Add lays the Exercise out on disk.
	report Report
}

// Overwrites controls which existing exercise files are overwritten during download.
type Overwrites struct {
	Input bool
}

// NewAdder creates an Adder, applies options, and validates the configuration.
func NewAdder(cfg config.Config, options ...func(*Adder)) (*Adder, error) {
	fetcher, err := newPageFetcher(cfg.GetToken(), cfg.GetCacheDir(), cfg.GetFs(), cfg.GetLogger())
	if err != nil {
		return nil, err
	}

	d := &Adder{
		language:        cfg.GetLanguage(),
		cfgDir:          cfg.GetConfigDir(),
		exerciseBaseDir: cfg.GetBaseDir(),
		appFs:           cfg.GetFs(),
		logger:          cfg.GetLogger(),
		fetcher:         fetcher,
		scaffold: &exerciseScaffold{
			fs:            cfg.GetFs(),
			inputFileName: cfg.GetInputFilename(),
			logger:        cfg.GetLogger(),
		},
	}

	for _, option := range options {
		option(d)
	}

	if err = d.validate(); err != nil {
		return nil, err
	}

	return d, nil
}

// WithLanguage sets the language for the exercise implementation.
// This will override any language set in the configuration.
func WithLanguage(lang string) func(*Adder) {
	return func(d *Adder) {
		if lang != "" {
			// expect to check for valid language later
			d.language = lang
		}
	}
}

// WithURL sets the exercise URL to download.
func WithURL(url string) func(*Adder) {
	return func(d *Adder) {
		d.url = url
	}
}

// WithOverwrites sets the files that can be overwritten if already in place.
func WithOverwrites(o *Overwrites) func(*Adder) {
	return func(d *Adder) {
		if o == nil {
			d.scaffold.overwrites = &Overwrites{}
		} else {
			d.scaffold.overwrites = o
		}
	}
}

// WithSkipImpl sets the Adder to skip creating implementation files and structure.
func WithSkipImpl(skip bool) func(*Adder) {
	return func(d *Adder) {
		d.skipImpl = skip
	}
}

func (d *Adder) validate() error {
	var err []error

	if d.appFs == nil {
		err = append(err, fmt.Errorf("filesystem: %w", ErrNotConfigured))
	}

	if !d.skipImpl && d.language == "" {
		err = append(err, fmt.Errorf("implementation language: %w", ErrNotConfigured))
	}

	if d.cfgDir == "" {
		err = append(err, fmt.Errorf("user config directory: %w", ErrNotConfigured))
	}

	if d.exerciseBaseDir == "" {
		err = append(err, fmt.Errorf("advent solution root: %w", ErrNotConfigured))
	} else if d.appFs != nil {
		if _, statErr := d.appFs.Stat(d.exerciseBaseDir); err != nil {
			err = append(err, statErr)
		}
	}

	return errors.Join(err...)
}

// Add makes the exercise exist in the workspace: it fetches challenge metadata, puzzle input, and
// implementation templates from the AoC website (on a cache miss) and lays them out on disk.
func (d *Adder) Add() error {
	year, day, err := ParseURL(d.url)
	if err != nil {
		return err
	}

	var ex *Exercise

	if exPath, ok := d.getExercisePath(year, day); ok {
		ex = &Exercise{Path: exPath, Language: d.language}
		if err = ex.loadInfo(d.appFs, d.logger); err == nil {
			// loadInfo populates metadata from info.json but not the puzzle input; fetch it so the
			// scaffold writes real input instead of an empty input.txt.
			var input []byte
			if input, err = d.fetcher.fetchInput(year, day); err == nil {
				ex.Data.InputData = string(input)
			}
		}
	} else {
		ex, err = d.assemble(year, day)
	}
	if err != nil {
		d.logger.Error("loading exercise", tint.Err(err))
		return err
	}

	d.path = ex.Path

	// the exercise is fully assembled; lay it out on disk
	report, err := d.scaffold.write(ex)
	if err != nil {
		d.logger.Error("add missing files", slog.Int("year", year), slog.Int("day", day), tint.Err(err))
		return err
	}
	d.report = report

	d.logger.Debug("exercise added", slog.String("dir", ex.Path))

	return nil
}

// assemble fetches the puzzle page and input and returns a finished Exercise value. It never
// mutates the Adder — the result is a fresh value ready for the scaffold. Construction is delegated
// to newExerciseFromSource; assemble only does the fetching and title extraction.
func (d *Adder) assemble(year, day int) (*Exercise, error) {
	logger := d.logger.With(slog.Int("year", year), slog.Int("day", day), slog.String("fn", "assemble"))
	logger.Debug("loading exercise")

	page, err := d.fetcher.fetchPage(year, day)
	if err != nil {
		logger.Debug("getting page data", slog.String("url", d.url), tint.Err(err))
		return nil, fmt.Errorf("get page data %d-%02d: %w", year, day, err)
	}

	title, err := extractTitle(page)
	if err != nil {
		logger.Debug("extracting title", slog.Int("page-size", len(page)), tint.Err(err))
		return nil, fmt.Errorf("extract %d-%02d title: %w", year, day, err)
	}

	input, err := d.fetcher.fetchInput(year, day)
	if err != nil {
		return nil, fmt.Errorf("loading input: %w", err)
	}

	ex := newExerciseFromSource(exerciseSource{
		baseDir:       d.exerciseBaseDir,
		language:      d.language,
		url:           d.url,
		title:         title,
		input:         string(input),
		inputFileName: d.scaffold.inputFileName,
		year:          year,
		day:           day,
	})

	logger.Debug("loaded exercise", slog.Any("exercise", ex.LogValue()))

	return ex, nil
}

func (d *Adder) getExercisePath(year, day int) (string, bool) {
	logger := d.logger.With(slog.Int("year", year), slog.Int("day", day), slog.String("fn", "getExercisePath"))

	var exPath string
	dayPrefix := fmt.Sprintf("%02d-", day)

	logger.Debug("searching for exercise dir", slog.String("root", d.exerciseBaseDir), slog.String("prefix", dayPrefix))

	_ = afero.Walk(d.appFs, d.exerciseBaseDir, func(path string, info fs.FileInfo, err error) error {
		switch {
		case err != nil:
			return nil //nolint:nilerr // errors are used to abort walking

		case !info.IsDir():
			logger.Debug("skipping non-directory", slog.String("path", path))
			fallthrough
		case path == d.exerciseBaseDir:
			return nil

		case strings.HasPrefix(info.Name(), dayPrefix):
			logger.Debug("found exercise directory", slog.String("path", path))
			exPath = path

			// we found the directory we're looking for, stop walking
			return filepath.SkipAll

		case info.Name() == strconv.Itoa(year):
			logger.Debug("found year directory", slog.String("path", path))
			return nil

		default:
			logger.Debug("skipping non-year directory", slog.String("path", path))
			// we only recurse into the specified year directory until we find the wanted day
			return filepath.SkipDir
		}
	})

	return exPath, exPath != ""
}

// AoCDays returns the number of puzzles in an Advent of Code calendar.
func AoCDays(year int) int {
	const (
		firstShortYear = 2025
		originalDays   = 25
		shortDays      = 12
	)

	if year < firstShortYear {
		return originalDays
	}

	return shortDays
}

func validateAoCDate(year, day int) error {
	const firstYear = 2015

	if year < firstYear {
		return fmt.Errorf("year %d is before Advent of Code started (%d)", year, firstYear)
	}

	if last := AoCDays(year); day < 1 || day > last {
		return fmt.Errorf("day %d is out of range for %d (1–%d)", day, year, last)
	}

	return nil
}

// ResolveAoCTarget validates a puzzle URL or builds one from a year and day.
func ResolveAoCTarget(args []string) (string, error) {
	const yearAndDay = 2

	if len(args) == 1 {
		if _, _, err := ParseURL(args[0]); err != nil {
			return "", err
		}

		return args[0], nil
	}

	if len(args) != yearAndDay {
		return "", fmt.Errorf("expected a URL or <year> <day>, got %d arguments", len(args))
	}

	year, err := strconv.Atoi(args[0])
	if err != nil {
		return "", fmt.Errorf("year %q is not a number", args[0])
	}

	day, err := strconv.Atoi(args[1])
	if err != nil {
		return "", fmt.Errorf("day %q is not a number", args[1])
	}

	if err = validateAoCDate(year, day); err != nil {
		return "", err
	}

	return fmt.Sprintf("https://adventofcode.com/%d/day/%d", year, day), nil
}

// ParseURL extracts the year and day from an Advent of Code puzzle URL.
func ParseURL(url string) (int, int, error) {
	var year, day int

	// regex here is validating year/day are integers, if this changes, add validation below
	re := regexp.MustCompile(`^https?://(www\.)?adventofcode\.com/(?P<year>\d{4})/day/(?P<day>\d{1,2})([/?#]|$)`)

	matches := findNamedMatches(re, url)
	if len(matches) != 2 { //nolint:mnd // we expect 2 matches
		return 0, 0, fmt.Errorf("parse %s: %w", url, ErrInvalidURL)
	}

	// ignore errors; we already validated type via regex
	year, _ = strconv.Atoi(matches["year"])
	day, _ = strconv.Atoi(matches["day"])

	if err := validateAoCDate(year, day); err != nil {
		return 0, 0, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}

	return year, day, nil
}

func findNamedMatches(re *regexp.Regexp, s string) map[string]string {
	match := re.FindStringSubmatch(s)
	if len(match) == 0 {
		return nil
	}

	result := make(map[string]string)

	for i, name := range re.SubexpNames() {
		if i != 0 && name != "" {
			result[name] = match[i]
		}
	}

	return result
}

func extractTitle(page []byte) (string, error) {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return "", err
	}

	extract, err := getH2NodeFromHTML(doc)
	if err != nil {
		return "", fmt.Errorf("extracting title: %w", err)
	}

	rendNode := renderNode(extract)

	re := regexp.MustCompile(`--- Day \d{1,2}: (.*) ---`)

	matches := re.FindStringSubmatch(rendNode)
	if len(matches) != 2 { //nolint:mnd // we expect 2 matches
		return "", fmt.Errorf("%w: no match", ErrInvalidData)
	}

	return matches[1], nil
}

func makeExercisePath(baseDir string, year, day int, title string) string {
	return filepath.Join(
		baseDir,
		strconv.Itoa(year),
		fmt.Sprintf("%02d-%s", day, utilities.ToCamel(title)),
	)
}

// FilePath returns the local filesystem path where the downloaded exercise will be stored.
func (d *Adder) FilePath() string {
	return d.path
}

// Report returns the per-file scaffold outcome from the most recent Add.
// It is nil until Add succeeds.
func (d *Adder) Report() Report {
	return d.report
}

package flamegraph

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Generator generates flamegraph SVGs from perf.data files.
type Generator struct {
	flamegraphDir string
}

// New creates a new Generator.
func New(flamegraphDir string) *Generator {
	return &Generator{flamegraphDir: flamegraphDir}
}

// FindScripts locates the FlameGraph Perl scripts.
func (g *Generator) FindScripts() (stackcollapse string, flamegraph string, err error) {
	searchPaths := []string{
		g.flamegraphDir,
		"/usr/local/FlameGraph",
		"/opt/FlameGraph",
		"/usr/share/FlameGraph",
	}

	// If env var is set, check it first
	if envDir := os.Getenv("C4P_FLAMEGRAPH_DIR"); envDir != "" {
		searchPaths = append([]string{envDir}, searchPaths...)
	}

	for _, dir := range searchPaths {
		if dir == "" {
			continue
		}
		sc := filepath.Join(dir, "stackcollapse-perf.pl")
		fg := filepath.Join(dir, "flamegraph.pl")
		if fileExists(sc) && fileExists(fg) {
			return sc, fg, nil
		}
	}

	return "", "", fmt.Errorf("FlameGraph scripts not found. Install from https://github.com/brendangregg/FlameGraph or set C4P_FLAMEGRAPH_DIR")
}

// GenerateSVG generates a flamegraph SVG from a perf.data file.
func (g *Generator) GenerateSVG(perfDataPath, outputPath string, opts ...Option) error {
	sc, fg, err := g.FindScripts()
	if err != nil {
		return err
	}

	// Build options
	opt := defaultOptions()
	for _, o := range opts {
		o(&opt)
	}

	// perf script | stackcollapse-perf.pl | flamegraph.pl > output.svg
	perfScript := exec.Command("perf", "script", "-i", perfDataPath)
	stackCollapse := exec.Command("perl", sc)
	flamegraphCmd := exec.Command("perl", fg)

	// Add flamegraph options
	if opt.Title != "" {
		flamegraphCmd.Args = append(flamegraphCmd.Args, "--title", opt.Title)
	}
	if opt.Width > 0 {
		flamegraphCmd.Args = append(flamegraphCmd.Args, "--width", fmt.Sprintf("%d", opt.Width))
	}
	if opt.Colors != "" {
		flamegraphCmd.Args = append(flamegraphCmd.Args, "--colors", opt.Colors)
	}
	if opt.MinWidth > 0 {
		flamegraphCmd.Args = append(flamegraphCmd.Args, "--minwidth", fmt.Sprintf("%.1f", opt.MinWidth))
	}
	if opt.CountMode {
		flamegraphCmd.Args = append(flamegraphCmd.Args, "--countmode")
	}

	// Set up pipeline: perfScript -> stackCollapse -> flamegraphCmd -> file
	var errBuf strings.Builder

	// perf -> stackcollapse
	stackCollapse.Stdin, err = perfScript.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	// stackcollapse -> flamegraph
	flamegraphCmd.Stdin, err = stackCollapse.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	// flamegraph -> output file
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	flamegraphCmd.Stdout = outputFile
	flamegraphCmd.Stderr = &errBuf

	// Capture stderr from perf and stackcollapse
	perfScript.Stderr = &errBuf
	stackCollapse.Stderr = &errBuf

	// Start all processes
	if err := flamegraphCmd.Start(); err != nil {
		return fmt.Errorf("failed to start flamegraph.pl: %w", err)
	}
	if err := stackCollapse.Start(); err != nil {
		return fmt.Errorf("failed to start stackcollapse-perf.pl: %w", err)
	}
	if err := perfScript.Start(); err != nil {
		return fmt.Errorf("failed to start perf script: %w", err)
	}

	// Wait in reverse order
	if err := perfScript.Wait(); err != nil {
		return fmt.Errorf("perf script failed: %w\n%s", err, errBuf.String())
	}
	if err := stackCollapse.Wait(); err != nil {
		return fmt.Errorf("stackcollapse-perf.pl failed: %w\n%s", err, errBuf.String())
	}
	if err := flamegraphCmd.Wait(); err != nil {
		return fmt.Errorf("flamegraph.pl failed: %w\n%s", err, errBuf.String())
	}

	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Options for flamegraph generation.
type Options struct {
	Title      string
	Width      int
	Colors     string
	MinWidth   float64
	CountMode  bool
}

type Option func(*Options)

func defaultOptions() Options {
	return Options{
		Width:  1200,
		Colors: "hot",
	}
}

// WithTitle sets the flamegraph title.
func WithTitle(title string) Option {
	return func(o *Options) { o.Title = title }
}

// WithWidth sets the flamegraph width.
func WithWidth(width int) Option {
	return func(o *Options) { o.Width = width }
}

// WithColors sets the color palette.
func WithColors(colors string) Option {
	return func(o *Options) { o.Colors = colors }
}

// WithMinWidth sets the minimum frame width.
func WithMinWidth(mw float64) Option {
	return func(o *Options) { o.MinWidth = mw }
}

// WithCountMode enables count mode.
func WithCountMode() Option {
	return func(o *Options) { o.CountMode = true }
}

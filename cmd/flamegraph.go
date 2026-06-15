package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yunzhimianshi/c4p/pkg/config"
	"github.com/yunzhimianshi/c4p/pkg/flamegraph"
)

var flamegraphCmd = &cobra.Command{
	Use:   "flamegraph",
	Short: "Generate a flamegraph SVG from a perf.data file",
	Long: `Generate an interactive flamegraph SVG from a perf.data file.

Pipeline: perf script -> stackcollapse-perf.pl -> flamegraph.pl -> SVG

Requires FlameGraph scripts (https://github.com/brendangregg/FlameGraph).

Examples:
  c4p flamegraph --input perf.data --output flame.svg
  c4p flamegraph --input perf.data --output f.svg --colors java --title "My Profile"
	`,
	RunE: func(cmd *cobra.Command, args []string) error {
		input, _ := cmd.Flags().GetString("input")
		output, _ := cmd.Flags().GetString("output")
		title, _ := cmd.Flags().GetString("title")
		width, _ := cmd.Flags().GetInt("width")
		colors, _ := cmd.Flags().GetString("colors")

		if input == "" || output == "" {
			return fmt.Errorf("--input and --output are required")
		}

		v := viperFromFlags()
		cfg, err := config.LoadConfig(v)
		if err != nil {
			return err
		}

		fg := flamegraph.New(cfg.FlameGraphDir)

		var opts []flamegraph.Option
		if title != "" {
			opts = append(opts, flamegraph.WithTitle(title))
		}
		if width > 0 {
			opts = append(opts, flamegraph.WithWidth(width))
		}
		if colors != "" {
			opts = append(opts, flamegraph.WithColors(colors))
		}

		if err := fg.GenerateSVG(input, output, opts...); err != nil {
			return fmt.Errorf("flamegraph generation failed: %w", err)
		}

		fmt.Printf("Flamegraph generated: %s\n", output)
		return nil
	},
}

func init() {
	flamegraphCmd.Flags().StringP("input", "i", "", "Input perf.data file (required)")
	flamegraphCmd.Flags().StringP("output", "o", "", "Output SVG file (required)")
	flamegraphCmd.Flags().String("title", "", "Flamegraph title")
	flamegraphCmd.Flags().Int("width", 1200, "Flamegraph width (px)")
	flamegraphCmd.Flags().String("colors", "hot", "Color palette: hot, java, js, perl, etc.")
}

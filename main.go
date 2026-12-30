package main

import (
	"fmt"
	"os"

	"argylelabcoat/plaintext/kanban/db"
	"argylelabcoat/plaintext/kanban/renderers/html"
	"github.com/spf13/cobra"
)

func render(rootpath, outpath string) error {
	board, err := db.LoadBoard(rootpath)
	if err != nil {
		return err
	}
	hr := &html.HtmlRenderer{}
	data, err := hr.RenderBoard(board)
	if err != nil {
		return err
	}
	return os.WriteFile(outpath, data, 0644)
}

func main() {
	var renderCmd = &cobra.Command{
		Use:   "render [path to projects root or project] [path to output html]",
		Short: "Create static HTML board from plaintext project directories",
		Long: `Render a color-coded kanban board. The path may be a single
project directory, or a root whose subdirectories are projects;
cards from all projects are mixed into shared status columns.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return render(args[0], args[1])
		},
	}
	var rootCmd = &cobra.Command{Use: "kanban"}
	rootCmd.AddCommand(renderCmd)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

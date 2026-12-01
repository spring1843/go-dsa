package cmd

import (
	"log"
	"os"

	"github.com/spf13/cobra"

	"github.com/spring1843/go-dsa/.github/cmd/pkg/book"
)

const (
	outputFlag     = "output"
	htmlOutputFlag = "html-output"
	chromeFlag     = "chrome"
	noSandboxFlag  = "no-sandbox"
)

var exportPDFCommand = &cobra.Command{
	Use:   "export-pdf",
	Short: "Exports the entire project as a PDF book",
	Long:  "Renders every README.md and rehearsal as a book and prints it to PDF with headless Chrome or Chromium.",
	Run: func(cmd *cobra.Command, _ []string) {
		dir, err := os.Getwd()
		if err != nil {
			log.Fatalf("Error finding current directory: %s", err)
		}

		noSandbox, err := cmd.Flags().GetBool(noSandboxFlag)
		if err != nil {
			log.Fatalf("Error reading flag: %s", err)
		}

		conf := &book.Config{Dir: dir, Version: cmd.Flag(versionFlag).Value.String()}
		opts := &book.PDFOptions{
			Output:     cmd.Flag(outputFlag).Value.String(),
			HTMLOutput: cmd.Flag(htmlOutputFlag).Value.String(),
			Chrome:     cmd.Flag(chromeFlag).Value.String(),
			NoSandbox:  noSandbox,
		}
		if err := book.ExportPDF(cmd.Context(), conf, opts); err != nil {
			log.Fatalf("Error exporting pdf: %s", err)
		}
		cmd.Printf("Wrote %s\n", opts.Output)
	},
}

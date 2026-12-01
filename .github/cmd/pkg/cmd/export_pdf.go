package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/spring1843/go-dsa/.github/cmd/pkg/book"
)

const (
	outputFlag     = "output"
	htmlOutputFlag = "html-output"
	chromeFlag     = "chrome"
	noSandboxFlag  = "no-sandbox"
	flagTrue       = "true"
)

// newExportPDFCommand returns the command that exports the book as a PDF from the current directory.
func newExportPDFCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "export-pdf",
		Short: "Exports the entire project as a PDF book",
		Long:  "Renders every README.md and rehearsal as a book and prints it to PDF with headless Chrome or Chromium.",
		// Errors here come from Chrome or the files, not from how the command was called.
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			conf := &book.Config{Dir: ".", Version: cmd.Flag(versionFlag).Value.String()}
			opts := &book.PDFOptions{
				Output:     cmd.Flag(outputFlag).Value.String(),
				HTMLOutput: cmd.Flag(htmlOutputFlag).Value.String(),
				Chrome:     cmd.Flag(chromeFlag).Value.String(),
				NoSandbox:  cmd.Flag(noSandboxFlag).Value.String() == flagTrue,
			}
			if err := book.ExportPDF(cmd.Context(), conf, opts); err != nil {
				return fmt.Errorf("error exporting pdf: %w", err)
			}
			cmd.Printf("Wrote %s\n", opts.Output)
			return nil
		},
	}

	command.Flags().String(versionFlag, "", "version of the release")
	command.Flags().String(outputFlag, "bin/go-dsa.pdf", "path of the PDF file to write")
	command.Flags().String(htmlOutputFlag, "", "optional path to also write the HTML that the PDF is printed from")
	command.Flags().String(chromeFlag, "", "path to Chrome or Chromium, found automatically or from CHROME_PATH when empty")
	command.Flags().Bool(noSandboxFlag, false, "run Chrome without its sandbox, which some CI containers require")
	return command
}

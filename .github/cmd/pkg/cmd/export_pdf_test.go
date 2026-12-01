package cmd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spring1843/go-dsa/.github/cmd/pkg/book"
)

func TestExportPDFCommand(t *testing.T) {
	dir := t.TempDir()
	chrome := filepath.Join(dir, "chrome")
	script := "#!/bin/sh\nfor arg; do case \"$arg\" in --print-to-pdf=*) out=\"${arg#--print-to-pdf=}\";; esac; done\necho not a pdf > \"$out\"\n"
	if err := os.WriteFile(chrome, []byte(script), 0o700); err != nil { //nolint:gosec // G306: the fake Chrome must be executable.
		t.Fatal(err)
	}
	output := filepath.Join(dir, "book.pdf")

	tests := []struct {
		args        []string
		printed     string
		expectedErr error
	}{
		{[]string{"--chrome=" + filepath.Join(dir, "missing"), "--output=" + output}, "", book.ErrChromeNotFound},
		{[]string{"--chrome=" + chrome, "--output=" + output, "--no-sandbox", "--version=v1.0.0"}, "Wrote " + output, nil},
	}

	t.Chdir("../../../..")
	for i, test := range tests {
		var out bytes.Buffer
		command := newExportPDFCommand()
		command.SetOut(&out)
		command.SetErr(&out)
		command.SetArgs(test.args)

		err := command.ExecuteContext(context.Background())
		if !errors.Is(err, test.expectedErr) {
			t.Fatalf("Failed test case #%d. Want error %v got %v", i, test.expectedErr, err)
		}
		if !strings.Contains(out.String(), test.printed) {
			t.Fatalf("Failed test case #%d. Want output to contain %q got %q", i, test.printed, out.String())
		}
	}
}

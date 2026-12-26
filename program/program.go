// Package program describes the program yup-nl, which numbers the lines of files.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-nl"
)

const synopsis = `nl [OPTION]... [FILE...]

Write each FILE to standard output, with line numbers added.
With no FILE, or when FILE is -, read standard input.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "nl",
		Summary:  "number lines of files",
		Synopsis: synopsis,
		Build:    cli.Filter(command.Nl),
		Flags: []cli.Flag[command.Settings]{
			cli.Text[command.NlBody](
				"body-numbering",
				"b",
				"use STYLE for numbering body lines (a=all, t=non-empty, n=none)",
			),
			cli.Text[command.NlSep]("number-separator", "s", "add STRING after (possible) line number"),
			cli.Int[command.NlStart]("starting-line-number", "v", "first line number for each section"),
			cli.Int[command.NlIncrement]("line-increment", "i", "line number increment at each line"),
			cli.Int[command.NlWidth]("number-width", "w", "use NUMBER columns for line numbers"),
			cli.Text[command.NlFormat]("number-format", "n", "insert line numbers according to FORMAT (ln, rn, rz)"),
		},
	}
}

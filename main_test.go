package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"s1":  "a 1\nb 2\n",
	}, []clitest.Case{
		{
			Args: []string{"one"}, Stdin: stdin, Stdout: "     1\tb 2\n     2\ta 10\n     3\ta 10\n     4\tC 1\n",
		},
		{
			Args: []string{
				"-ba",
				"-s:",
				"-w2",
				"-v5",
				"-i5",
				"one",
				"-",
			}, Stdin: stdin, Stdout: " 5:b 2\n10:a 10\n15:a 10\n20:C 1\n25:b\n30:a\n",
		},
		{Args: []string{"-nln", "s1"}, Stdin: stdin, Stdout: "1     \ta 1\n2     \tb 2\n"},
		{Args: []string{"-bz", "one"}, Stdin: stdin, Stderr: "unknown body", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }

//go:build mage

package main

import (
	"os"
	"slices"

	"github.com/magefile/mage/sh"
)

var Aliases = map[string]interface{}{
	"cover": Coverage,
}

// So that the output of the commands will go to STDOUT
var _ = os.Setenv("MAGEFILE_VERBOSE", "true")

var ginkgo = sh.RunCmd("ginkgo")
var goCmd = sh.RunCmd("go")

// Run Unit Tests
func Test(verbose *bool, focus *string) error {
	var args []string

	if verbose != nil {
		args = append(args, "-v")
	}

	if focus != nil {
		args = slices.Concat(args, []string{"--focus", *focus})
	}

	args = append(args, "./...")

	return ginkgo(args...)
}

// Run Code Coverage &
// Generates: ./coverage.html
func Coverage() error {
	// Ginkgo coverage
	gArgs := []string{
		"-cover",
		"./...",
	}
	err := ginkgo(gArgs...)
	if err != nil {
		return err
	}

	// Generate report
	gtArgs := []string{
		"tool",
		"cover",
		"-html",
		"coverprofile.out",
		"-o",
		"coverage.html",
	}
	return goCmd(gtArgs...)
}

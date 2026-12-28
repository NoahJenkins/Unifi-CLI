package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/noahjenkins/unifi-cli/internal/apperr"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Execute runs the CLI and returns the process exit code. A command reports
// its own failure. Execute reports the errors that Cobra finds before the
// command runs, such as an unknown flag, because Cobra's own output is off.
func Execute() int {
	root := NewRoot()
	started := false
	markStarted(root, &started)
	cmd, err := root.ExecuteC()
	if err == nil || started {
		return exitStatus(err)
	}
	rt := baseRuntime()
	// Parsing stops at the first bad flag, which can come before --json.
	rt.JSON = rt.JSON || jsonRequested(os.Args[1:])
	resource, action := envelopeNames(cmd)
	return rt.Emit(resource, action, nil, nil, usageError(cmd, err))
}

func markStarted(cmd *cobra.Command, started *bool) {
	if run := cmd.RunE; run != nil {
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			*started = true
			return run(cmd, args)
		}
	}
	for _, child := range cmd.Commands() {
		markStarted(child, started)
	}
}

func jsonRequested(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "--":
			return false
		case "--json", "--json=true":
			return true
		}
	}
	return false
}

// envelopeNames returns the resource and action that cmd uses in its output.
func envelopeNames(cmd *cobra.Command) (resource, action string) {
	names := strings.Fields(cmd.CommandPath())
	switch {
	case len(names) > 2:
		return names[1], strings.Join(names[2:], " ")
	case len(names) == 2 && names[1] == "version":
		return "version", "show"
	case len(names) == 2 && !cmd.HasSubCommands():
		return names[1], names[1]
	default:
		return names[len(names)-1], "usage"
	}
}

// usageError converts a Cobra error. It leaves out stray argument and flag
// values, because a user can paste a credential in the wrong place.
func usageError(cmd *cobra.Command, err error) *apperr.Error {
	if typed := apperr.As(err); typed != nil {
		return typed
	}
	message, suggestions, _ := strings.Cut(err.Error(), "\n\nDid you mean this?\n")
	hint := fmt.Sprintf("run '%s --help' for usage", cmd.CommandPath())
	if names := strings.Fields(suggestions); len(names) > 0 {
		hint = "did you mean: " + strings.Join(names, ", ")
	}
	var unknown *pflag.NotExistError
	var invalid *pflag.InvalidValueError
	var syntax *pflag.InvalidSyntaxError
	switch {
	case errors.As(err, &unknown) && unknown.GetSpecifiedShortnames() != "":
		message = "unknown shorthand flag"
	case errors.As(err, &invalid):
		message = fmt.Sprintf("invalid value for --%s, want %s", invalid.GetFlag().Name, invalid.GetFlag().Value.Type())
	case errors.As(err, &syntax):
		message = "bad flag syntax"
	case cmd.HasParent() && strings.HasPrefix(message, "unknown command "):
		message = fmt.Sprintf("'%s' accepts no arguments", cmd.CommandPath())
	}
	return apperr.WithHint(apperr.New(apperr.ValidationFailed, message), hint)
}

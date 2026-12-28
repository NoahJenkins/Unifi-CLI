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

// suggestionHeading separates Cobra's error message from its suggestions.
const suggestionHeading = "\n\nDid you mean this?\n"

// Execute runs the CLI and returns the process exit code. A command reports
// its own failure. Execute reports the errors that Cobra finds before the
// command runs, such as an unknown flag, because Cobra's own output is off.
func Execute() int {
	root := NewRoot()
	started := false
	markStarted(root, &started)
	var unknown error
	reportUnknownSubcommands(root, &unknown)
	cmd, err := root.ExecuteC()
	if err == nil {
		err = unknown
	}
	if err == nil || started {
		return exitStatus(err)
	}
	rt := baseRuntime()
	// Parsing stops at the first bad flag, which can come before --json.
	rt.JSON = rt.JSON || jsonRequested(os.Args[1:])
	resource, action := envelopeNames(cmd)
	return rt.Emit(resource, action, nil, nil, usageError(cmd, err))
}

// reportUnknownSubcommands sets err when a command group gets the name of a
// command that it does not have. Cobra only prints the group's help then.
func reportUnknownSubcommands(root *cobra.Command, err *error) {
	help := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		asked, _ := cmd.Flags().GetBool("help")
		if asked || !cmd.HasParent() || !cmd.HasSubCommands() || cmd.Flags().NArg() == 0 {
			help(cmd, args)
			return
		}
		name := cmd.Flags().Arg(0)
		message := fmt.Sprintf("unknown command %q for %q", name, cmd.CommandPath())
		cmd.SuggestionsMinimumDistance = 2 // Cobra's own default
		if names := cmd.SuggestionsFor(name); len(names) > 0 {
			message += suggestionHeading + strings.Join(names, "\n")
		}
		*err = errors.New(message)
	})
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

// nestedResources lists the command groups whose resource name in the output
// is not the first word of the command.
var nestedResources = map[string]string{
	"firewall traffic-list": "traffic_list",
	"radius profile":        "radius_profile",
	"switching lag":         "switching_lag",
	"switching mc-lag":      "switching_mc_lag",
	"switching stack":       "switching_stack",
}

// envelopeNames returns the resource and action that cmd uses in its output.
// For a command group, which has no output of its own, the action is "usage".
func envelopeNames(cmd *cobra.Command) (resource, action string) {
	names := strings.Fields(cmd.CommandPath())
	if len(names) == 1 {
		return names[0], "usage"
	}
	names = names[1:]
	resource, names = names[0], names[1:]
	if len(names) > 0 {
		if nested, ok := nestedResources[resource+" "+names[0]]; ok {
			resource, names = nested, names[1:]
		}
	}
	switch {
	case cmd.HasSubCommands():
		return resource, "usage"
	case len(names) > 0:
		return resource, strings.Join(names, " ")
	case resource == "login" || resource == "logout":
		return "auth", resource
	case resource == "version":
		return resource, "show"
	default:
		return resource, resource
	}
}

// usageError converts a Cobra error. It leaves out stray argument and flag
// values, because a user can paste a credential in the wrong place.
func usageError(cmd *cobra.Command, err error) *apperr.Error {
	if typed := apperr.As(err); typed != nil {
		return typed
	}
	message, suggestions, _ := strings.Cut(err.Error(), suggestionHeading)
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
	case strings.HasPrefix(message, "unknown command "):
		message = "unknown command"
		if cmd.HasParent() && !cmd.HasSubCommands() {
			message = fmt.Sprintf("'%s' accepts no arguments", cmd.CommandPath())
		}
	}
	return apperr.WithHint(apperr.New(apperr.ValidationFailed, message), hint)
}

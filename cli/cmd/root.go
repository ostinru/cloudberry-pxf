package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var version string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "pxf",
	Version: version,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// Host commands are invoked directly, while the pxf script exposes cluster commands.
func invocation(line string) string {
	return strings.Replace(line, "pxf host", "pxf-cli host", 1)
}

// Cobra skips argument validation on commands without a Run or RunE function.
func showGroupHelp(cmd *cobra.Command, args []string) error {
	if len(args) == 0 || (len(args) == 1 && args[0] == "help") {
		return cmd.Help()
	}
	return fmt.Errorf("unknown command %q for %q", args[0], invocation(cmd.CommandPath()))
}

func usageLine(cmd *cobra.Command) string {
	if !cmd.HasParent() {
		var lines []string
		for _, group := range cmd.Commands() {
			if group.IsAvailableCommand() {
				lines = append(lines, usageLine(group))
			}
		}
		return strings.Join(lines, "\n       ")
	}
	if cmd.HasAvailableSubCommands() {
		return invocation(cmd.CommandPath()) + " <command>"
	}
	return invocation(cmd.UseLine())
}

func init() {
	rootCmd.SetHelpCommand(&cobra.Command{
		Use:    "no-help",
		Hidden: true,
	})
	rootCmd.SetVersionTemplate(`{{printf "PXF version %s" .Version}}
`)
	cobra.AddTemplateFunc("pxfCommand", invocation)
	cobra.AddTemplateFunc("pxfUsage", usageLine)
	rootCmd.SetUsageTemplate(`Usage: {{pxfUsage .}}{{if .HasAvailableSubCommands}}

List of Commands:{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{if .HasParent}}{{pxfCommand .CommandPath}}{{else}}pxf-cli{{end}} [command] --help" for more information about a command.{{end}}

`)
	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("version", "v", false, "show the version of PXF server")
}

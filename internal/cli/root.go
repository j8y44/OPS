package cli

import (
	"fmt"
	"text/tabwriter"

	tea "charm.land/bubbletea/v2"
	"github.com/j8y44/OPS/internal/project"
	"github.com/j8y44/OPS/internal/tui"
	"github.com/spf13/cobra"
)

func NewRoot() *cobra.Command {
	root := &cobra.Command{
		Use:     "opspilot",
		Short:   "OpsPilot — terminal DevOps control center",
		Version: "0.1.0-dev",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := tea.NewProgram(tui.New()).Run()
			return err
		},
	}
	root.AddCommand(&cobra.Command{
		Use:   "about",
		Short: "Show project information",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "OpsPilot: local-first DevOps terminal control center")
		},
	})
	root.AddCommand(&cobra.Command{
		Use:   "scan [path]",
		Short: "Detect languages and project manifests in a workspace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "."
			if len(args) == 1 {
				path = args[0]
			}
			projects, err := project.Discover(path)
			if err != nil {
				return err
			}
			if len(projects) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No supported project manifests found.")
				return nil
			}
			writer := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(writer, "PROJECT\tLANGUAGES\tMANIFESTS\tPACKAGE")
			for _, item := range projects {
				packageInfo := item.PackageName
				if item.PackageVersion != "" {
					packageInfo += "@" + item.PackageVersion
				}
				fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n", item.Path, join(item.Languages), item.Manifest, packageInfo)
			}
			return writer.Flush()
		},
	})
	return root
}

func join(values []string) string {
	result := ""
	for i, value := range values {
		if i > 0 {
			result += ", "
		}
		result += value
	}
	return result
}

func Execute() error { return NewRoot().Execute() }

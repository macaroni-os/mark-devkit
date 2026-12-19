/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdego

import (
	"fmt"
	"os"

	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/spf13/cobra"
)

func egoConfigMigrateCommand() *cobra.Command {
	var cmd = &cobra.Command{
		Use:   "migrate",
		Short: "Convert the legacy /etc/ego.conf to /etc/mark-ego.yml.",
		Long: `Create the /etc/mark-ego.yml file with the options of the legacy
/etc/ego.conf file. The /etc/ego.conf file is not modified but it's
ignored when /etc/mark-ego.yml is present.

$> mark-devkit ego config migrate --dry-run

$> mark-devkit ego config migrate
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			dryRun, _ := cmd.Flags().GetBool("dry-run")
			force, _ := cmd.Flags().GetBool("force")
			output, _ := cmd.Flags().GetString("output")

			e := loadEgo(cmd)
			c := e.Config

			if c.Format != specs.EGO_CONFIG_FORMAT_INI {
				if _, err := os.Stat(c.File); err == nil {
					log.Fatal(fmt.Sprintf(
						"The configuration file %s is already in YAML format.", c.File))
				}
				log.Fatal(fmt.Sprintf("No legacy configuration file %s found.",
					specs.JoinRootPath(c.RootPath, specs.EGO_LEGACY_CONFIG_FILE)))
			}

			source := c.File
			if output == "" {
				output = specs.JoinRootPath(c.RootPath, specs.EGO_MARK_CONFIG_FILE)
			}

			c.File = output
			c.Format = specs.EGO_CONFIG_FORMAT_YAML

			if dryRun {
				data, err := c.Yaml()
				if err != nil {
					log.Fatal(err.Error())
				}
				fmt.Print(string(data))
				return
			}

			if _, err := os.Stat(output); err == nil && !force {
				log.Fatal(fmt.Sprintf(
					"The file %s already exists. Use --force to overwrite it.", output))
			}

			if err := c.Write(); err != nil {
				log.Fatal(err.Error())
			}

			log.InfoC(log.Aurora.Bold(fmt.Sprintf(
				":party_popper:Configuration %s migrated to %s.", source, output)))
			log.InfoC(fmt.Sprintf(
				"The file %s is now ignored by 'mark-devkit ego' and it's used only by the original ego tool.",
				source))
		},
	}

	flags := cmd.Flags()
	flags.Bool("dry-run", false, "Print the YAML configuration without writing it.")
	flags.Bool("force", false, "Overwrite the YAML configuration file if present.")
	flags.String("output", "",
		"Override the path of the YAML configuration file (default /etc/mark-ego.yml).")

	return cmd
}

func EgoConfigCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "config",
		Aliases: []string{"c"},
		Short:   "Manage the ego configuration.",
		Args:    cobra.NoArgs,
	}

	cmd.AddCommand(
		egoConfigMigrateCommand(),
	)

	return cmd
}

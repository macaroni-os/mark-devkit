/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmd

import (
	cmdego "github.com/macaroni-os/mark-devkit/cmd/ego"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/spf13/cobra"
)

func egoCmdCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "ego",
		Aliases: []string{"e"},
		Short:   "Ego commands.",
		Long: `Manage meta-repo, kits and Portage profiles of the system.

The configuration is read from the file /etc/mark-ego.yml if available
or from the legacy file /etc/ego.conf.`,
	}

	pflags := cmd.PersistentFlags()
	pflags.String("ego-config", "",
		"Override the ego configuration file (default /etc/mark-ego.yml or /etc/ego.conf).")

	cmd.AddCommand(
		cmdego.EgoSyncCommand(config),
		cmdego.EgoProfileCommand(config),
		cmdego.EgoKitCommand(config),
		cmdego.EgoShowCommunityCommand(config),
		cmdego.EgoConfigCommand(config),
	)

	return cmd
}

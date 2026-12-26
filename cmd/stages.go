/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmd

import (
	cmdstages "github.com/macaroni-os/mark-devkit/cmd/stages"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/spf13/cobra"
)

func stagesCmdCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "stages",
		Aliases: []string{"st"},
		Short:   "Stages commands.",
		Long: `Manage the stages (for example the stage3 tarballs) available on
S3 or on local directories: remove the old versions and generate the
catalog of the website.`,
	}

	cmd.AddCommand(
		cmdstages.StagesPruneCommand(config),
		cmdstages.StagesCatalogCommand(config),
	)

	return cmd
}

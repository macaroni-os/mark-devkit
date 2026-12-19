/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdego

import (
	"github.com/macaroni-os/mark-devkit/pkg/ego"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/spf13/cobra"
)

func EgoShowCommunityCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "show-community [name...]",
		Aliases: []string{"sc"},
		Short:   "Show the kits exposed by the communities.",
		Long: `Show the kits exposed by the communities defined in the
communities_kits option. The list of the kits is synced automatically
if not available locally.

$> mark-devkit ego show-community

$> mark-devkit ego show-community foo --sync
`,
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			sync, _ := cmd.Flags().GetBool("sync")

			e := loadEgo(cmd)

			opts := ego.NewSyncOpts()
			opts.Progress = false

			err := e.CommunitiesShow(args, sync, opts)
			if err != nil {
				log.Fatal(err.Error())
			}
		},
	}

	cmd.Flags().Bool("sync", false, "Update the list of the kits of the communities.")

	return cmd
}

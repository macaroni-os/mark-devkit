/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdego

import (
	"fmt"

	"github.com/macaroni-os/mark-devkit/pkg/ego"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/spf13/cobra"
)

func EgoSyncCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "sync",
		Aliases: []string{"s"},
		Short:   "Sync meta-repo and kits.",
		Long: `Sync the meta-repo and the enabled kits and update the
repos.conf files and the Portage profiles.

$> mark-devkit ego sync

$> mark-devkit ego sync --no-kits

$> mark-devkit ego sync --quiet

$> mark-devkit ego sync --jobs 4

$> mark-devkit ego sync --dest /tmp/meta-repo
`,
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()

			noKits, _ := cmd.Flags().GetBool("no-kits")
			noMeta, _ := cmd.Flags().GetBool("no-meta")
			noConfig, _ := cmd.Flags().GetBool("no-config")
			dest, _ := cmd.Flags().GetString("dest")
			deep, _ := cmd.Flags().GetInt("deep")
			verbose, _ := cmd.Flags().GetBool("verbose")
			showSummary, _ := cmd.Flags().GetBool("show-summary")
			quiet, _ := cmd.Flags().GetBool("quiet")
			writeSummaryFile, _ := cmd.Flags().GetString("write-summary-file")
			jobs, _ := cmd.Flags().GetInt("jobs")

			e := loadEgo(cmd)

			opts := ego.NewSyncOpts()
			opts.Kits = !noKits
			opts.Meta = !noMeta
			opts.Config = !noConfig
			opts.Dest = dest
			opts.Depth = deep
			opts.Verbose = verbose
			opts.Progress = !showSummary
			opts.Quiet = quiet
			opts.Jobs = jobs

			log.InfoC(log.Aurora.Bold(
				fmt.Sprintf(":mask:Syncing release %s (config %s)",
					e.Config.GetRelease(), e.Config.File)))

			err := e.Sync(opts)
			if err != nil {
				log.Fatal(err.Error())
			}

			if showSummary || writeSummaryFile != "" {
				summary := &specs.ReposcanAnalysis{
					Kits: opts.Results,
				}

				if writeSummaryFile != "" {
					err = summary.WriteYamlFile(writeSummaryFile)
					if err != nil {
						log.Fatal(err.Error())
					}
				}

				if showSummary {
					data, _ := summary.Yaml()
					fmt.Println(string(data))
				}
			}
		},
	}

	flags := cmd.Flags()
	flags.Bool("no-kits", false, "Disable kits syncing.")
	flags.Bool("no-meta", false, "Disable meta-repo syncing.")
	flags.Bool("no-config", false, "Disable repos.conf and profiles updates.")
	flags.String("dest", "", "Manually specify destination of meta-repo.")
	flags.Int("deep", -1,
		"Override the limit of commits to fetch (kits_depth option).")
	flags.Bool("verbose", false, "Show additional informations.")
	flags.BoolP("quiet", "q", false,
		"Reduce the output verbosity and hide the git output.")
	flags.IntP("jobs", "j", 0,
		"Number of kits synced in parallel (sync_jobs option, default 1).")
	flags.Bool("show-summary", false, "Show YAML summary results of the synced kits.")
	flags.String("write-summary-file", "",
		"Write the sync summary to the specified file in YAML format.")
	cmd.MarkFlagsMutuallyExclusive("verbose", "quiet")

	return cmd
}

/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmd

import (
	"fmt"
	"os"

	cmdcommon "github.com/macaroni-os/mark-devkit/cmd/common"
	"github.com/macaroni-os/mark-devkit/pkg/autogen"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/spf13/cobra"
)

func autogenCmdCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "autogen",
		Aliases: []string{"a"},
		Short:   "Autogen specs.",
		Long:    `Executes Autogen elaboration.`,
		PreRun: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			specfile, _ := cmd.Flags().GetString("specfile")
			kitfile, _ := cmd.Flags().GetString("kitfile")

			if specfile == "" {
				log.Fatal("No specfile param defined.")
			}

			if kitfile == "" {
				log.Fatal("No kitfile param defined.")
			}

		},
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			specfile, _ := cmd.Flags().GetString("specfile")
			kitfile, _ := cmd.Flags().GetString("kitfile")
			deep, _ := cmd.Flags().GetInt("deep")
			concurrency, _ := cmd.Flags().GetInt("concurrency")
			to, _ := cmd.Flags().GetString("to")
			downloadDir, _ := cmd.Flags().GetString("download-dir")
			backend, _ := cmd.Flags().GetString("backend")
			skipMerge, _ := cmd.Flags().GetBool("skip-merge")
			skipPullSources, _ := cmd.Flags().GetBool("skip-pull-sources")
			skipGenReposcan, _ := cmd.Flags().GetBool("skip-reposcan-generation")
			signatureName, _ := cmd.Flags().GetString("signature-name")
			signatureEmail, _ := cmd.Flags().GetString("signature-email")
			verbose, _ := cmd.Flags().GetBool("verbose")
			keepWorkdir, _ := cmd.Flags().GetBool("keep-workdir")
			push, _ := cmd.Flags().GetBool("push")
			githubUser, _ := cmd.Flags().GetString("github-user")
			pr, _ := cmd.Flags().GetBool("pr")
			sync, _ := cmd.Flags().GetBool("sync")
			showValues, _ := cmd.Flags().GetBool("show-values")
			forceMergeCheck, _ := cmd.Flags().GetBool("force-merge-check")
			atoms, _ := cmd.Flags().GetStringArray("pkg")
			stopOnError, _ := cmd.Flags().GetBool("stop-on-error")

			backendOpts := make(map[string]string, 0)
			if backend == "s3" {
				backendOpts = cmdcommon.GetMinioOpts(cmd)
			}

			notifyDiscordUrl, _ := cmd.Flags().GetString("notify-discord-url")
			if os.Getenv("MARKDEVKIT_DISCORD_URL") != "" {
				notifyDiscordUrl = os.Getenv("MARKDEVKIT_DISCORD_URL")
			}

			log.InfoC(log.Aurora.Bold(
				fmt.Sprintf(":mask:Loading specfile %s", specfile)),
			)

			autogenOpts := autogen.NewAutogenBotOpts()
			autogenOpts.Concurrency = concurrency
			autogenOpts.GitDeepFetch = deep
			autogenOpts.Push = push
			autogenOpts.PullRequest = pr
			autogenOpts.Verbose = verbose
			autogenOpts.SyncFiles = sync
			autogenOpts.SignatureName = signatureName
			autogenOpts.SignatureEmail = signatureEmail
			autogenOpts.CleanWorkingDir = !keepWorkdir
			autogenOpts.PullSources = !skipPullSources
			autogenOpts.GenReposcan = !skipGenReposcan
			autogenOpts.MergeAutogen = !skipMerge
			autogenOpts.MergeForced = forceMergeCheck
			autogenOpts.ShowGeneratedValues = showValues
			autogenOpts.StopOnError = stopOnError
			autogenOpts.Atoms = atoms

			if githubUser != "" {
				autogenOpts.GithubUser = githubUser
			}

			if notifyDiscordUrl != "" {
				hook := &specs.MarkDevkitHook{
					Name:   "discord-inline",
					Type:   specs.NotifyDiscord,
					Url:    notifyDiscordUrl,
					Enable: true,
				}
				if config.Notifier.Hooks == nil {
					config.Notifier.Hooks = []*specs.MarkDevkitHook{hook}
				} else {
					config.Notifier.Hooks = append(config.Notifier.Hooks, hook)
				}
			}

			autogenBot := autogen.NewAutogenBot(config)
			autogenBot.SetWorkDir(to)
			if downloadDir != "" {
				autogenBot.SetDownloadDir(downloadDir)
			}
			err := autogenBot.SetupFetcher(backend, backendOpts)
			if err != nil {
				log.Fatal(err.Error())
			}

			err = autogenBot.Run(specfile, kitfile, autogenOpts)
			if err != nil {
				log.Fatal(err.Error())
			}

			log.InfoC(log.Aurora.Bold(":party_popper:All done"))
		},
	}

	flags := cmd.Flags()
	flags.String("specfile", "", "The specfile with the rules of the packages to autogen.")
	flags.StringP("kitfile", "k", "", "The YAML with the target kit definition.")
	flags.String("to", "workdir", "Override default work directory.")
	flags.String("download-dir", "", "Override the default ${workdir}/downloads directory.")
	flags.Bool("verbose", false, "Show additional informations.")
	flags.Int("deep", 5, "Define the limit of commits to fetch.")
	flags.Int("concurrency", 3, "Define the elaboration concurrency.")
	flags.Bool("skip-reposcan-generation", false,
		"Skip reposcan files generation.")
	flags.Bool("skip-pull-sources", false,
		"Skip pull of sources repositories.")
	flags.Bool("skip-merge", false,
		"Just generate the ebuild without merge to target kit. To use with --keep-workdir.")
	flags.Bool("push", false, "Push commits to origin.")
	flags.Bool("sync", true, "Sync artefacts to S3 backend server.")
	flags.Bool("keep-workdir", false, "Avoid to remove the working directory.")
	flags.Bool("pr", false, "Push commit over specific branch and as Pull Request.")
	flags.Bool("show-values", false,
		"For debug purpose print generated values for any elaborated package in YAML format.")
	flags.Bool("force-merge-check", false,
		"Force merge comparison for package with the same version.")
	flags.Bool("stop-on-error", false, "Stop processing on error.")

	flags.String("signature-name", "", "Specify the name of the user for the commits.")
	flags.String("signature-email", "", "Specify the email of the user for the commits.")
	flags.String("github-user", "", "Override the default Github user used for PR.")

	// Sync S3 / Minio backend flags
	flags.String("backend", "dir", "Set the fetcher backend to use: dir|s3.")
	cmdcommon.AddMinioFlags(cmd, true)
	flags.StringArray("pkg", []string{}, "Elaborate only specified packages.")

	// Discord notify url
	flags.String("notify-discord-url", "",
		"Define directly the discord webhook for notify. Use MARKDEVKIT_DISCORD_URL env in alternative.")

	return cmd
}

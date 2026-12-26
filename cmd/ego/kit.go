/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdego

import (
	"errors"
	"fmt"

	"github.com/macaroni-os/mark-devkit/pkg/ego"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/spf13/cobra"
)

func egoKitStatusCommand() *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "status",
		Aliases: []string{"show"},
		Short:   "Show current kit settings.",
		Args:    cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			all, _ := cmd.Flags().GetBool("all")
			e, res := loadEgoWithMetadata(cmd)
			e.KitsStatus(res, all)
		},
	}
	cmd.Flags().BoolP("all", "a", false, "Show also the disabled kits.")
	return cmd
}

func egoKitListCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"l"},
		Short:   "List all available kits.",
		Args:    cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			e, res := loadEgoWithMetadata(cmd)
			e.KitsList(res)
		},
	}
}

func egoKitProfilesCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "profiles",
		Short: "List all available kit profiles.",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			e, _ := loadEgoWithMetadata(cmd)
			e.KitProfilesList()
		},
	}
}

func egoKitToggleCommand(enable bool) *cobra.Command {
	use := "disable"
	short := "Disable kits or kit profiles."
	if enable {
		use = "enable"
		short = "Enable extra kits or kit profiles."
	}

	var cmd = &cobra.Command{
		Use:   use + " <kit|kit-profile>...",
		Short: short,
		Long: short + `

The changes are stored in the /etc/mark-ego.yml file.
Disabling a custom kit immediately removes its generated repos.conf file
and updates the Portage profile.
Run 'mark-devkit ego sync' to apply other changes.

$> mark-devkit ego kit ` + use + ` xlibre-kit

$> mark-devkit ego kit ` + use + ` --profile xlibre
`,
		Args: cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			profile, _ := cmd.Flags().GetBool("profile")

			e, res := loadEgoWithMetadata(cmd)

			var removeReposConf []string
			for _, name := range args {
				if profile {
					if _, ok := e.Meta.KitInfo.KitProfiles[name]; !ok {
						log.Fatal(fmt.Sprintf("Kit profile %s not available.", name))
					}
					if enable {
						e.Config.EnableKitProfile(name)
					} else {
						e.Config.DisableKitProfile(name)
					}
				} else {
					kit := res.GetKit(name)
					if kit == nil {
						log.Fatal(fmt.Sprintf("Kit %s not available.", name))
					}
					if enable {
						e.Config.EnableKit(name)
					} else {
						e.Config.DisableKit(name)
						if kit.Source == ego.KitSourceCustom {
							removeReposConf = append(removeReposConf, name)
						}
					}
				}
			}

			// Validate the new configuration before write it.
			res, err := ego.ResolveKits(e.Config, e.Meta)
			if err != nil {
				log.Fatal(err.Error())
			}

			err = e.Config.Write()
			if err != nil {
				log.Fatal(err.Error())
			}

			var removedRepos []string
			var updateErrors []error
			for _, name := range removeReposConf {
				if err := e.RemoveKitReposConf(name); err != nil {
					updateErrors = append(updateErrors, err)
				} else {
					removedRepos = append(removedRepos, name)
				}
			}
			if len(removedRepos) > 0 {
				if err := updateProfilesAfterKitDisable(e, res, removedRepos); err != nil {
					updateErrors = append(updateErrors, fmt.Errorf("could not update profiles: %w", err))
				}
			}
			if err := errors.Join(updateErrors...); err != nil {
				log.Fatal(fmt.Sprintf("Configuration saved, but the Portage update failed: %s", err))
			}

			log.InfoC(log.Aurora.Bold(fmt.Sprintf(
				":party_popper:Configuration %s updated. Run 'mark-devkit ego sync' to apply the changes.",
				e.Config.File)))

			e.KitsStatus(res, true)
		},
	}

	cmd.Flags().Bool("profile", false, "Manage kit profiles instead of kits.")

	return cmd
}

func updateProfilesAfterKitDisable(e *ego.Ego, res *ego.KitsResolution, repos []string) error {
	pm, err := ego.NewProfileManager(e, res)
	if err != nil {
		return err
	}
	if err := pm.RemoveRepoProfiles(repos); err != nil {
		return err
	}
	pm.Writeout = true
	return pm.Finalize()
}

func egoKitAddExtraKitCommand() *cobra.Command {
	var cmd = &cobra.Command{
		Use:   "add-extra-kit <name> [<url>]",
		Short: "Add a custom kit to the extra_kits option.",
		Long: `Add a custom kit not available in the meta-repo.

With the --community flag the kit is searched in the kits exposed
by the communities (see 'mark-devkit ego show-community') and
the url is not needed.

The changes are stored in the /etc/mark-ego.yml file.
Run 'mark-devkit ego sync' to apply the changes.

$> mark-devkit ego kit add-extra-kit my-kit https://github.com/myorg/my-kit --priority 10

$> mark-devkit ego kit add-extra-kit foo-kit --community
`,
		Args: cobra.RangeArgs(1, 2),
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			branch, _ := cmd.Flags().GetString("branch")
			sha1, _ := cmd.Flags().GetString("commit-sha1")
			community, _ := cmd.Flags().GetBool("community")
			communityName, _ := cmd.Flags().GetString("community-name")

			if communityName != "" {
				community = true
			}
			if community && len(args) != 1 {
				log.Fatal("The url is not used with the --community flag.")
			} else if !community && len(args) != 2 {
				log.Fatal("Missing url of the kit.")
			}

			e, _ := loadEgoWithMetadata(cmd)

			var kit *specs.ReposcanKit
			if community {
				opts := ego.NewSyncOpts()
				opts.Progress = false
				ckit, cname, err := e.FindCommunityKit(args[0], communityName, opts)
				if err != nil {
					log.Fatal(err.Error())
				}
				log.InfoC(fmt.Sprintf("Adding kit %s from community %s.", ckit.Name, cname))

				// Copy the kit to avoid changes of the community data.
				k := *ckit
				kit = &k
				if cmd.Flags().Changed("branch") {
					kit.Branch = branch
				}
				if cmd.Flags().Changed("commit-sha1") {
					kit.CommitSha1 = sha1
				}
			} else {
				kit = &specs.ReposcanKit{
					Name:       args[0],
					Url:        args[1],
					Branch:     branch,
					CommitSha1: sha1,
				}
			}
			if cmd.Flags().Changed("priority") {
				priority, _ := cmd.Flags().GetInt("priority")
				kit.Priority = &priority
			}
			if cmd.Flags().Changed("depth") {
				depth, _ := cmd.Flags().GetInt("depth")
				kit.Depth = &depth
			}

			err := e.Config.AddExtraKit(kit)
			if err != nil {
				log.Fatal(err.Error())
			}

			// Validate the new configuration before write it.
			res, err := ego.ResolveKits(e.Config, e.Meta)
			if err != nil {
				log.Fatal(err.Error())
			}

			err = e.Config.Write()
			if err != nil {
				log.Fatal(err.Error())
			}

			log.InfoC(log.Aurora.Bold(fmt.Sprintf(
				":party_popper:Configuration %s updated. Run 'mark-devkit ego sync' to apply the changes.",
				e.Config.File)))

			e.KitsStatus(res, true)
		},
	}

	flags := cmd.Flags()
	flags.Int("priority", specs.EGO_DEFAULT_KIT_PRIORITY,
		"Set the priority of the kit in repos.conf.")
	flags.String("branch", "", "Set the branch of the kit (default: remote HEAD).")
	flags.String("commit-sha1", "", "Set the commit sha1 of the kit.")
	flags.Int("depth", specs.EGO_DEFAULT_KITS_DEPTH,
		"Set the clone depth of the kit (default: kits_depth option).")
	flags.Bool("community", false, "Add the kit from the kits exposed by the communities.")
	flags.String("community-name", "",
		"Search the kit only in the community with this name (implies --community).")

	return cmd
}

func egoKitAddCommunityUrlCommand() *cobra.Command {
	var cmd = &cobra.Command{
		Use:   "add-community-url <url>",
		Short: "Add a community to the communities_kits option.",
		Long: `Add a repository with the kits exposed by a community.

The repository contains the kits.json file with the list of the kits.
An url with the file:// prefix is read directly from the local directory.

The changes are stored in the /etc/mark-ego.yml file.
Use 'mark-devkit ego show-community' to see the kits available.

$> mark-devkit ego kit add-community-url https://github.com/foo/community-kits

$> mark-devkit ego kit add-community-url file:///srv/community-kits --name local
`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			name, _ := cmd.Flags().GetString("name")
			branch, _ := cmd.Flags().GetString("branch")

			e := loadEgo(cmd)

			if name == "" {
				name = ego.GetCommunityName(args[0])
			}

			err := e.Config.AddCommunity(&specs.ReposcanKit{
				Name:   name,
				Url:    args[0],
				Branch: branch,
			})
			if err != nil {
				log.Fatal(err.Error())
			}

			err = e.Config.Write()
			if err != nil {
				log.Fatal(err.Error())
			}

			log.InfoC(log.Aurora.Bold(fmt.Sprintf(
				":party_popper:Community %s added to %s. Run 'mark-devkit ego show-community %s' to see the kits.",
				name, e.Config.File, name)))
		},
	}

	flags := cmd.Flags()
	flags.String("name", "", "Set the name of the community (default: the last element of the url).")
	flags.String("branch", "", "Set the branch of the repository (default: remote HEAD).")

	return cmd
}

func egoKitRemoveCommunityUrlCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "remove-community-url <name>...",
		Short: "Remove communities from the communities_kits option.",
		Long: `Remove communities from the communities_kits option.

The changes are stored in the /etc/mark-ego.yml file. The kits
added from the communities and the directory of the repository
are not removed.

$> mark-devkit ego kit remove-community-url foo
`,
		Args: cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()

			e := loadEgo(cmd)

			for _, name := range args {
				if err := e.Config.RemoveCommunity(name); err != nil {
					log.Fatal(err.Error())
				}
			}

			err := e.Config.Write()
			if err != nil {
				log.Fatal(err.Error())
			}

			log.InfoC(log.Aurora.Bold(fmt.Sprintf(
				":party_popper:Configuration %s updated.", e.Config.File)))
		},
	}
}

func egoKitRemoveExtraKitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "remove-extra-kit <name>...",
		Short: "Remove custom kits from the extra_kits option.",
		Long: `Remove custom kits from the extra_kits option.

The changes are stored in the /etc/mark-ego.yml file.
Run 'mark-devkit ego sync' to apply the changes. The kit directory
is not removed from the kits path.

$> mark-devkit ego kit remove-extra-kit my-kit
`,
		Args: cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()

			e, _ := loadEgoWithMetadata(cmd)

			for _, name := range args {
				if err := e.Config.RemoveExtraKit(name); err != nil {
					log.Fatal(err.Error())
				}
			}

			// Validate the new configuration before write it.
			res, err := ego.ResolveKits(e.Config, e.Meta)
			if err != nil {
				log.Fatal(err.Error())
			}

			err = e.Config.Write()
			if err != nil {
				log.Fatal(err.Error())
			}

			log.InfoC(log.Aurora.Bold(fmt.Sprintf(
				":party_popper:Configuration %s updated. Run 'mark-devkit ego sync' to apply the changes.",
				e.Config.File)))

			e.KitsStatus(res, true)
		},
	}
}

func EgoKitCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "kit",
		Aliases: []string{"k"},
		Short:   "Manage kits.",
		Args:    cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			// Default action: status
			e, res := loadEgoWithMetadata(cmd)
			e.KitsStatus(res, false)
		},
	}

	cmd.AddCommand(
		egoKitStatusCommand(),
		egoKitListCommand(),
		egoKitProfilesCommand(),
		egoKitToggleCommand(true),
		egoKitToggleCommand(false),
		egoKitAddExtraKitCommand(),
		egoKitRemoveExtraKitCommand(),
		egoKitAddCommunityUrlCommand(),
		egoKitRemoveCommunityUrlCommand(),
	)

	return cmd
}

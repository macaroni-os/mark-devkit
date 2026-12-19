/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdego

import (
	"fmt"
	"strings"

	"github.com/macaroni-os/mark-devkit/pkg/ego"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/spf13/cobra"
)

// loadProfileManager prepares the ProfileManager. The meta-repo
// metadata are optional for the profiles management.
func loadProfileManager(cmd *cobra.Command) *ego.ProfileManager {
	log := logger.GetDefaultLogger()

	e := loadEgo(cmd)

	var res *ego.KitsResolution
	if e.MetadataExists() {
		var err error
		res, err = e.ResolveKits()
		if err != nil {
			log.Fatal(err.Error())
		}
	} else {
		log.Warning(fmt.Sprintf("No meta-repo metadata available on %s.",
			e.Config.GetMetadataDir()))
	}

	pm, err := ego.NewProfileManager(e, res)
	if err != nil {
		log.Fatal(err.Error())
	}

	return pm
}

func finalizeProfiles(pm *ego.ProfileManager) {
	if err := pm.Finalize(); err != nil {
		logger.GetDefaultLogger().Fatal(err.Error())
	}
}

func parseProfileTypes(args []string) []ego.ProfileType {
	ans := []ego.ProfileType{}
	for _, a := range args {
		t, err := ego.ProfileTypeFromString(a)
		if err != nil {
			logger.GetDefaultLogger().Fatal(fmt.Sprintf(
				"Invalid profile type %s. Valid values: %s", a,
				strings.Join(ego.ValidProfileTypesStrings(), ", ")))
		}
		ans = append(ans, t)
	}
	return ans
}

func egoProfileShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Print profiles.",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			pm := loadProfileManager(cmd)
			pm.Show()
			finalizeProfiles(pm)
		},
	}
}

func egoProfileShowJsonCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show-json",
		Short: "Print profiles in JSON format.",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			pm := loadProfileManager(cmd)
			if err := pm.ShowJson(); err != nil {
				logger.GetDefaultLogger().Fatal(err.Error())
			}
		},
	}
}

func egoProfileGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:       "get <profile-type>",
		Short:     "Print the value of a given profile type.",
		Args:      cobra.ExactArgs(1),
		ValidArgs: ego.ValidProfileTypesStrings(),
		Run: func(cmd *cobra.Command, args []string) {
			types := parseProfileTypes(args)
			pm := loadProfileManager(cmd)
			pm.Get(types[0])
		},
	}
}

func egoProfileListCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "list [profile-type...]",
		Aliases: []string{"l"},
		Short:   "List given profiles (or all by default).",
		Run: func(cmd *cobra.Command, args []string) {
			types := parseProfileTypes(args)
			pm := loadProfileManager(cmd)
			pm.ListProfiles(types)
		},
	}
}

func egoProfileUpdateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Update profiles (/etc/portage/make.profile/parent).",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			pm := loadProfileManager(cmd)
			pm.Writeout = true
			finalizeProfiles(pm)
		},
	}
}

func egoProfileSingleCommand(t ego.ProfileType) *cobra.Command {
	return &cobra.Command{
		Use:   fmt.Sprintf("%s <value>", t.String()),
		Short: fmt.Sprintf("Change your %s profile.", t.String()),
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			pm := loadProfileManager(cmd)
			if err := pm.SetSingleProfile(t, args[0]); err != nil {
				logger.GetDefaultLogger().Fatal(err.Error())
			}
			finalizeProfiles(pm)
		},
	}
}

func egoProfileMixInsCommand() *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "mix-ins [+|-]<mix-in>...",
		Aliases: []string{"mix-in"},
		Short:   "Change your mix-ins profile.",
		Long: `Add or remove mix-ins.

The mix-ins of a kit different from the main repository have
the prefix <kit>: (for example foo-kit:gnome). If the first
mix-in starts with "-" use "--" before the mix-ins.

$> mark-devkit ego profile mix-ins +gnome -kde

$> mark-devkit ego profile mix-ins -- -kde +foo-kit:gnome
`,
		Run: func(cmd *cobra.Command, args []string) {
			pm := loadProfileManager(cmd)
			if err := pm.ChangeMixIns(args); err != nil {
				logger.GetDefaultLogger().Fatal(err.Error())
			}
			finalizeProfiles(pm)
		},
	}

	// The arguments after the first mix-in are not parsed as flags,
	// so the mix-ins to remove (-<mix-in>) are accepted.
	cmd.Flags().SetInterspersed(false)

	return cmd
}

func EgoProfileCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "profile",
		Aliases: []string{"p", "epro"},
		Short:   "Manage Portage profiles.",
		Long: `Manage the Portage profiles of the system.

The python profile is managed as an entry like flavor and subarch
and defines the python version used by the system.

$> mark-devkit ego profile show

$> mark-devkit ego profile flavor desktop

$> mark-devkit ego profile python 3.12
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			// Default action: show
			pm := loadProfileManager(cmd)
			pm.Show()
			finalizeProfiles(pm)
		},
	}

	cmd.AddCommand(
		egoProfileShowCommand(),
		egoProfileShowJsonCommand(),
		egoProfileGetCommand(),
		egoProfileListCommand(),
		egoProfileUpdateCommand(),
		egoProfileSingleCommand(ego.ProfileArch),
		egoProfileSingleCommand(ego.ProfileBuild),
		egoProfileSingleCommand(ego.ProfileSubarch),
		egoProfileSingleCommand(ego.ProfileFlavor),
		egoProfileSingleCommand(ego.ProfilePython),
		egoProfileMixInsCommand(),
	)

	return cmd
}

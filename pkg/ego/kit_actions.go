/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/go-git/go-git/v5"
	"github.com/logrusorgru/aurora"
)

// lastSync returns the date of the HEAD commit of the meta-repo.
func (e *Ego) lastSync() string {
	if e.Config.IsLocalMeta() {
		if info, err := os.Stat(filepath.Join(e.Config.GetMetadataDir(), "kit-info.json")); err == nil {
			return info.ModTime().Format(time.RFC1123)
		}
		return ""
	}

	r, err := git.PlainOpen(e.Config.GetMetaRepoPath())
	if err != nil {
		return ""
	}
	ref, err := r.Head()
	if err != nil {
		return ""
	}
	commit, err := r.CommitObject(ref.Hash())
	if err != nil {
		return ""
	}
	return commit.Committer.When.Format(time.RFC1123)
}

func (e *Ego) outputHeader() {
	src := e.Config.GetMetaRepoPath()
	if e.Config.IsLocalMeta() {
		src = e.Config.GetMetadataDir()
	}
	last := e.lastSync()
	if last != "" {
		fmt.Printf("%s (updated %s):\n\n", e.Logger.Aurora.Green(src), last)
	} else {
		fmt.Printf("%s:\n\n", e.Logger.Aurora.Green(src))
	}
}

func (e *Ego) outputFooter() {
	fmt.Printf("\n  Note: This information comes from %s and meta-repo metadata.\n",
		e.Config.File)
	fmt.Println("  After making changes to the configuration, be sure to run 'mark-devkit ego sync'")
	fmt.Println("  so that the individual kit repositories on disk are synchronized with the kit")
	fmt.Println("  branches shown above.")
	fmt.Println()
}

func pad(s string, n int) string {
	if len(s) >= n {
		return s + " "
	}
	return s + strings.Repeat(" ", n-len(s))
}

// KitsStatus prints the current kits settings.
func (e *Ego) KitsStatus(res *KitsResolution, showDisabled bool) {
	a := e.Logger.Aurora
	e.outputHeader()

	fmt.Println("  " + a.Underline(
		pad("kit", 25)+pad("active branch", 20)+pad("default", 20)+
			pad("source", 8)+pad("status", 30)).String())

	for _, kit := range res.Kits {
		if !kit.Enabled && !showDisabled {
			continue
		}

		var branch aurora.Value
		def := kit.DefaultBranch
		if kit.Source == KitSourceCustom {
			b := kit.Branch
			if b == "" {
				b = "(remote HEAD)"
			}
			branch = a.Cyan(pad(b, 20))
			def = "-"
		} else if kit.Branch == kit.DefaultBranch {
			branch = a.Blue(pad(kit.Branch, 20))
			def = "(same)"
		} else {
			branch = a.Cyan(pad(kit.Branch, 20))
			if def == "" {
				def = "(None)"
			}
		}

		status := a.Green("enabled").String()
		if !kit.Enabled {
			status = a.Red("disabled").String()
		}
		status += " (" + kit.Reason + ")"

		fmt.Printf("  %s%s%s%s%s\n",
			pad(kit.Name, 25), branch, pad(def, 20),
			pad(kit.Source, 8), status)
	}

	e.outputFooter()
}

// KitsList prints all available kits with the branches.
func (e *Ego) KitsList(res *KitsResolution) {
	a := e.Logger.Aurora
	e.outputHeader()

	fmt.Println("  " + a.Underline(
		pad("kit", 25)+pad("is active?", 15)+pad("branch", 20)).String())

	for _, kit := range res.Kits {
		branches := e.Meta.GetKitBranches(kit.Name)
		if kit.Source == KitSourceCustom {
			branches = []string{kit.Branch}
		}

		for idx, branch := range branches {
			kitOut := ""
			if idx == 0 {
				kitOut = kit.Name
			}
			isActive := ""
			branchOut := pad(branch, 20)
			if kit.Enabled && branch == kit.Branch {
				isActive = "active"
				if branch == kit.DefaultBranch {
					branchOut = a.Blue(branchOut).String()
				} else {
					branchOut = a.Cyan(branchOut).String()
				}
			}

			fmt.Printf("  %s%s%s\n",
				a.Blue(pad(kitOut, 25)), a.Blue(pad(isActive, 15)), branchOut)
		}
	}

	e.outputFooter()
}

// KitProfilesList prints the kit profiles available.
func (e *Ego) KitProfilesList() {
	a := e.Logger.Aurora
	e.outputHeader()

	names := []string{}
	for name := range e.Meta.KitInfo.KitProfiles {
		names = append(names, name)
	}
	sort.Strings(names)

	if len(names) == 0 {
		fmt.Println("  No kit profiles available.")
		fmt.Println()
		return
	}

	fmt.Println("  " + a.Underline(
		pad("profile", 20)+pad("status", 12)+pad("kits", 30)+pad("conflicts", 30)).String())

	for _, name := range names {
		p := e.Meta.KitInfo.KitProfiles[name]
		kits, _ := GetKitProfileKits(e.Meta, name)
		status := pad("", 12)
		if e.Config.IsKitProfileEnabled(name) {
			status = a.Green(pad("enabled", 12)).String()
		}
		fmt.Printf("  %s%s%s%s\n",
			a.Blue(pad(name, 20)), status,
			pad(strings.Join(kits, ","), 30),
			strings.Join(p.Conflicts, ","))
	}
	fmt.Println()
}

// CommunitiesShow prints the kits exposed by the communities. If the
// names are not defined all the communities are showed.
func (e *Ego) CommunitiesShow(names []string, sync bool, opts *SyncOpts) error {
	a := e.Logger.Aurora

	communities := e.Config.CommunitiesKits
	if len(names) > 0 {
		communities = []*specs.ReposcanKit{}
		for _, name := range names {
			c := e.Config.GetCommunity(name)
			if c == nil {
				return fmt.Errorf("community %s not available", name)
			}
			communities = append(communities, c)
		}
	}

	if len(communities) == 0 {
		fmt.Println("  No communities defined.")
		fmt.Println()
		return nil
	}

	for _, c := range communities {
		community, err := e.LoadCommunity(c, sync, opts)
		if err != nil {
			e.Logger.Warning(err.Error())
			continue
		}

		fmt.Printf("%s (%s)\n", a.Green(c.Name), c.Url)
		if community.Description != "" {
			fmt.Printf("  %s\n", community.Description)
		}
		if community.BumpDate != "" {
			fmt.Printf("  Last bump: %s\n", community.BumpDate)
		}
		fmt.Println()

		if len(community.Kits) == 0 {
			fmt.Println("  No kits available.")
			fmt.Println()
			continue
		}

		fmt.Println("  " + a.Underline(
			pad("kit", 25)+pad("branch", 20)+pad("status", 10)+pad("url", 50)).String())
		for _, kit := range community.Kits {
			branch := kit.Branch
			if branch == "" {
				branch = "(remote HEAD)"
			}
			status := pad("", 10)
			if e.Config.GetExtraKit(kit.Name) != nil {
				status = a.Green(pad("added", 10)).String()
			}
			fmt.Printf("  %s%s%s%s\n",
				a.Blue(pad(kit.Name, 25)), pad(branch, 20), status, kit.Url)
		}
		fmt.Println()
	}

	return nil
}

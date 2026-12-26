/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

func (pm *ProfileManager) header(info string) {
	fmt.Printf("\n=== %s: ===\n\n",
		pm.Ego.Logger.Aurora.Bold(pm.Ego.Logger.Aurora.Green(info)))
}

func (pm *ProfileManager) ShortList() {
	a := pm.Ego.Logger.Aurora
	pm.header("Enabled Profiles")

	mainRepo := pm.Ego.Config.GetMainRepo()
	if _, ok := pm.Repos[mainRepo]; ok {
		fmt.Printf("%s: %s\n", a.Bold(fmt.Sprintf("%12s", "main repo")),
			a.Cyan(mainRepo))
	} else {
		fmt.Printf("%s: %s %s\n", a.Bold(fmt.Sprintf("%12s", "main repo")),
			a.Cyan(mainRepo), a.Red("(not available)"))
	}

	for _, t := range ValidProfileTypes {
		if t == ProfilePython {
			if pm.Python == "" {
				fmt.Printf("%s: (not set)\n", a.Bold(fmt.Sprintf("%12s", t.String())))
			} else {
				fmt.Printf("%s: %s\n", a.Bold(fmt.Sprintf("%12s", t.String())),
					a.Cyan(pm.Python))
			}
			continue
		}

		nodes := pm.GetChildren(nil, t)
		if len(nodes) == 0 {
			fmt.Printf("%s: (not set)\n", a.Bold(fmt.Sprintf("%12s", t.String())))
		}
		for _, n := range nodes {
			fmt.Printf("%s: %s\n", a.Bold(fmt.Sprintf("%12s", t.String())),
				a.Cyan(n.Spec.Name()))
		}
	}
	fmt.Println()
}

// KitProfilesList prints the kit profiles enabled in the configuration
// with the kits enabled and disabled by every profile.
func (pm *ProfileManager) KitProfilesList() {
	a := pm.Ego.Logger.Aurora
	pm.header("Enabled Kit Profiles")

	if len(pm.Ego.Config.KitProfiles) == 0 {
		fmt.Printf("%s\n", "    (none)")
		return
	}

	for _, name := range pm.Ego.Config.KitProfiles {
		if pm.Ego.Meta == nil {
			fmt.Printf("%s: %s\n", a.Bold(fmt.Sprintf("%12s", name)),
				a.Red("(metadata not available)"))
			continue
		}

		kits, err := GetKitProfileKits(pm.Ego.Meta, name)
		if err != nil {
			fmt.Printf("%s: %s\n", a.Bold(fmt.Sprintf("%12s", name)),
				a.Red("(not available)"))
			continue
		}

		fmt.Printf("%s: %s %s\n", a.Bold(fmt.Sprintf("%12s", name)),
			pad("kits", 10), a.Cyan(strings.Join(kits, ", ")))
		conflicts := pm.Ego.Meta.KitInfo.KitProfiles[name].Conflicts
		if len(conflicts) > 0 {
			fmt.Printf("%s  %s %s\n", strings.Repeat(" ", 12),
				pad("conflicts", 10), a.Yellow(strings.Join(conflicts, ", ")))
		}
	}
}

func (pm *ProfileManager) Show() {
	a := pm.Ego.Logger.Aurora
	pm.ShortList()
	pm.KitProfilesList()

	for _, specifier := range pm.GetChildren(nil, ProfileFlavor, ProfileMixIn) {
		for _, t := range []ProfileType{ProfileFlavor, ProfileMixIn} {
			inherited := pm.RecursivelyGetChildren(specifier, t)
			if len(inherited) == 0 {
				continue
			}

			pm.header(fmt.Sprintf("All inherited %s from %s %s",
				t.String(), specifier.Spec.Name(), specifier.Spec.Classify().String()))

			for _, n := range inherited {
				parentName := "master profile"
				parentType := "(None)"
				if n.Parent != nil {
					parentName = n.Parent.Spec.Name()
					parentType = strings.TrimSuffix(n.Parent.Spec.Classify().String(), "s")
				}
				fmt.Printf("      %s (from %s %s)\n",
					a.Cyan(fmt.Sprintf("%26s", n.Spec.Name())), parentName, parentType)
			}
		}
	}
	fmt.Println()
}

func (pm *ProfileManager) ShowJson() error {
	out := make(map[string][]map[string]string, 0)
	for _, t := range ValidProfileTypes {
		out[t.String()] = []map[string]string{}
		if t == ProfilePython {
			if pm.Python != "" {
				out[t.String()] = append(out[t.String()],
					map[string]string{"shortname": pm.Python})
			}
			continue
		}
		for _, n := range pm.GetChildren(nil, t) {
			out[t.String()] = append(out[t.String()],
				map[string]string{"shortname": n.Spec.Name()})
		}
	}

	data, err := json.MarshalIndent(out, "", "    ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func (pm *ProfileManager) Get(t ProfileType) {
	if t == ProfilePython {
		fmt.Println(pm.Python)
		return
	}
	names := []string{}
	for _, n := range pm.GetChildren(nil, t) {
		names = append(names, n.Spec.Name())
	}
	fmt.Println(strings.Join(names, " "))
}

func (pm *ProfileManager) ListProfiles(types []ProfileType) {
	a := pm.Ego.Logger.Aurora

	for _, t := range ValidProfileTypes {
		if len(types) > 0 && !slices.Contains(types, t) {
			continue
		}

		active := []string{}
		recursivelyActive := []string{}
		if t == ProfilePython {
			if pm.Python != "" {
				active = append(active, pm.Python)
			}
		} else {
			for _, n := range pm.GetChildren(nil, t) {
				active = append(active, n.Spec.Name())
			}
			for _, n := range pm.RecursivelyGetChildren(nil, t) {
				recursivelyActive = append(recursivelyActive, n.Spec.Name())
			}
		}

		available := pm.List(t)
		pm.header(t.String())

		lpos := 4
		maxpos := 60
		fmt.Print(strings.Repeat(" ", lpos))
		if len(available) == 0 {
			fmt.Println("None available")
			continue
		}

		for idx, x := range available {
			if lpos > maxpos {
				fmt.Print("\n" + strings.Repeat(" ", 4))
				lpos = 4
			}

			var outx string
			if slices.Contains(active, x) {
				outx = a.Bold(a.Cyan(x + "*")).String()
				if t == ProfileArch || t == ProfileBuild {
					outx = "(" + outx + ")"
				}
			} else if slices.Contains(recursivelyActive, x) {
				outx = a.Cyan(x).String()
			} else if strings.Contains(x, ":") {
				outx = a.Underline(x).String()
			} else {
				outx = x
			}

			if idx == 0 || lpos == 4 {
				fmt.Print(outx)
				lpos += len(x)
			} else {
				fmt.Print(", " + outx)
				lpos += len(x) + 2
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

// SetSingleProfile changes the arch, build, subarch, flavor or
// python profile.
func (pm *ProfileManager) SetSingleProfile(t ProfileType, value string) error {
	if t == ProfilePython {
		if err := pm.SetPython(value); err != nil {
			return err
		}
		pm.ShortList()
		fmt.Printf(">>> Set %s to %s.\n", t.String(), value)
		return nil
	}

	if t == ProfileMixIn || t == ProfileOther {
		return fmt.Errorf("profile type %s not valid", t.String())
	}

	available := pm.List(t)
	if !slices.Contains(available, value) {
		return fmt.Errorf("%s %s is not available. Can't set. Available names: %v",
			t.String(), value, available)
	}

	if t == ProfileArch || t == ProfileBuild {
		current := pm.GetChildren(nil, t)
		if len(current) > 0 {
			pm.Ego.Logger.Warning(fmt.Sprintf(
				"Previous value: %s -- typically, user should not change this.",
				current[0].Spec.Name()))
		}
	}

	spec, err := pm.FindPath(t, value)
	if err != nil {
		return err
	}

	err = pm.InsertOrReplaceEntry(t, spec)
	if err != nil {
		return err
	}
	pm.Writeout = true

	if t == ProfileArch {
		pm.SetArch(value)
	}

	pm.ShortList()
	fmt.Printf(">>> Set %s to %s.\n", t.String(), value)
	return nil
}

// ChangeMixIns adds (mixin or +mixin) or removes (-mixin) mix-ins.
func (pm *ProfileManager) ChangeMixIns(mixins []string) error {
	adds := []string{}
	subs := []string{}

	for _, m := range mixins {
		if strings.HasPrefix(m, "-") {
			subs = append(subs, m[1:])
		} else {
			adds = append(adds, strings.TrimPrefix(m, "+"))
		}
	}

	// Only the new mix-ins are validated: it's always possible to
	// remove a mix-in also if it's no longer available.
	valids := pm.List(ProfileMixIn)
	for _, m := range adds {
		if !slices.Contains(valids, m) {
			return fmt.Errorf("%s is not a valid mix-in", m)
		}
	}

	removed := []string{}
	for _, n := range pm.GetChildren(nil, ProfileMixIn) {
		if slices.Contains(subs, n.Spec.Name()) {
			removed = append(removed, n.Spec.Name())
			if err := pm.RemoveName(ProfileMixIn, n.Spec.Name()); err != nil {
				return err
			}
			pm.Writeout = true
		}
	}

	added := []string{}
	alreadyActive := []string{}
	for _, m := range adds {
		isActive := false
		for _, n := range pm.GetChildren(nil, ProfileMixIn) {
			if n.Spec.Name() == m {
				isActive = true
				break
			}
		}
		if isActive {
			alreadyActive = append(alreadyActive, m)
			continue
		}

		spec, err := pm.FindPath(ProfileMixIn, m)
		if err != nil {
			return err
		}
		if err := pm.AppendMixin(spec); err != nil {
			return err
		}
		added = append(added, m)
		pm.Writeout = true
	}

	pm.ShortList()
	for _, m := range subs {
		if !slices.Contains(removed, m) {
			pm.Ego.Logger.Warning(fmt.Sprintf("Mix-in %s not found, not removing.", m))
		}
	}
	for _, m := range alreadyActive {
		pm.Ego.Logger.Warning(fmt.Sprintf("Mix-in %s already active, not adding.", m))
	}
	for _, m := range removed {
		fmt.Printf(">>> Removed %s mix-in.\n", m)
	}
	for _, m := range added {
		fmt.Printf(">>> Added %s mix-in.\n", m)
	}

	return nil
}

// Finalize checks the profiles and writes the master parent file
// if needed.
func (pm *ProfileManager) Finalize() error {
	if pm.IsModified() {
		pm.Writeout = true
	}

	extras := []*ProfileNode{}
	for _, t := range SingleProfileTypes {
		nodes := pm.GetChildren(nil, t)
		if len(nodes) > 1 {
			for _, n := range nodes[1:] {
				pm.Ego.Logger.Warning(fmt.Sprintf(
					"Extra profile of type '%s' defined: '%s'. Will be removed.",
					t.String(), n.Spec.Name()))
			}
			extras = append(extras, nodes[1:]...)
		} else if len(nodes) == 0 {
			pm.Ego.Logger.Warning(fmt.Sprintf("No %s defined. Please set.", t.String()))
		}
	}
	if len(extras) > 0 {
		if err := pm.removeNodes(extras); err != nil {
			return err
		}
		pm.Writeout = true
	}

	if pm.Python == "" {
		pm.Ego.Logger.Warning("No python defined. Please set.")
	}

	if pm.Writeout {
		return pm.Write()
	}
	return nil
}

// RemoveRepoProfiles drops direct parent entries referencing the given repos.
func (pm *ProfileManager) RemoveRepoProfiles(repos []string) error {
	var remove []*ProfileNode
	for _, n := range append(pm.Nodes, pm.PythonNodes...) {
		if slices.Contains(repos, n.Spec.RepoName) {
			remove = append(remove, n)
		}
	}
	if len(remove) == 0 {
		return nil
	}
	return pm.removeNodes(remove)
}

func (pm *ProfileManager) removeNodes(nodes []*ProfileNode) error {
	lines := []string{}
	for _, n := range append(pm.Nodes, pm.PythonNodes...) {
		if slices.Contains(nodes, n) {
			continue
		}
		lines = append(lines, n.Spec.Spec)
	}
	return pm.Reload(lines)
}

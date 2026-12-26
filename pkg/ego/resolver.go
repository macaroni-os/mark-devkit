/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"fmt"
	"sort"

	"github.com/macaroni-os/mark-devkit/pkg/specs"
)

const (
	// Kit defined in the kit_order/kit_settings of the meta-repo.
	KitSourceMeta = "meta"
	// Kit defined in the kit_extras of the meta-repo.
	KitSourceExtra = "extra"
	// Kit defined in extra_kits or loaded from extra_kits_dirs.
	KitSourceCustom = "custom"
)

type EgoKit struct {
	Name          string
	Url           string
	Branch        string
	DefaultBranch string
	CommitSha1    string
	Depth         *int
	Priority      int
	Source        string
	Enabled       bool
	// Describe why the kit is enabled/disabled.
	Reason string
}

type KitsResolution struct {
	Kits     []*EgoKit
	Warnings []string
}

func (r *KitsResolution) GetEnabledKits() []*EgoKit {
	ans := []*EgoKit{}
	for _, k := range r.Kits {
		if k.Enabled {
			ans = append(ans, k)
		}
	}
	return ans
}

func (r *KitsResolution) GetKit(name string) *EgoKit {
	for _, k := range r.Kits {
		if k.Name == name {
			return k
		}
	}
	return nil
}

// GetKitProfileKits returns the list of the kits enabled
// by a kit profile.
func GetKitProfileKits(m *MetaRepoData, name string) ([]string, error) {
	p, ok := m.KitInfo.KitProfiles[name]
	if !ok {
		return nil, fmt.Errorf("kit profile %s not available", name)
	}

	ans := []string{}
	if len(p.Kits) > 0 {
		ans = append(ans, p.Kits...)
	} else if m.HasKit(name + "-kit") {
		ans = append(ans, name+"-kit")
	}
	ans = append(ans, p.Depends...)

	return ans, nil
}

// ResolveKits elaborates the meta-repo metadata and the user
// configuration and returns the list of the kits with the
// enabled/disabled status.
func ResolveKits(c *specs.EgoConfig, m *MetaRepoData) (*KitsResolution, error) {
	ans := &KitsResolution{
		Kits:     []*EgoKit{},
		Warnings: []string{},
	}

	// kit -> profile that requires the kit
	profileKits := make(map[string]string, 0)
	// kit -> profile that conflicts with the kit
	profileConflicts := make(map[string]string, 0)

	for _, pname := range c.KitProfiles {
		kits, err := GetKitProfileKits(m, pname)
		if err != nil {
			return nil, err
		}
		for _, k := range kits {
			if !m.HasKit(k) && c.GetExtraKit(k) == nil {
				return nil, fmt.Errorf("kit %s required by kit profile %s is not available",
					k, pname)
			}
			profileKits[k] = pname
		}
		for _, k := range m.KitInfo.KitProfiles[pname].Conflicts {
			profileConflicts[k] = pname
		}
	}

	for k, pname := range profileConflicts {
		if p, ok := profileKits[k]; ok {
			return nil, fmt.Errorf("kit profile %s requires the kit %s in conflict with kit profile %s",
				p, k, pname)
		}
	}

	// Prepare the ordered list of the kits of the meta-repo
	kits := []string{}
	visited := make(map[string]bool, 0)
	for _, k := range m.KitInfo.KitOrder {
		if !visited[k] {
			kits = append(kits, k)
			visited[k] = true
		}
	}
	extras := []string{}
	for k := range m.KitInfo.KitExtras {
		if !visited[k] {
			extras = append(extras, k)
			visited[k] = true
		}
	}
	sort.Strings(extras)
	kits = append(kits, extras...)

	for _, name := range kits {
		setting, isExtra := m.GetKitSetting(name)
		if setting == nil {
			ans.Warnings = append(ans.Warnings,
				fmt.Sprintf("Kit %s without settings. Ignoring it.", name))
			continue
		}

		if c.GetExtraKit(name) != nil {
			return nil, fmt.Errorf(
				"extra kit %s is already defined in the meta-repo", name)
		}

		kit := &EgoKit{
			Name:          name,
			Url:           setting.Url,
			DefaultBranch: m.GetDefaultBranch(name),
			Priority:      specs.EGO_DEFAULT_KIT_PRIORITY,
			Source:        KitSourceMeta,
			Enabled:       true,
			Reason:        "default",
		}
		if kit.Url == "" {
			kit.Url = c.GetKitUrl(name)
		}
		if setting.Priority != nil {
			kit.Priority = *setting.Priority
		} else if name == "nokit" {
			kit.Priority = -500
		}
		if isExtra {
			kit.Source = KitSourceExtra
			kit.Enabled = false
			kit.Reason = "extra"
		}

		kit.Branch = c.GetKitBranch(name)
		if kit.Branch == "" {
			kit.Branch = kit.DefaultBranch
		}

		pname, requiredByProfile := profileKits[name]
		cname, conflictsWithProfile := profileConflicts[name]

		switch {
		case requiredByProfile && c.IsKitDisabled(name):
			return nil, fmt.Errorf("kit %s required by kit profile %s is disabled",
				name, pname)
		case conflictsWithProfile && c.IsKitEnabled(name):
			return nil, fmt.Errorf("kit %s enabled is in conflict with kit profile %s",
				name, cname)
		case requiredByProfile:
			kit.Enabled = true
			kit.Reason = "profile " + pname
		case conflictsWithProfile:
			kit.Enabled = false
			kit.Reason = "conflict with profile " + cname
		case c.IsKitDisabled(name):
			kit.Enabled = false
			kit.Reason = "user"
		case c.IsKitEnabled(name):
			kit.Enabled = true
			kit.Reason = "user"
		}

		if kit.Enabled && kit.Branch == "" {
			return nil, fmt.Errorf("no branch available for kit %s", name)
		}

		if kit.Branch != "" {
			sha1, depth, err := m.GetKitSha1(name, kit.Branch)
			if err != nil {
				return nil, err
			}
			kit.CommitSha1 = sha1
			kit.Depth = depth
		}

		ans.Kits = append(ans.Kits, kit)
	}

	// Add the custom kits defined by the user
	for _, ekit := range c.GetExtraKits() {
		depth := ekit.Depth
		if depth == nil {
			d := c.GetKitsDepth()
			depth = &d
		}
		kit := &EgoKit{
			Name:       ekit.Name,
			Url:        ekit.Url,
			Branch:     ekit.Branch,
			CommitSha1: ekit.CommitSha1,
			Depth:      depth,
			Priority:   ekit.GetPriority(),
			Source:     KitSourceCustom,
			Enabled:    true,
			Reason:     "user",
		}
		if _, ok := profileConflicts[ekit.Name]; ok || c.IsKitDisabled(ekit.Name) {
			kit.Enabled = false
		}
		ans.Kits = append(ans.Kits, kit)
	}

	// Check for kits enabled/disabled not available.
	for _, k := range append(c.EnabledKits, c.DisabledKits...) {
		if ans.GetKit(k) == nil {
			ans.Warnings = append(ans.Warnings,
				fmt.Sprintf("Kit %s defined in the configuration file is not available.", k))
		}
	}

	return ans, nil
}

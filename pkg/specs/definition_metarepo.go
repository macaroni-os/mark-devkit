/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

// kit-info.json structure
type MetaKitInfo struct {
	KitOrder    []string                  `yaml:"kit_order,omitempty" json:"kit_order,omitempty"`
	KitSettings map[string]MetaKitSetting `yaml:"kit_settings,omitempty" json:"kit_settings,omitempty"`
	ReleaseDefs map[string][]string       `yaml:"release_defs,omitempty" json:"release_defs,omitempty"`
	ReleaseInfo *MetaReleaseInfo          `yaml:"release_info,omitempty" json:"release_info,omitempty"`

	// KitExtras contains the settings of the kits available
	// in the release but not synced by default. These kits are
	// synced only if explicitly enabled by the user or by
	// an enabled kit profile.
	KitExtras map[string]MetaKitSetting `yaml:"kit_extras,omitempty" json:"kit_extras,omitempty"`
	// KitProfiles contains the definition of the profiles
	// of kits that could be enabled by the user.
	KitProfiles map[string]MetaKitProfile `yaml:"kit_profiles,omitempty" json:"kit_profiles,omitempty"`
	// DefaultPythonProfile is the python profile used when it isn't
	// defined in the make.profile/parent file and in the ego config.
	DefaultPythonProfile string `yaml:"default_python_profile,omitempty" json:"default_python_profile,omitempty"`
}

type MetaKitSetting struct {
	// The stability of the branches of the kit (branch -> prime) and
	// the type of the kit (auto or indy). They are ignored by
	// mark-devkit ego but they are needed by the original ego tool
	// (a branch not in stability is missing for it): bump-release
	// must always write them.
	Stability map[string]string `yaml:"stability,omitempty" json:"stability,omitempty"`
	Type      string            `yaml:"type,omitempty" json:"type,omitempty"`
	// Optional fields used by mark-devkit ego.
	Url      string `yaml:"url,omitempty" json:"url,omitempty"`
	Priority *int   `yaml:"priority,omitempty" json:"priority,omitempty"`
}

type MetaKitProfile struct {
	// The list of the kits enabled by the profile. If not defined
	// is used the kit <profile-name>-kit if available.
	Kits []string `yaml:"kits,omitempty" json:"kits,omitempty"`
	// The list of the kits that will be disabled when the
	// profile is enabled.
	Conflicts []string `yaml:"conflicts,omitempty" json:"conflicts,omitempty"`
	// The list of the kits that are needed by the profile and
	// that will be enabled with the profile.
	Depends []string `yaml:"depends,omitempty" json:"depends,omitempty"`
}

// Used by kit-info.json and version.json
type MetaReleaseInfo struct {
	Required []map[string]string `yaml:"required,omitempty" json:"required,omitempty"`
	Version  int                 `yaml:"version,omitempty" json:"version,omitempty"`
}

// kit-sha1.json structure
type MetaKitSha1 struct {
	Kits map[string]map[string]interface{} `yaml:"-,inline" json:"-,inline"`
}

// Instead of directly define the sha1 of a branch
// is possible define the depth and the sha1 together.
// This struct is used as value of the MetaKitSha1 map interface.
type MetaKitShaValue struct {
	Sha1  string `yaml:"sha1,omitempty" json:"sha1,omitempty"`
	Depth *int   `yaml:"depth,omitempty" json:"depth,omitempty"`
}

type KitReleaseSpec struct {
	Release *KitRelease `yaml:"release,omitempty" json:"release,omitempty"`

	File string `yaml:"-" json:"-"`
}

type KitRelease struct {
	Sources []*ReposcanKit   `yaml:"sources,omitempty" json:"sources,omitempty"`
	Target  KitReleaseTarget `yaml:"target,omitempty" json:"target,omitempty"`
	MainKit string           `yaml:"main_kit,omitempty" json:"main_kit,omitempty"`

	// Extras contains the kits of the release not synced by default
	// (kit_extras of the kit-info.json file). They are not added in
	// kit_order and release_defs because the original ego tool uses
	// these fields as the list of the kits to sync and to search for
	// profiles.
	Extras []*ReposcanKit `yaml:"extras,omitempty" json:"extras,omitempty"`
	// KitProfiles and DefaultPythonProfile are written as is
	// in the kit-info.json file.
	KitProfiles          map[string]MetaKitProfile `yaml:"kit_profiles,omitempty" json:"kit_profiles,omitempty"`
	DefaultPythonProfile string                    `yaml:"default_python_profile,omitempty" json:"default_python_profile,omitempty"`
}

type KitReleaseTarget struct {
	Name   string `yaml:"name" json:"name"`
	Url    string `yaml:"url,omitempty" json:"url,omitempty"`
	Branch string `yaml:"branch" json:"branch"`
}

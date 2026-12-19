/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

const (
	// The file of the kits with the paths of the Portage profiles.
	EGO_PROFILES_FILE = "profiles.mark.yaml"
	// The last version of the profiles.mark.yaml file supported.
	EGO_PROFILES_VERSION = 1
)

// The keys supported in the profiles section of the
// profiles.mark.yaml file.
var EgoProfilesKeys = []string{"arch", "build", "flavor", "mix-ins", "python"}

// EgoProfilesSpec is the profiles.mark.yaml file of a kit. It contains
// the directories, relative to the profiles directory of the kit, where
// are available the profiles of every type.
type EgoProfilesSpec struct {
	Version  int               `yaml:"version,omitempty" json:"version,omitempty"`
	Profiles map[string]string `yaml:"profiles,omitempty" json:"profiles,omitempty"`
}

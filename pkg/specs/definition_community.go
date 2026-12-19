/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

const (
	// The file with the kits exposed by a community repository.
	EGO_COMMUNITY_KITS_FILE = "kits.json"
	// The last version of the kits.json file supported.
	EGO_COMMUNITY_VERSION = 1
)

// EgoCommunity is the kits.json file of a community repository.
type EgoCommunity struct {
	Version int `yaml:"version,omitempty" json:"version,omitempty"`
	// The date of the last bump in RFC3339 format.
	BumpDate    string         `yaml:"bump_date,omitempty" json:"bump_date,omitempty"`
	Description string         `yaml:"description,omitempty" json:"description,omitempty"`
	Kits        []*ReposcanKit `yaml:"kits,omitempty" json:"kits,omitempty"`
}

// CommunitySpec is the specfile used by the kit bump-community
// command to generate the kits.json file of a community.
type CommunitySpec struct {
	Community *CommunityRelease `yaml:"community,omitempty" json:"community,omitempty"`

	File string `yaml:"-" json:"-"`
}

type CommunityRelease struct {
	Description string           `yaml:"description,omitempty" json:"description,omitempty"`
	Target      KitReleaseTarget `yaml:"target" json:"target"`
	Kits        []*ReposcanKit   `yaml:"kits,omitempty" json:"kits,omitempty"`
}

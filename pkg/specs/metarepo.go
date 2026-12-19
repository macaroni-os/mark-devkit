/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func NewKitReleaseSpec() *KitReleaseSpec {
	return &KitReleaseSpec{
		Release: &KitRelease{
			Sources: []*ReposcanKit{},
		},
	}
}

func (r *KitReleaseSpec) LoadFile(file string) error {
	// Read specfile
	content, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	return r.LoadYaml(content, file)
}

func (r *KitReleaseSpec) LoadYaml(data []byte, file string) error {
	if err := yaml.Unmarshal(data, r); err != nil {
		return err
	}
	r.File = file
	return nil
}

func (r *KitReleaseSpec) GetSourceKit(name string) *ReposcanKit {
	if len(r.Release.Sources) > 0 {
		for idx := range r.Release.Sources {
			if r.Release.Sources[idx].Name == name {
				return r.Release.Sources[idx]
			}
		}
	}

	return nil
}

// GetAllKits returns the sources and the extra kits of the release.
func (r *KitRelease) GetAllKits() []*ReposcanKit {
	ans := make([]*ReposcanKit, 0, len(r.Sources)+len(r.Extras))
	ans = append(ans, r.Sources...)
	return append(ans, r.Extras...)
}

// Validate checks the extra kits of the release.
func (r *KitRelease) Validate() error {
	names := make(map[string]bool, 0)
	for _, kit := range r.Sources {
		names[kit.Name] = true
	}

	for _, kit := range r.Extras {
		if kit.Name == "" {
			return fmt.Errorf("extra kit without name")
		}
		if kit.Url == "" {
			return fmt.Errorf("extra kit %s without url", kit.Name)
		}
		if kit.Branch == "" {
			return fmt.Errorf("extra kit %s without branch", kit.Name)
		}
		if names[kit.Name] {
			return fmt.Errorf("extra kit %s already defined in the release", kit.Name)
		}
		names[kit.Name] = true
	}

	return nil
}

func (t *KitReleaseTarget) GetTargetKit() (*ReposcanKit, error) {
	ans := &ReposcanKit{
		Name:   t.Name,
		Url:    t.Url,
		Branch: t.Branch,
	}

	if t.Url == "" {
		return nil, fmt.Errorf("Target repo url not present!")
	}

	return ans, nil
}

func (r *KitRelease) GetMainKit() string {
	if r.MainKit == "" {
		return "core-kit"
	}
	return r.MainKit
}

func (r *MetaReleaseInfo) Json() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

func (i *MetaKitInfo) Json() ([]byte, error) {
	return json.MarshalIndent(i, "", "  ")
}

func (i *MetaKitSha1) Json() ([]byte, error) {
	return json.MarshalIndent(i.Kits, "", " ")
}

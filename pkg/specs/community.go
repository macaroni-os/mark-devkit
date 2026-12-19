/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func NewCommunitySpec() *CommunitySpec {
	return &CommunitySpec{
		Community: &CommunityRelease{
			Kits: []*ReposcanKit{},
		},
	}
}

func (s *CommunitySpec) LoadFile(file string) error {
	content, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	return s.LoadYaml(content, file)
}

func (s *CommunitySpec) LoadYaml(data []byte, file string) error {
	if err := yaml.Unmarshal(data, s); err != nil {
		return err
	}
	s.File = file
	return nil
}

func (s *CommunitySpec) Validate() error {
	if s.Community == nil {
		return fmt.Errorf("community section not defined")
	}
	if s.Community.Target.Name == "" {
		return fmt.Errorf("target without name")
	}
	if s.Community.Target.Branch == "" {
		return fmt.Errorf("target without branch")
	}
	if _, err := s.Community.Target.GetTargetKit(); err != nil {
		return err
	}
	return validateCommunityKits(s.Community.Kits)
}

// GetEgoCommunity returns the content of the kits.json
// file without the bump date.
func (s *CommunitySpec) GetEgoCommunity() *EgoCommunity {
	return &EgoCommunity{
		Version:     EGO_COMMUNITY_VERSION,
		Description: s.Community.Description,
		Kits:        s.Community.Kits,
	}
}

func validateCommunityKits(kits []*ReposcanKit) error {
	names := make(map[string]bool, 0)
	for _, kit := range kits {
		if kit.Name == "" {
			return fmt.Errorf("kit without name")
		}
		if kit.Url == "" {
			return fmt.Errorf("kit %s without url", kit.Name)
		}
		if names[kit.Name] {
			return fmt.Errorf("kit %s defined multiple times", kit.Name)
		}
		names[kit.Name] = true
	}
	return nil
}

// LoadEgoCommunity reads and validates the kits.json file
// of a community.
func LoadEgoCommunity(file string) (*EgoCommunity, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	ans := &EgoCommunity{}
	if err = json.Unmarshal(data, ans); err != nil {
		return nil, fmt.Errorf("error on parse file %s: %s", file, err.Error())
	}

	if err = ans.Validate(); err != nil {
		return nil, fmt.Errorf("invalid file %s: %s", file, err.Error())
	}

	return ans, nil
}

func (c *EgoCommunity) Validate() error {
	if c.Version > EGO_COMMUNITY_VERSION {
		return fmt.Errorf(
			"version %d not supported (max %d). Please, upgrade mark-devkit",
			c.Version, EGO_COMMUNITY_VERSION)
	}
	return validateCommunityKits(c.Kits)
}

func (c *EgoCommunity) GetKit(name string) *ReposcanKit {
	for idx := range c.Kits {
		if c.Kits[idx].Name == name {
			return c.Kits[idx]
		}
	}
	return nil
}

func (c *EgoCommunity) Json() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// SameContent returns true if the communities have the same
// content excluding the bump date.
func (c *EgoCommunity) SameContent(o *EgoCommunity) bool {
	c1, c2 := *c, *o
	c1.BumpDate, c2.BumpDate = "", ""
	d1, err1 := c1.Json()
	d2, err2 := c2.Json()
	return err1 == nil && err2 == nil && bytes.Equal(d1, d2)
}

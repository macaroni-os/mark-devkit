/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadEgoProfilesSpec reads and validates the profiles.mark.yaml file.
func LoadEgoProfilesSpec(file string) (*EgoProfilesSpec, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	ans := &EgoProfilesSpec{}
	if err = yaml.Unmarshal(data, ans); err != nil {
		return nil, fmt.Errorf("error on parse file %s: %s", file, err.Error())
	}

	if err = ans.Validate(); err != nil {
		return nil, fmt.Errorf("invalid file %s: %s", file, err.Error())
	}

	return ans, nil
}

// Validate checks the version, the keys and that the same
// directory is not used by multiple keys. The paths are cleaned.
func (s *EgoProfilesSpec) Validate() error {
	if s.Version > EGO_PROFILES_VERSION {
		return fmt.Errorf(
			"version %d not supported (max %d). Please, upgrade mark-devkit",
			s.Version, EGO_PROFILES_VERSION)
	}

	keys := []string{}
	for k := range s.Profiles {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	paths := make(map[string]string, 0)
	for _, k := range keys {
		if !slices.Contains(EgoProfilesKeys, k) {
			return fmt.Errorf("key %s not supported. Valid keys: %v", k, EgoProfilesKeys)
		}
		if s.Profiles[k] == "" {
			return fmt.Errorf("key %s without path", k)
		}
		p := filepath.Clean(s.Profiles[k])
		if filepath.IsAbs(p) || p == ".." || strings.HasPrefix(p, "../") {
			return fmt.Errorf("path %s of key %s must be relative to the profiles directory",
				s.Profiles[k], k)
		}
		if other, ok := paths[p]; ok {
			return fmt.Errorf("keys %s and %s use the same directory %s", other, k, p)
		}
		paths[p] = k
		s.Profiles[k] = p
	}

	return nil
}

// GetPath returns the directory of the profiles of the
// type in input or an empty string.
func (s *EgoProfilesSpec) GetPath(key string) string {
	return s.Profiles[key]
}

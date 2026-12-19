/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/macaroni-os/mark-devkit/pkg/specs"
)

// MetaRepoData contains the metadata of the meta-repo
// (kit-info.json, kit-sha1.json, version.json).
type MetaRepoData struct {
	Dir     string
	KitInfo *specs.MetaKitInfo
	KitSha1 map[string]map[string]interface{}
	Version *specs.MetaReleaseInfo
}

func NewMetaRepoData(dir string) *MetaRepoData {
	return &MetaRepoData{
		Dir:     dir,
		KitInfo: &specs.MetaKitInfo{},
		KitSha1: make(map[string]map[string]interface{}, 0),
		Version: &specs.MetaReleaseInfo{},
	}
}

func MetadataExists(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "kit-info.json"))
	return err == nil
}

// LoadMetaRepoData reads the metadata files from the
// directory in input.
func LoadMetaRepoData(dir string) (*MetaRepoData, error) {
	ans := NewMetaRepoData(dir)

	if !MetadataExists(dir) {
		return nil, fmt.Errorf("meta-repo metadata not found on directory %s", dir)
	}

	err := loadJsonFile(filepath.Join(dir, "kit-info.json"), ans.KitInfo)
	if err != nil {
		return nil, err
	}

	err = loadJsonFile(filepath.Join(dir, "kit-sha1.json"), &ans.KitSha1)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	err = loadJsonFile(filepath.Join(dir, "version.json"), ans.Version)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	return ans, nil
}

func loadJsonFile(file string, obj interface{}) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	if err = json.Unmarshal(data, obj); err != nil {
		return fmt.Errorf("error on parse file %s: %s", file, err.Error())
	}
	return nil
}

// GetKitSetting returns the settings of the kit from the
// kit_settings or kit_extras maps.
func (m *MetaRepoData) GetKitSetting(kit string) (*specs.MetaKitSetting, bool) {
	if s, ok := m.KitInfo.KitSettings[kit]; ok {
		return &s, false
	}
	if s, ok := m.KitInfo.KitExtras[kit]; ok {
		return &s, true
	}
	return nil, false
}

func (m *MetaRepoData) IsExtraKit(kit string) bool {
	_, ok := m.KitInfo.KitExtras[kit]
	return ok
}

func (m *MetaRepoData) HasKit(kit string) bool {
	s, _ := m.GetKitSetting(kit)
	return s != nil
}

// GetDefaultBranch returns the default branch of the kit: the
// first branch of release_defs or the only branch of kit-sha1.json.
// The stability field of the kit settings is ignored: it's written
// only for the original ego tool.
func (m *MetaRepoData) GetDefaultBranch(kit string) string {
	if branches, ok := m.KitInfo.ReleaseDefs[kit]; ok && len(branches) > 0 {
		return branches[0]
	}

	if branches := m.GetKitBranches(kit); len(branches) == 1 {
		return branches[0]
	}

	return ""
}

// GetKitSha1 returns the sha1 and the depth (if defined)
// of the branch of the kit from the kit-sha1.json data.
func (m *MetaRepoData) GetKitSha1(kit, branch string) (string, *int, error) {
	branches, ok := m.KitSha1[kit]
	if !ok {
		return "", nil, nil
	}
	v, ok := branches[branch]
	if !ok {
		return "", nil, nil
	}

	switch val := v.(type) {
	case string:
		return val, nil, nil
	case map[string]interface{}:
		sha1, _ := val["sha1"].(string)
		var depth *int
		if d, ok := val["depth"].(float64); ok {
			di := int(d)
			depth = &di
		}
		return sha1, depth, nil
	default:
		return "", nil, fmt.Errorf("invalid kit-sha1 value for kit %s branch %s",
			kit, branch)
	}
}

// GetKitBranches returns the branches of the kit available
// in the kit-sha1.json file.
func (m *MetaRepoData) GetKitBranches(kit string) []string {
	ans := []string{}
	if branches, ok := m.KitSha1[kit]; ok {
		for b := range branches {
			ans = append(ans, b)
		}
	}
	sort.Strings(ans)
	return ans
}

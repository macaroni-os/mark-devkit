/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/ini.v1"
	"gopkg.in/yaml.v3"
)

func NewEgoConfig() *EgoConfig {
	return &EgoConfig{
		KitsBranches: make(map[string]string, 0),
		DisabledKits: []string{},
		EnabledKits:  []string{},
		KitProfiles:  []string{},
		ExtraKits:    []*ReposcanKit{},
		Format:       EGO_CONFIG_FORMAT_YAML,
		RootPath:     "/",
	}
}

// LoadEgoConfig loads the ego configuration. If the file is empty
// the configuration is loaded from /etc/mark-ego.yml if available
// or from the legacy /etc/ego.conf file. If both files are not present
// it's returned a configuration with the default values.
func LoadEgoConfig(file, rootPath string) (*EgoConfig, error) {
	if rootPath == "" {
		rootPath = "/"
	}

	if file == "" {
		markConfig := JoinRootPath(rootPath, EGO_MARK_CONFIG_FILE)
		legacyConfig := JoinRootPath(rootPath, EGO_LEGACY_CONFIG_FILE)
		if _, err := os.Stat(markConfig); err == nil {
			file = markConfig
		} else if _, err := os.Stat(legacyConfig); err == nil {
			file = legacyConfig
		}
	}

	var ans *EgoConfig
	var err error
	switch {
	case file == "":
		ans = NewEgoConfig()
		ans.File = JoinRootPath(rootPath, EGO_MARK_CONFIG_FILE)
	case strings.HasSuffix(file, ".yml") || strings.HasSuffix(file, ".yaml"):
		ans, err = loadEgoYamlConfig(file)
	default:
		ans, err = loadEgoIniConfig(file)
	}
	if err != nil {
		return nil, err
	}
	ans.RootPath = rootPath
	if err := ans.loadExtraKitsDirs(); err != nil {
		return nil, err
	}

	return ans, nil
}

func loadEgoYamlConfig(file string) (*EgoConfig, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	ans := NewEgoConfig()
	if err := yaml.Unmarshal(content, ans); err != nil {
		return nil, fmt.Errorf("error on parse file %s: %s", file, err.Error())
	}
	if ans.KitsBranches == nil {
		ans.KitsBranches = make(map[string]string, 0)
	}
	ans.File = file
	ans.Format = EGO_CONFIG_FORMAT_YAML

	for idx, ekit := range ans.ExtraKits {
		if ekit == nil || ekit.Name == "" {
			return nil, fmt.Errorf("extra kit with index %d without name", idx)
		}
		if ekit.Url == "" {
			return nil, fmt.Errorf("extra kit %s without url", ekit.Name)
		}
	}

	return ans, nil
}

func (c *EgoConfig) loadExtraKitsDirs() error {
	dirs := c.ExtraKitsDirs
	if len(dirs) == 0 {
		dirs = []string{EGO_DEFAULT_EXTRA_KITS_DIR}
	}

	sources := make(map[string]string)
	for _, kit := range c.ExtraKits {
		if previous, ok := sources[kit.Name]; ok {
			return fmt.Errorf("%s: extra kit %q already defined in %s", c.File, kit.Name, previous)
		}
		sources[kit.Name] = c.File
	}

	for _, dir := range dirs {
		dir = JoinRootPath(c.RootPath, filepath.Join("/", dir))
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".yml") && !strings.HasSuffix(entry.Name(), ".yaml") {
				continue
			}
			file := filepath.Join(dir, entry.Name())
			// Follow the symlinks: they are common in the .d directories.
			info, err := os.Stat(file)
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				continue
			}
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			var kit ReposcanKit
			if err := yaml.Unmarshal(data, &kit); err != nil {
				return fmt.Errorf("error on parse file %s: %w", file, err)
			}
			if !IsValidKitName(kit.Name) {
				return fmt.Errorf("%s: invalid extra kit name %q", file, kit.Name)
			}
			if kit.Url == "" {
				return fmt.Errorf("%s: extra kit %s without url", file, kit.Name)
			}
			if previous, ok := sources[kit.Name]; ok {
				return fmt.Errorf("%s: extra kit %q already defined in %s", file, kit.Name, previous)
			}
			sources[kit.Name] = file
			c.extraKitsFromDirs = append(c.extraKitsFromDirs, &kit)
		}
	}
	return nil
}

func loadEgoIniConfig(file string) (*EgoConfig, error) {
	cfg, err := ini.Load(file)
	if err != nil {
		return nil, fmt.Errorf("error on parse file %s: %s", file, err.Error())
	}

	ans := NewEgoConfig()
	ans.File = file
	ans.Format = EGO_CONFIG_FORMAT_INI

	global := cfg.Section("global")
	ans.Release = global.Key("release").String()
	ans.MetaRepoUrl = global.Key("meta_repo_url").String()
	ans.MetaRepoPath = global.Key("meta_repo_path").String()
	ans.SyncBaseUrl = global.Key("sync_base_url").String()
	ans.KitsPath = global.Key("kits_path").String()
	ans.ReposConfPath = global.Key("repos_conf_path").String()
	ans.PythonProfile = global.Key("python_kit_profile").String()
	ans.SyncUser = global.Key("sync_user").String()
	if global.HasKey("kits_depth") {
		depth, err := strconv.Atoi(global.Key("kits_depth").String())
		if err != nil {
			return nil, fmt.Errorf("invalid kits_depth value on file %s: %s",
				file, err.Error())
		}
		ans.KitsDepth = &depth
	}

	if cfg.HasSection("kits") {
		for _, key := range cfg.Section("kits").Keys() {
			if key.String() == "skip" {
				ans.DisabledKits = append(ans.DisabledKits, key.Name())
			} else {
				ans.KitsBranches[key.Name()] = key.String()
			}
		}
	}

	return ans, nil
}

// Write the configuration to the config file. This is supported only
// for the YAML format.
func (c *EgoConfig) Write() error {
	if c.Format != EGO_CONFIG_FORMAT_YAML {
		return fmt.Errorf(
			"the update of the config file %s is supported only with YAML format (%s). "+
				"Run 'mark-devkit ego config migrate' to convert it",
			c.File, EGO_MARK_CONFIG_FILE)
	}

	data, err := c.Yaml()
	if err != nil {
		return err
	}

	return os.WriteFile(c.File, data, 0644)
}

func (c *EgoConfig) Yaml() ([]byte, error) {
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(c); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (c *EgoConfig) GetRelease() string {
	if c.Release == "" {
		return EGO_DEFAULT_RELEASE
	}
	return c.Release
}

func (c *EgoConfig) GetSyncBaseUrl() string {
	if os.Getenv("EGO_SYNC_BASE_URL") != "" {
		return os.Getenv("EGO_SYNC_BASE_URL")
	}
	if c.SyncBaseUrl != "" {
		return c.SyncBaseUrl
	}
	// If the meta-repo url is defined I try to use the same base url.
	if c.MetaRepoUrl != "" && !c.IsLocalMeta() {
		idx := strings.LastIndex(strings.TrimSuffix(c.MetaRepoUrl, "/"), "/")
		if idx > 0 {
			return c.MetaRepoUrl[:idx] + "/{repo}"
		}
	}
	return EGO_DEFAULT_SYNC_BASE_URL
}

func (c *EgoConfig) GetKitUrl(kit string) string {
	return strings.ReplaceAll(c.GetSyncBaseUrl(), "{repo}", kit)
}

func (c *EgoConfig) GetMetaRepoUrl() string {
	if c.MetaRepoUrl != "" {
		return c.MetaRepoUrl
	}
	return c.GetKitUrl("meta-repo")
}

// IsLocalMeta returns true if the meta-repo url points to
// a directory of the local filesystem.
func (c *EgoConfig) IsLocalMeta() bool {
	return strings.HasPrefix(c.MetaRepoUrl, "/") ||
		strings.HasPrefix(c.MetaRepoUrl, "file://")
}

// GetLocalMetadataDir returns the directory with the metadata
// files (kit-info.json, kit-sha1.json, etc.) when the meta-repo
// url points to the local filesystem. The url could be the path
// of the meta-repo directory or directly of the metadata directory.
func (c *EgoConfig) GetLocalMetadataDir() string {
	dir := JoinRootPath(c.RootPath, strings.TrimPrefix(c.MetaRepoUrl, "file://"))
	if _, err := os.Stat(filepath.Join(dir, "metadata", "kit-info.json")); err == nil {
		return filepath.Join(dir, "metadata")
	}
	return dir
}

func (c *EgoConfig) GetMetadataDir() string {
	if c.IsLocalMeta() {
		return c.GetLocalMetadataDir()
	}
	return filepath.Join(c.GetMetaRepoPath(), "metadata")
}

func (c *EgoConfig) GetMetaRepoPath() string {
	if c.MetaRepoPath == "" {
		return JoinRootPath(c.RootPath, EGO_DEFAULT_META_REPO_PATH)
	}
	return JoinRootPath(c.RootPath, c.MetaRepoPath)
}

func (c *EgoConfig) GetKitsRoot() string {
	kitsPath := c.KitsPath
	if kitsPath == "" {
		kitsPath = EGO_DEFAULT_KITS_PATH
	}
	if strings.HasPrefix(kitsPath, "/") {
		return JoinRootPath(c.RootPath, kitsPath)
	}
	return filepath.Join(c.GetMetaRepoPath(), kitsPath)
}

// GetExtraKitsRoot returns the directory of the custom kits
// defined in the extra_kits option.
func (c *EgoConfig) GetExtraKitsRoot() string {
	extraKitsPath := c.ExtraKitsPath
	if extraKitsPath == "" {
		extraKitsPath = EGO_DEFAULT_EXTRA_KITS_PATH
	}
	if strings.HasPrefix(extraKitsPath, "/") {
		return JoinRootPath(c.RootPath, extraKitsPath)
	}
	return filepath.Join(c.GetMetaRepoPath(), extraKitsPath)
}

// GetUnprefixedKitsRoot returns the kits root path without
// the ROOT prefix. This is the path used in the repos.conf files.
func (c *EgoConfig) GetUnprefixedKitsRoot() string {
	return c.unprefixPath(c.GetKitsRoot())
}

// GetUnprefixedExtraKitsRoot returns the custom kits root path
// without the ROOT prefix.
func (c *EgoConfig) GetUnprefixedExtraKitsRoot() string {
	return c.unprefixPath(c.GetExtraKitsRoot())
}

func (c *EgoConfig) unprefixPath(p string) string {
	root := filepath.Clean(c.RootPath)
	if root != "/" && strings.HasPrefix(p, root) {
		p = p[len(root):]
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return p
}

func (c *EgoConfig) GetKitsDepth() int {
	if c.KitsDepth == nil {
		return EGO_DEFAULT_KITS_DEPTH
	}
	return *c.KitsDepth
}

// GetSyncJobs returns the number of kits synced in parallel.
func (c *EgoConfig) GetSyncJobs() int {
	if c.SyncJobs <= 0 {
		return 1
	}
	return c.SyncJobs
}

func (c *EgoConfig) GetReposConfPath() string {
	if c.ReposConfPath == "" {
		return JoinRootPath(c.RootPath, EGO_DEFAULT_REPOS_CONF_PATH)
	}
	return JoinRootPath(c.RootPath, c.ReposConfPath)
}

func (c *EgoConfig) GetMakeProfileDir() string {
	return JoinRootPath(c.RootPath, "/etc/portage/make.profile")
}

// GetMainRepo returns the name of the main repository used as
// main-repo in repos.conf and as the source of the arch profiles.
func (c *EgoConfig) GetMainRepo() string {
	if c.MainRepo == "" {
		return EGO_DEFAULT_MAIN_REPO
	}
	return c.MainRepo
}

// GetProfilesRepos returns the kits where are read the profiles:
// the main repository and the kits of the profiles_repos option.
func (c *EgoConfig) GetProfilesRepos() []string {
	ans := []string{c.GetMainRepo()}
	for _, r := range c.ProfilesRepos {
		if r != "" && !slices.Contains(ans, r) {
			ans = append(ans, r)
		}
	}
	return ans
}

func (c *EgoConfig) GetSyncUser() string {
	if c.SyncUser == "" {
		return EGO_DEFAULT_SYNC_USER
	}
	return c.SyncUser
}

// GetKitBranch returns the branch of the kit defined by the user
// or an empty string.
func (c *EgoConfig) GetKitBranch(kit string) string {
	if c.KitsBranches == nil {
		return ""
	}
	return c.KitsBranches[kit]
}

func (c *EgoConfig) IsKitDisabled(kit string) bool {
	return slices.Contains(c.DisabledKits, kit)
}

func (c *EgoConfig) IsKitEnabled(kit string) bool {
	return slices.Contains(c.EnabledKits, kit)
}

func (c *EgoConfig) IsKitProfileEnabled(p string) bool {
	return slices.Contains(c.KitProfiles, p)
}

func (c *EgoConfig) GetExtraKits() []*ReposcanKit {
	return slices.Concat(c.ExtraKits, c.extraKitsFromDirs)
}

func (c *EgoConfig) GetExtraKit(name string) *ReposcanKit {
	for _, kits := range [][]*ReposcanKit{c.ExtraKits, c.extraKitsFromDirs} {
		for _, kit := range kits {
			if kit.Name == name {
				return kit
			}
		}
	}
	return nil
}

// AddExtraKit adds a custom kit to the extra_kits list.
func (c *EgoConfig) AddExtraKit(kit *ReposcanKit) error {
	if kit.Name == "" {
		return fmt.Errorf("invalid extra kit without name")
	}
	if kit.Url == "" {
		return fmt.Errorf("extra kit %s without url", kit.Name)
	}
	if c.GetExtraKit(kit.Name) != nil {
		return fmt.Errorf("extra kit %s already present", kit.Name)
	}
	c.ExtraKits = append(c.ExtraKits, kit)
	return nil
}

// RemoveExtraKit removes a custom kit from the extra_kits list.
func (c *EgoConfig) RemoveExtraKit(name string) error {
	idx := slices.IndexFunc(c.ExtraKits, func(kit *ReposcanKit) bool { return kit.Name == name })
	if idx < 0 {
		if c.GetExtraKit(name) != nil {
			return fmt.Errorf("extra kit %s is defined in extra_kits_dirs; edit its .yml file", name)
		}
		return fmt.Errorf("extra kit %s not present", name)
	}
	c.ExtraKits = slices.Delete(c.ExtraKits, idx, idx+1)
	// Drop the kit from the enabled/disabled lists too.
	c.EnabledKits = slices.DeleteFunc(c.EnabledKits,
		func(k string) bool { return k == name })
	c.DisabledKits = slices.DeleteFunc(c.DisabledKits,
		func(k string) bool { return k == name })
	return nil
}

func (c *EgoConfig) GetCommunity(name string) *ReposcanKit {
	for idx := range c.CommunitiesKits {
		if c.CommunitiesKits[idx].Name == name {
			return c.CommunitiesKits[idx]
		}
	}
	return nil
}

// AddCommunity adds a community to the communities_kits list.
func (c *EgoConfig) AddCommunity(community *ReposcanKit) error {
	if community.Name == "" {
		return fmt.Errorf("invalid community without name")
	}
	if community.Url == "" {
		return fmt.Errorf("community %s without url", community.Name)
	}
	if c.GetCommunity(community.Name) != nil {
		return fmt.Errorf("community %s already present", community.Name)
	}
	for _, cc := range c.CommunitiesKits {
		if cc.Url == community.Url {
			return fmt.Errorf("community url %s already present with name %s",
				community.Url, cc.Name)
		}
	}
	c.CommunitiesKits = append(c.CommunitiesKits, community)
	return nil
}

// RemoveCommunity removes a community from the communities_kits list.
// The extra kits added from the community are not removed.
func (c *EgoConfig) RemoveCommunity(name string) error {
	if c.GetCommunity(name) == nil {
		return fmt.Errorf("community %s not present", name)
	}
	c.CommunitiesKits = slices.DeleteFunc(c.CommunitiesKits,
		func(k *ReposcanKit) bool { return k.Name == name })
	return nil
}

// GetCommunitiesRoot returns the directory where are cloned
// the repositories of the communities.
func (c *EgoConfig) GetCommunitiesRoot() string {
	return JoinRootPath(c.RootPath, EGO_DEFAULT_COMMUNITIES_PATH)
}

func (c *EgoConfig) EnableKit(kit string) {
	c.DisabledKits = slices.DeleteFunc(c.DisabledKits,
		func(k string) bool { return k == kit })
	if !c.IsKitEnabled(kit) {
		c.EnabledKits = append(c.EnabledKits, kit)
	}
}

func (c *EgoConfig) DisableKit(kit string) {
	c.EnabledKits = slices.DeleteFunc(c.EnabledKits,
		func(k string) bool { return k == kit })
	if !c.IsKitDisabled(kit) {
		c.DisabledKits = append(c.DisabledKits, kit)
	}
}

func (c *EgoConfig) EnableKitProfile(p string) {
	if !c.IsKitProfileEnabled(p) {
		c.KitProfiles = append(c.KitProfiles, p)
	}
}

func (c *EgoConfig) DisableKitProfile(p string) {
	c.KitProfiles = slices.DeleteFunc(c.KitProfiles,
		func(k string) bool { return k == p })
}

// JoinRootPath joins the root path with the path ignoring
// the leading "/" of the second component.
// IsValidKitName returns true if the name of the kit can be used
// as a file name (no path separators or relative paths).
func IsValidKitName(name string) bool {
	return filepath.IsLocal(name) && filepath.Base(name) == name && name != "."
}

func JoinRootPath(root, p string) string {
	if root == "" || root == "/" {
		return filepath.Clean(p)
	}
	return filepath.Join(root, strings.TrimPrefix(p, "/"))
}

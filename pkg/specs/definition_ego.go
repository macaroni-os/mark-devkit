/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

const (
	EGO_MARK_CONFIG_FILE   = "/etc/mark-ego.yml"
	EGO_LEGACY_CONFIG_FILE = "/etc/ego.conf"

	EGO_CONFIG_FORMAT_YAML = "yaml"
	EGO_CONFIG_FORMAT_INI  = "ini"

	EGO_DEFAULT_RELEASE         = "mark-iii"
	EGO_DEFAULT_SYNC_BASE_URL   = "https://github.com/macaroni-os/{repo}"
	EGO_DEFAULT_META_REPO_PATH  = "/var/git/meta-repo"
	EGO_DEFAULT_KITS_PATH       = "kits"
	EGO_DEFAULT_EXTRA_KITS_PATH = "/var/git/extra-kits"
	EGO_DEFAULT_EXTRA_KITS_DIR  = "/etc/macaroni/mark-extra-kits.d"
	EGO_DEFAULT_KITS_DEPTH      = 2
	EGO_DEFAULT_REPOS_CONF_PATH = "/etc/portage/repos.conf"
	EGO_DEFAULT_MAIN_REPO       = "core-kit"
	EGO_DEFAULT_PYTHON_PROFILE  = "mark"
	EGO_DEFAULT_SYNC_USER       = "portage"
	EGO_DEFAULT_KIT_PRIORITY    = 1
)

// Directory where are cloned the repositories of the
// communities_kits option.
const EGO_DEFAULT_COMMUNITIES_PATH = "/var/git/communities"

// EgoConfig contains the configuration used by the
// mark-devkit ego command. It's loaded from the file /etc/mark-ego.yml
// or as fallback from the legacy /etc/ego.conf file.
type EgoConfig struct {
	Release      string `yaml:"release,omitempty" json:"release,omitempty"`
	MetaRepoUrl  string `yaml:"meta_repo_url,omitempty" json:"meta_repo_url,omitempty"`
	MetaRepoPath string `yaml:"meta_repo_path,omitempty" json:"meta_repo_path,omitempty"`
	SyncBaseUrl  string `yaml:"sync_base_url,omitempty" json:"sync_base_url,omitempty"`
	KitsPath     string `yaml:"kits_path,omitempty" json:"kits_path,omitempty"`
	KitsDepth    *int   `yaml:"kits_depth,omitempty" json:"kits_depth,omitempty"`
	// Number of kits synced in parallel.
	SyncJobs int `yaml:"sync_jobs,omitempty" json:"sync_jobs,omitempty"`
	// Directory of the custom kits (extra_kits). A relative path
	// is relative to the meta-repo path.
	ExtraKitsPath string `yaml:"extra_kits_path,omitempty" json:"extra_kits_path,omitempty"`
	// Path of the directory with the repos.conf files of Portage.
	ReposConfPath string `yaml:"repos_conf_path,omitempty" json:"repos_conf_path,omitempty"`
	// Name of the main repository (main-repo of Portage and the
	// kit with the arch profiles).
	MainRepo string `yaml:"main_repo,omitempty" json:"main_repo,omitempty"`
	// The kits, in addition to the main repository, where are read
	// the profiles (profiles.mark.yaml file).
	ProfilesRepos []string `yaml:"profiles_repos,omitempty" json:"profiles_repos,omitempty"`
	// Default python profile used when it isn't defined in the
	// make.profile/parent file.
	PythonProfile string `yaml:"python_profile,omitempty" json:"python_profile,omitempty"`
	SyncUser      string `yaml:"sync_user,omitempty" json:"sync_user,omitempty"`

	// Override the default branch of the kits.
	KitsBranches map[string]string `yaml:"kits_branches,omitempty" json:"kits_branches,omitempty"`
	// List of the kits of the release to disable.
	DisabledKits []string `yaml:"disabled_kits,omitempty" json:"disabled_kits,omitempty"`
	// List of the extra kits of the release (kit_extras) to enable.
	EnabledKits []string `yaml:"enabled_kits,omitempty" json:"enabled_kits,omitempty"`
	// List of the kit profiles (kit_profiles) to enable.
	KitProfiles []string `yaml:"kit_profiles,omitempty" json:"kit_profiles,omitempty"`
	// List of custom kits not available in the meta-repo. If the depth
	// of the kit is not defined it is used the kits_depth option.
	ExtraKits []*ReposcanKit `yaml:"extra_kits,omitempty" json:"extra_kits,omitempty"`
	// Directories with individual extra kit definitions (*.yml, *.yaml).
	ExtraKitsDirs []string `yaml:"extra_kits_dirs,omitempty" json:"extra_kits_dirs,omitempty"`
	// List of the repositories with the kits exposed by a community
	// (kits.json file) that could be added in the extra_kits option.
	CommunitiesKits []*ReposcanKit `yaml:"communities_kits,omitempty" json:"communities_kits,omitempty"`

	File     string `yaml:"-" json:"-"`
	Format   string `yaml:"-" json:"-"`
	RootPath string `yaml:"-" json:"-"`

	extraKitsFromDirs []*ReposcanKit
}

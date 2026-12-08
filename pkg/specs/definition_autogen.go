/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

const (
	GeneratorBuiltinDirListing = "builtin-dirlisting"
	GeneratorBuiltinForgejo    = "builtin-forgejo"
	GeneratorBuiltinGitub      = "builtin-github"
	GeneratorBuiltinGitlab     = "builtin-gitlab"
	GeneratorBuiltinNoop       = "builtin-noop"
	GeneratorBuiltinPypi       = "builtin-pypi"
	GeneratorBuiltinJson       = "builtin-json"
	GeneratorBuiltinRss        = "builtin-rss"

	GeneratorCustom = "custom"

	TmplEngineHelm   = "helm"
	TmplEnginePongo2 = "pongo2"
	TmplEngineJ2cli  = "j2cli"

	ExtensionCustom        = "custom"
	ExtensionGolang        = "golang"
	ExtensionRust          = "rust"
	ExtensionGitSubmodules = "git-submodules"

	NotifyDiscord = "discord"

	DefinitionGlobalKey = "global_settings"
)

type AutogenSpec struct {
	File string `json:"-" yaml:"-"`

	Version     string                        `json:"version,omitempty" yaml:"version,omitempty"`
	Definitions map[string]*AutogenDefinition `json:"-,inline" yaml:"-,inline"`
}

type AutogenDefinition struct {
	TemplateEngine *AutogenTemplateEngine    `json:"template,omitempty" yaml:"template,omitempty"`
	Generator      string                    `json:"generator,omitempty" yaml:"generator,omitempty"`
	GeneratorOpts  map[string]string         `json:"generator_opts,omitempty" yaml:"generator_opts,omitempty"`
	Defaults       *AutogenAtom              `json:"defaults,omitempty" yaml:"defaults,omitempty"`
	Packages       []map[string]*AutogenAtom `json:"packages,omitempty" yaml:"packages,omitempty"`

	Extensions map[string]*AutogenExtension `json:"extensions_defs,omitempty" yaml:"extensions_defs,omitempty"`
	MinVersion string                       `json:"markdevkit_min_version,omitempty" yaml:"markdevkit_min_version,omitempty"`
}

type AutogenExtension struct {
	Name    string            `json:"name" yaml:"name"`
	Options map[string]string `json:"opts,omitempty" yaml:"opts,omitempty"`
}

type AutogenArtefact struct {
	Use    string            `json:"use,omitempty" yaml:"use,omitempty"`
	SrcUri []string          `json:"src_uri" yaml:"src_uri"`
	Name   string            `json:"name" yaml:"name"`
	Hashes map[string]string `json:"hashes,omitempty" yaml:"hashes,omitempty"`
	Local  *bool             `json:"local,omitempty" yaml:"local,omitempty"`
}

type AutogenAtom struct {
	Name              string                  `json:"-" yaml:"-"`
	Tarball           string                  `json:"tarball,omitempty" yaml:"tarball,omitempty"`
	Github            *AutogenGithubProps     `json:"github,omitempty" yaml:"github,omitempty"`
	Forgejo           *AutogenGithubProps     `json:"forgejo,omitempty" yaml:"forgejo,omitempty"`
	Gitlab            *AutogenGithubProps     `json:"gitlab,omitempty" yaml:"gitlab,omitempty"`
	Dir               *AutogenDirlistingProps `json:"dir,omitempty" yaml:"dir,omitempty"`
	Rss               *AutogenRssProps        `json:"rss,omitempty" yaml:"rss,omitempty"`
	Python            *AutogenPythonOpts      `json:"-,inline" yaml:"-,inline"`
	Json              *AutogenJsonProps       `json:"json,omitempty" yaml:"json,omitempty"`
	Vars              map[string]interface{}  `json:"vars,omitempty" yaml:"vars,omitempty"`
	Category          string                  `json:"category,omitempty" yaml:"category,omitempty"`
	OverrideUserAgent string                  `json:"override_user_agent,omitempty" yaml:"override_user_agent,omitempty"`

	Template string `json:"template,omitempty" yaml:"template,omitempty"`
	FilesDir string `json:"files_dir,omitempty" yaml:"files_dir,omitempty"`

	Extensions []string        `json:"extensions,omitempty" yaml:"extensions,omitempty"`
	Assets     []*AutogenAsset `json:"assets,omitempty" yaml:"assets,omitempty"`

	Transforms    []*AutogenTransform `json:"transform,omitempty" yaml:"transform,omitempty"`
	Excludes      []string            `json:"exclude,omitempty" yaml:"exclude,omitempty"`
	Selector      []string            `json:"selector,omitempty" yaml:"selector,omitempty"`
	Selector4Slot *bool               `json:"selector4slot,omitempty" yaml:"selector4slot,omitempty"`

	IgnoreArtefacts *bool `json:"ignore_artefacts,omitempty" yaml:"ignore_artefacts,omitempty"`

	Revision *int `json:"revision,omitempty" yaml:"revision,omitempty"`
}

type AutogenPythonOpts struct {
	PythonCompat         string              `json:"python_compat,omitempty" yaml:"python_compat,omitempty"`
	PythonRequiresIgnore string              `json:"python_requires_ignore,omitempty" yaml:"python_requires_ignore,omitempty"`
	DepsIgnore           []string            `json:"pydeps_ignore,omitempty" yaml:"pydeps_ignore,omitempty"`
	PypiName             string              `json:"pypi_name,omitempty" yaml:"pypi_name,omitempty"`
	Pydeps               map[string][]string `json:"pydeps,omitempty" yaml:"pydeps,omitempty"`
}

type AutogenAsset struct {
	Use     string `json:"use,omitempty" yaml:"use,omitempty"`
	Name    string `json:"name,omitempty" yaml:"name,omitempty"`
	Matcher string `json:"matcher,omitempty" yaml:"matcher,omitempty"`
	Prefix  string `json:"prefix,omitempty" yaml:"prefix,omitempty"`
	Url     string `json:"url,omitempty" yaml:"url,omitempty"`
	Local   *bool  `json:"local,omitempty" yaml:"local,omitempty"`
}

type AutogenTransform struct {
	Kind    string `json:"kind,omitempty" yaml:"kind,omitempty"`
	Match   string `json:"match,omitempty" yaml:"match,omitempty"`
	Replace string `json:"replace,omitempty" yaml:"replace,omitempty"`
}

type AutogenTemplateEngine struct {
	Engine string   `json:"engine,omitempty" yaml:"engine,omitempty"`
	Opts   []string `json:"opts,omitempty" yaml:"opts,omitempty"`
}

type AutogenGithubProps struct {
	User  string `json:"user,omitempty" yaml:"user,omitempty"`
	Repo  string `json:"repo,omitempty" yaml:"repo,omitempty"`
	Query string `json:"query,omitempty" yaml:"query,omitempty"`
	Match string `json:"match,omitempty" yaml:"match,omitempty"`

	// Release options
	IgnoreTags   *bool `json:"ignore_tags,omitempty" yaml:"ignore_tags,omitempty"`
	Experimental *bool `json:"experimental,omitempty" yaml:"experimental,omitempty"`

	PerPage  *int `json:"per_page,omitempty" yaml:"per_page,omitempty"`
	Page     *int `json:"page,omitempty" yaml:"page,omitempty"`
	NumPages *int `json:"num_pages,omitempty" yaml:"num_pages,omitempty"`
}

type AutogenDirlistingProps struct {
	Url             string `json:"url,omitempty" yaml:"url,omitempty"`
	Matcher         string `json:"matcher,omitempty" yaml:"matcher,omitempty"`
	ExcludesMatcher string `json:"exclude,omitempty" yaml:"exclude,omitempty"`
	IgnoreArtefacts *bool  `json:"ignore_artefacts,omitempty" yaml:"ignore_artefacts,omitempty"`
}

type AutogenRssProps struct {
	Url                   string   `json:"url,omitempty" yaml:"url,omitempty"`
	Matcher               string   `json:"matcher,omitempty" yaml:"matcher,omitempty"`
	ArtifactPattern       string   `json:"artifact_pattern,omitempty" yaml:"artifact_pattern,omitempty"`
	ExcludePatterns       []string `json:"exclude_patterns,omitempty" yaml:"exclude_patterns,omitempty"`
	Exclude               []string `json:"exclude,omitempty" yaml:"exclude,omitempty"`
	EnableDefaultExcludes *bool    `json:"enable_default_excludes,omitempty" yaml:"enable_default_excludes,omitempty"`
	Mirrors               []string `json:"mirrors,omitempty" yaml:"mirrors,omitempty"`
	IgnoreArtefacts       *bool    `json:"ignore_artefacts,omitempty" yaml:"ignore_artefacts,omitempty"`
}

type AutogenJsonProps struct {
	Url     string            `json:"url,omitempty" yaml:"url,omitempty"`
	Method  string            `json:"method,omitempty" yaml:"method,omitempty"`
	Params  map[string]string `json:"params,omitempty" yaml:"params,omitempty"`
	Exclude string            `json:"exclude,omitempty" yaml:"exclude,omitempty"`

	FilterVersion string `json:"version_filter,omitempty" yaml:"version_filter,omitempty"`
	FilterSrcUri  string `json:"src_uri_filter,omitempty" yaml:"src_uri_filter,omitempty"`

	MapFilterVars map[string]string `json:"map_filter_vars,omitempty" yaml:"map_filter_vars,omitempty"`
}

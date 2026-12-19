/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/macaroni-os/mark-devkit/pkg/helpers"
	"github.com/macaroni-os/mark-devkit/pkg/specs"
)

type ProfileType int

const (
	ProfileArch ProfileType = iota + 1
	ProfileBuild
	ProfileSubarch
	ProfileFlavor
	ProfileMixIn
	ProfilePython
	ProfileOther ProfileType = 99

	// The directory of the python profiles used by the original ego
	// tool. It's used only to classify the entries of the parent file
	// written by the original ego tool.
	pythonKitDirName = "python-kit"
)

var (
	// The profile types that could be set by the user.
	ValidProfileTypes = []ProfileType{
		ProfileArch, ProfileBuild, ProfileSubarch,
		ProfileFlavor, ProfileMixIn, ProfilePython,
	}
	// The profile types that must be set only one time.
	SingleProfileTypes = []ProfileType{
		ProfileArch, ProfileBuild, ProfileSubarch, ProfileFlavor,
	}
)

func (t ProfileType) String() string {
	switch t {
	case ProfileArch:
		return "arch"
	case ProfileBuild:
		return "build"
	case ProfileSubarch:
		return "subarch"
	case ProfileFlavor:
		return "flavor"
	case ProfileMixIn:
		return "mix-ins"
	case ProfilePython:
		return "python"
	default:
		return "other"
	}
}

// IsRepoLess returns true if the profiles of the type are shown
// without the repository prefix (the main repository is already
// shown separately).
func (t ProfileType) IsRepoLess() bool {
	return t == ProfileArch || t == ProfileSubarch
}

func ProfileTypeFromString(s string) (ProfileType, error) {
	if s == "mix-in" {
		return ProfileMixIn, nil
	}
	for _, t := range ValidProfileTypes {
		if t.String() == s {
			return t, nil
		}
	}
	return ProfileOther, fmt.Errorf("unknown profile type %s", s)
}

func ValidProfileTypesStrings() []string {
	ans := []string{}
	for _, t := range ValidProfileTypes {
		ans = append(ans, t.String())
	}
	return ans
}

// ProfileCatalog permits to see what profile settings -- flavors,
// subarches, mix-ins, builds -- are available in a particular
// profile repository through the profiles.mark.yaml file.
type ProfileCatalog struct {
	RepoName    string
	MainRepo    string
	ProfileRoot string
	Desc        map[string]string
	Arch        string
	DirMap      map[ProfileType]map[string]string
}

func NewProfileCatalog(repo, mainRepo, profileRoot string) (*ProfileCatalog, error) {
	ans := &ProfileCatalog{
		RepoName:    repo,
		MainRepo:    mainRepo,
		ProfileRoot: profileRoot,
		Desc:        make(map[string]string, 0),
		DirMap:      make(map[ProfileType]map[string]string, 0),
	}

	spec, err := specs.LoadEgoProfilesSpec(filepath.Join(profileRoot, specs.EGO_PROFILES_FILE))
	if err != nil {
		return nil, err
	}
	for k, v := range spec.Profiles {
		ans.Desc[k] = v
	}

	return ans, nil
}

// Classify returns the type of the profile from the path relative
// to the profiles directory of the repository. It returns false if
// the path is not under the directories of the catalog.
func (c *ProfileCatalog) Classify(relPath string) (ProfileType, bool) {
	dir := filepath.Dir(filepath.Clean(relPath))

	for _, t := range []ProfileType{ProfileArch, ProfileBuild, ProfileFlavor, ProfileMixIn} {
		if d, ok := c.Desc[t.String()]; ok && dir == d {
			return t, true
		}
	}

	// The subarches are under <arch>/<arch name>/subarch and the
	// mix-ins of an arch under <mix-ins>/<arch name>/mix-ins.
	parent := filepath.Dir(filepath.Dir(dir))
	if d, ok := c.Desc[ProfileArch.String()]; ok &&
		filepath.Base(dir) == "subarch" && parent == d {
		return ProfileSubarch, true
	}
	if d, ok := c.Desc[ProfileMixIn.String()]; ok &&
		filepath.Base(dir) == "mix-ins" && parent == d {
		return ProfileMixIn, true
	}

	return ProfileOther, false
}

func (c *ProfileCatalog) FindPath(t ProfileType, name string) string {
	if m, ok := c.DirMap[t]; ok {
		return m[name]
	}
	return ""
}

func (c *ProfileCatalog) List(t ProfileType) []string {
	ans := []string{}
	dirlist := []string{}

	// For now, disable defining new arches in overlays. This prevents
	// extra arches from being displayed when sub-arches are defined.
	if c.RepoName != c.MainRepo && t == ProfileArch {
		return ans
	}

	if c.Arch != "" {
		if t == ProfileSubarch {
			if d, ok := c.Desc[ProfileArch.String()]; ok {
				dirlist = append(dirlist, d+"/"+c.Arch+"/subarch")
			}
		} else if t == ProfileMixIn {
			if d, ok := c.Desc[ProfileMixIn.String()]; ok {
				dirlist = append(dirlist, d+"/"+c.Arch+"/mix-ins")
			}
		}
	}

	if d, ok := c.Desc[t.String()]; ok {
		dirlist = append(dirlist, d)
	}

	if _, ok := c.DirMap[t]; !ok {
		c.DirMap[t] = make(map[string]string, 0)
	}

	for _, dirname := range dirlist {
		entries, err := os.ReadDir(filepath.Join(c.ProfileRoot, dirname))
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			c.DirMap[t][entry.Name()] = dirname + "/" + entry.Name()
			if c.RepoName != c.MainRepo && !t.IsRepoLess() {
				ans = append(ans, c.RepoName+":"+entry.Name())
			} else {
				ans = append(ans, entry.Name())
			}
		}
	}

	return ans
}

// ProfileSpecifier is a single line of a parent file.
type ProfileSpecifier struct {
	Spec     string
	Cwd      string
	RepoName string
	Modified bool

	manager      *ProfileManager
	resolvedPath string
}

func NewProfileSpecifier(pm *ProfileManager, cwd, spec, repoName string) *ProfileSpecifier {
	ans := &ProfileSpecifier{
		Spec:     spec,
		Cwd:      cwd,
		RepoName: repoName,
		manager:  pm,
	}

	if strings.HasPrefix(spec, "gentoo:") {
		ans.Spec = pm.Ego.Config.GetMainRepo() + ":" + spec[7:]
		ans.Modified = true
	}

	words := strings.Split(ans.Spec, ":")
	if len(words) == 2 {
		ans.RepoName = words[0]
	}

	return ans
}

func (s *ProfileSpecifier) ResolvedPath() string {
	if s.resolvedPath != "" {
		return s.resolvedPath
	}

	words := strings.Split(s.Spec, ":")
	if strings.HasPrefix(s.Spec, ":") {
		// ":base" format -- relative to root of profile directory
		s.resolvedPath = filepath.Join(s.manager.GetMainProfileRoot(), s.Spec[1:])
	} else if location, ok := s.manager.Repos[words[0]]; len(words) == 2 && ok {
		// "repo:foo" format - relative to a specified repo
		s.resolvedPath = filepath.Join(location, "profiles", words[1])
	} else if strings.HasPrefix(s.Spec, "/") {
		s.resolvedPath = s.Spec
	} else {
		s.resolvedPath = filepath.Join(s.Cwd, s.Spec)
	}

	s.resolvedPath = filepath.Clean(s.resolvedPath)
	return s.resolvedPath
}

func (s *ProfileSpecifier) BaseName() string {
	return filepath.Base(s.ResolvedPath())
}

func (s *ProfileSpecifier) Name() string {
	if s.RepoName == "" || s.RepoName == s.manager.Ego.Config.GetMainRepo() ||
		s.Classify() == ProfilePython || s.Classify().IsRepoLess() {
		return s.BaseName()
	}
	return s.RepoName + ":" + s.BaseName()
}

// Classify returns the type of the profile from the directories
// defined in the profiles.mark.yaml files. The entries that are not
// under these directories (for example the entries written by the
// original ego tool) are classified from the name of the parent directory.
func (s *ProfileSpecifier) Classify() ProfileType {
	if s.manager != nil {
		if t, ok := s.manager.classifyPath(s.ResolvedPath()); ok {
			return t
		}
	}

	kind := filepath.Base(filepath.Dir(s.ResolvedPath()))
	if kind == pythonKitDirName {
		return ProfilePython
	}
	for _, t := range ValidProfileTypes {
		if t.String() == kind {
			return t
		}
	}
	return ProfileOther
}

type ProfileNode struct {
	Spec     *ProfileSpecifier
	Parent   *ProfileNode
	Children []*ProfileNode
}

func matchTypes(t ProfileType, types []ProfileType) bool {
	return len(types) == 0 || slices.Contains(types, t)
}

type ProfileManager struct {
	Ego        *Ego
	Resolution *KitsResolution
	// Map of the repositories with the location (with ROOT prefix).
	Repos      map[string]string
	ReposOrder []string
	// The catalogs of the main repository and of the profiles_repos
	// option, used to list and set the profiles.
	Catalogs []*ProfileCatalog
	// The catalogs of the other kits, used only to classify the
	// entries of the parent file (for example the mix-ins of a kit
	// removed from the profiles_repos option).
	otherCatalogs []*ProfileCatalog

	// The top level entries of make.profile/parent excluding python entries.
	Nodes []*ProfileNode
	// The python entries of make.profile/parent
	PythonNodes []*ProfileNode
	Python      string

	Writeout bool

	pathMap map[string][]*ProfileNode
}

func NewProfileManager(e *Ego, res *KitsResolution) (*ProfileManager, error) {
	ans := &ProfileManager{
		Ego:        e,
		Resolution: res,
		Repos:      make(map[string]string, 0),
		Catalogs:   []*ProfileCatalog{},
		Writeout:   false,
	}

	repos, order, err := GetReposConf(e.Config.GetReposConfPath())
	if err != nil {
		return nil, err
	}
	for name, location := range repos {
		ans.Repos[name] = specs.JoinRootPath(e.Config.RootPath, location)
	}
	// Ensure that the main repo is the first.
	mainRepo := e.Config.GetMainRepo()
	ans.ReposOrder = []string{}
	if _, ok := repos[mainRepo]; ok {
		ans.ReposOrder = append(ans.ReposOrder, mainRepo)
	}
	for _, r := range order {
		if r != mainRepo {
			ans.ReposOrder = append(ans.ReposOrder, r)
		}
	}

	// The profiles are read only from the main repository and
	// from the kits of the profiles_repos option.
	for _, repo := range e.Config.GetProfilesRepos() {
		location, ok := ans.Repos[repo]
		if !ok {
			if repo != mainRepo {
				e.Logger.Warning(fmt.Sprintf(
					"Kit %s of profiles_repos not available in repos.conf. Ignoring it.", repo))
			}
			continue
		}
		profileRoot := filepath.Join(location, "profiles")
		if _, err := os.Stat(filepath.Join(profileRoot, specs.EGO_PROFILES_FILE)); err != nil {
			if repo == mainRepo {
				e.Logger.Warning(fmt.Sprintf(
					"No %s file available in the main repository %s: no profiles available.",
					specs.EGO_PROFILES_FILE, mainRepo))
			} else {
				e.Logger.Warning(fmt.Sprintf(
					"No %s file available in the kit %s of profiles_repos. Ignoring it.",
					specs.EGO_PROFILES_FILE, repo))
			}
			continue
		}
		catalog, err := NewProfileCatalog(repo, mainRepo, profileRoot)
		if err != nil {
			if repo == mainRepo {
				return nil, err
			}
			e.Logger.Warning(fmt.Sprintf("%s. Ignoring the profiles of %s.",
				err.Error(), repo))
			continue
		}
		ans.Catalogs = append(ans.Catalogs, catalog)
	}

	profilesRepos := e.Config.GetProfilesRepos()
	for _, repo := range ans.ReposOrder {
		if slices.Contains(profilesRepos, repo) {
			continue
		}
		profileRoot := filepath.Join(ans.Repos[repo], "profiles")
		if _, err := os.Stat(filepath.Join(profileRoot, specs.EGO_PROFILES_FILE)); err != nil {
			continue
		}
		catalog, err := NewProfileCatalog(repo, mainRepo, profileRoot)
		if err != nil {
			e.Logger.Debug(fmt.Sprintf("%s. Ignoring it.", err.Error()))
			continue
		}
		ans.otherCatalogs = append(ans.otherCatalogs, catalog)
	}

	err = ans.Reload(nil)
	if err != nil {
		return nil, err
	}

	if len(ans.PythonNodes) > 0 {
		ans.Python = ans.PythonNodes[0].Spec.BaseName()
	} else {
		ans.Python = e.GetDefaultPythonProfile()
	}

	arch := ans.GetChildren(nil, ProfileArch)
	if len(arch) > 0 {
		ans.SetArch(arch[0].Spec.BaseName())
	}

	return ans, nil
}

func (pm *ProfileManager) GetMasterParentFile() string {
	return filepath.Join(pm.Ego.Config.GetMakeProfileDir(), "parent")
}

func (pm *ProfileManager) GetMainProfileRoot() string {
	mainRepo := pm.Ego.Config.GetMainRepo()
	if location, ok := pm.Repos[mainRepo]; ok {
		return filepath.Join(location, "profiles")
	}
	return filepath.Join(pm.Ego.Config.GetKitsRoot(), mainRepo, "profiles")
}

// GetPythonProfilesDir returns the path relative to the profiles
// directory of the kits where are available the python profiles.
// The path is defined only by the main repository and it's an
// empty string if not defined.
func (pm *ProfileManager) GetPythonProfilesDir() string {
	if c := pm.getMainCatalog(); c != nil {
		return c.Desc[ProfilePython.String()]
	}
	return ""
}

func (pm *ProfileManager) getMainCatalog() *ProfileCatalog {
	for _, c := range pm.Catalogs {
		if c.RepoName == c.MainRepo {
			return c
		}
	}
	return nil
}

// classifyPath returns the type of the profile with the path in
// input from the profiles.mark.yaml files. It returns false if
// the path is not under the directories of the files.
func (pm *ProfileManager) classifyPath(path string) (ProfileType, bool) {
	for repo, location := range pm.Repos {
		rel, err := filepath.Rel(filepath.Join(location, "profiles"), path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
			continue
		}

		// The python profiles of all kits are under the
		// directory defined by the main repository.
		if d := pm.GetPythonProfilesDir(); d != "" && filepath.Dir(rel) == d {
			return ProfilePython, true
		}

		for _, c := range append(pm.Catalogs, pm.otherCatalogs...) {
			if c.RepoName == repo {
				return c.Classify(rel)
			}
		}
		return ProfileOther, false
	}
	return ProfileOther, false
}

func (pm *ProfileManager) SetArch(arch string) {
	for _, c := range pm.Catalogs {
		c.Arch = arch
	}
}

func (pm *ProfileManager) IsModified() bool {
	for _, n := range append(pm.Nodes, pm.PythonNodes...) {
		if n.Spec.Modified {
			return true
		}
	}
	return false
}

func readParentFile(dir string) ([]string, error) {
	ans := []string{}
	f, err := os.Open(filepath.Join(dir, "parent"))
	if err != nil {
		if os.IsNotExist(err) {
			return ans, nil
		}
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ans = append(ans, line)
	}

	return ans, scanner.Err()
}

func (pm *ProfileManager) recurse(dir string, lines []string,
	parent *ProfileNode, repoName string) ([]*ProfileNode, error) {
	var err error

	if nodes, ok := pm.pathMap[dir]; ok {
		// Already scanned. This prevents infinite loops.
		return nodes, nil
	}
	pm.pathMap[dir] = []*ProfileNode{}

	if lines == nil {
		lines, err = readParentFile(dir)
		if err != nil {
			return nil, err
		}
	}

	nodes := []*ProfileNode{}
	for _, line := range lines {
		spec := NewProfileSpecifier(pm, dir, line, repoName)
		node := &ProfileNode{
			Spec:   spec,
			Parent: parent,
		}
		node.Children, err = pm.recurse(spec.ResolvedPath(), nil, node, spec.RepoName)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
	}

	pm.pathMap[dir] = nodes
	return nodes, nil
}

// Reload rebuilds the profile tree from the lines in input
// or from the master parent file if lines is nil.
func (pm *ProfileManager) Reload(lines []string) error {
	pm.pathMap = make(map[string][]*ProfileNode, 0)

	nodes, err := pm.recurse(pm.Ego.Config.GetMakeProfileDir(), lines, nil, "")
	if err != nil {
		return err
	}

	pm.Nodes = []*ProfileNode{}
	pm.PythonNodes = []*ProfileNode{}
	for _, n := range nodes {
		if n.Spec.Classify() == ProfilePython {
			pm.PythonNodes = append(pm.PythonNodes, n)
		} else {
			pm.Nodes = append(pm.Nodes, n)
		}
	}

	return nil
}

func (pm *ProfileManager) getLines() []string {
	ans := []string{}
	for _, n := range pm.Nodes {
		ans = append(ans, n.Spec.Spec)
	}
	for _, n := range pm.PythonNodes {
		ans = append(ans, n.Spec.Spec)
	}
	return ans
}

// GetChildren returns the immediate children of the node (or
// of the master profile if node is nil) of the types in input.
func (pm *ProfileManager) GetChildren(node *ProfileNode, types ...ProfileType) []*ProfileNode {
	ans := []*ProfileNode{}
	nodes := pm.Nodes
	if node != nil {
		nodes = node.Children
	}
	for _, n := range nodes {
		if matchTypes(n.Spec.Classify(), types) {
			ans = append(ans, n)
		}
	}
	return ans
}

// RecursivelyGetChildren returns all enabled profiles of the
// types in input under the node (or the master profile if node is nil).
func (pm *ProfileManager) RecursivelyGetChildren(node *ProfileNode, types ...ProfileType) []*ProfileNode {
	nodes := pm.Nodes
	if node != nil {
		nodes = node.Children
	}
	return recursivelyGetChildren(nodes, types, make(map[*ProfileNode]bool, 0))
}

func recursivelyGetChildren(nodes []*ProfileNode, types []ProfileType,
	visited map[*ProfileNode]bool) []*ProfileNode {
	ans := []*ProfileNode{}
	for _, n := range nodes {
		if visited[n] {
			continue
		}
		visited[n] = true
		if matchTypes(n.Spec.Classify(), types) {
			ans = append(ans, n)
		}
		ans = append(ans, recursivelyGetChildren(n.Children, types, visited)...)
	}
	return ans
}

// List returns the available profiles of the type in input.
func (pm *ProfileManager) List(t ProfileType) []string {
	ans := []string{}

	if t == ProfilePython {
		pythonDir := pm.GetPythonProfilesDir()
		if pythonDir == "" {
			return ans
		}
		for _, repo := range pm.getPythonRepos() {
			entries, err := os.ReadDir(filepath.Join(pm.Repos[repo], "profiles", pythonDir))
			if err != nil {
				continue
			}
			for _, entry := range entries {
				if entry.IsDir() && !slices.Contains(ans, entry.Name()) {
					ans = append(ans, entry.Name())
				}
			}
		}
	} else {
		for _, c := range pm.Catalogs {
			for _, name := range c.List(t) {
				if !slices.Contains(ans, name) {
					ans = append(ans, name)
				}
			}
		}
	}

	sort.Slice(ans, func(i, j int) bool {
		wi := strings.Split(ans[i], ":")
		wj := strings.Split(ans[j], ":")
		return wi[len(wi)-1] < wj[len(wj)-1]
	})

	return ans
}

// FindPath returns the profile specifier string of the profile.
func (pm *ProfileManager) FindPath(t ProfileType, name string) (string, error) {
	repo := pm.Ego.Config.GetMainRepo()
	words := strings.Split(name, ":")
	if len(words) == 2 {
		repo = words[0]
		name = words[1]
	} else if t.IsRepoLess() {
		// The arch and subarch profiles are shown without the
		// repository. I search the profile on all repositories
		// starting from the main repository.
		for _, c := range pm.Catalogs {
			c.List(t)
			if p := c.FindPath(t, name); p != "" {
				return c.RepoName + ":" + p, nil
			}
		}
		return "", fmt.Errorf("could not find profile path for %s", name)
	}

	for _, c := range pm.Catalogs {
		if c.RepoName != repo {
			continue
		}
		// Ensure that the DirMap is populated.
		c.List(t)
		if p := c.FindPath(t, name); p != "" {
			return repo + ":" + p, nil
		}
		return "", fmt.Errorf("could not find profile path for %s", name)
	}

	return "", fmt.Errorf("specified repository %s is not available", repo)
}

// getPythonRepos returns the list of the repositories where
// search the python profiles.
func (pm *ProfileManager) getPythonRepos() []string {
	if pm.Resolution != nil {
		ans := []string{}
		for _, k := range pm.Resolution.GetEnabledKits() {
			if _, ok := pm.Repos[k.Name]; ok {
				ans = append(ans, k.Name)
			}
		}
		return ans
	}
	return pm.ReposOrder
}

func (pm *ProfileManager) SetPython(value string) error {
	if !slices.Contains(pm.List(ProfilePython), value) {
		return fmt.Errorf("python %s is not available. Available values: %v",
			value, pm.List(ProfilePython))
	}
	pm.Python = value
	pm.Writeout = true
	return nil
}

// RemoveName removes a profile entry of a particular type and name.
func (pm *ProfileManager) RemoveName(t ProfileType, name string) error {
	lines := []string{}
	for _, n := range append(pm.Nodes, pm.PythonNodes...) {
		if n.Spec.Classify() == t && n.Spec.Name() == name {
			continue
		}
		lines = append(lines, n.Spec.Spec)
	}
	return pm.Reload(lines)
}

// AppendMixin appends a new mix-in line to the master parent file
// in memory.
func (pm *ProfileManager) AppendMixin(spec string) error {
	lines := []string{}
	for _, n := range pm.Nodes {
		lines = append(lines, n.Spec.Spec)
	}
	if !slices.Contains(lines, spec) {
		lines = append(lines, spec)
	}
	for _, n := range pm.PythonNodes {
		lines = append(lines, n.Spec.Spec)
	}
	return pm.Reload(lines)
}

func findTypeIndex(types []ProfileType, t ProfileType) int {
	return slices.Index(types, t)
}

// InsertOrReplaceEntry replaces the first entry of the type with
// the new specifier or inserts it in the right position.
func (pm *ProfileManager) InsertOrReplaceEntry(t ProfileType, spec string) error {
	lines := []string{}
	types := []ProfileType{}
	added := false

	for _, n := range pm.Nodes {
		ct := n.Spec.Classify()
		if ct == t {
			added = true
			lines = append(lines, spec)
		} else {
			lines = append(lines, n.Spec.Spec)
		}
		types = append(types, ct)
	}

	if !added {
		pos := 0
		after := func(pt ProfileType) (int, bool) {
			if i := findTypeIndex(types, pt); i >= 0 {
				return i + 1, true
			}
			return 0, false
		}
		before := func(pt ProfileType) (int, bool) {
			if i := findTypeIndex(types, pt); i >= 0 {
				return i, true
			}
			return 0, false
		}
		first := func(fns ...func() (int, bool)) int {
			for _, fn := range fns {
				if p, ok := fn(); ok {
					return p
				}
			}
			return 0
		}

		switch t {
		case ProfileArch:
			pos = 0
		case ProfileFlavor:
			pos = first(
				func() (int, bool) { return after(ProfileBuild) },
				func() (int, bool) { return before(ProfileMixIn) },
				func() (int, bool) { return after(ProfileSubarch) },
				func() (int, bool) { return after(ProfileArch) },
			)
		case ProfileBuild:
			pos = first(
				func() (int, bool) { return before(ProfileFlavor) },
				func() (int, bool) { return after(ProfileSubarch) },
				func() (int, bool) { return after(ProfileArch) },
			)
		case ProfileSubarch:
			pos = first(
				func() (int, bool) { return after(ProfileArch) },
				func() (int, bool) { return before(ProfileBuild) },
			)
		default:
			return fmt.Errorf("profile type %s not supported", t.String())
		}

		lines = slices.Insert(lines, pos, spec)
	}

	for _, n := range pm.PythonNodes {
		lines = append(lines, n.Spec.Spec)
	}

	return pm.Reload(lines)
}

// getPythonLines returns the lines of the python profiles to
// add in the master parent file.
func (pm *ProfileManager) getPythonLines() []string {
	ans := []string{}
	if pm.Python == "" {
		for _, n := range pm.PythonNodes {
			ans = append(ans, n.Spec.Spec)
		}
		return ans
	}

	pythonDir := pm.GetPythonProfilesDir()
	if pythonDir == "" {
		pm.Ego.Logger.Warning(fmt.Sprintf(
			"No python profiles directory defined in the %s file of the main repository. Keeping the current settings.",
			specs.EGO_PROFILES_FILE))
		for _, n := range pm.PythonNodes {
			ans = append(ans, n.Spec.Spec)
		}
		return ans
	}
	for _, repo := range pm.getPythonRepos() {
		p := filepath.Join(pm.Repos[repo], "profiles", pythonDir, pm.Python)
		if _, err := os.Stat(p); err == nil {
			ans = append(ans, fmt.Sprintf("%s:%s/%s", repo, pythonDir, pm.Python))
		}
	}

	if len(ans) == 0 {
		pm.Ego.Logger.Warning(fmt.Sprintf(
			"No kits provide the python profile %s under %s. Keeping the current settings.",
			pm.Python, pythonDir))
		for _, n := range pm.PythonNodes {
			ans = append(ans, n.Spec.Spec)
		}
	}

	return ans
}

// Write updates the master parent file.
func (pm *ProfileManager) Write() error {
	parentFile := pm.GetMasterParentFile()
	outdir := filepath.Dir(parentFile)

	pm.Ego.Logger.InfoC(pm.Ego.Logger.Aurora.Bold(
		fmt.Sprintf(":pencil:Updating profiles at %s...", parentFile)))

	err := helpers.EnsureDirWithoutIds(outdir, 0755)
	if err != nil {
		return err
	}

	lines := []string{}
	for _, n := range pm.Nodes {
		lines = append(lines, n.Spec.Spec)
	}
	lines = append(lines, pm.getPythonLines()...)

	content := strings.Join(lines, "\n")
	if len(lines) > 0 {
		content += "\n"
	}

	err = os.WriteFile(parentFile, []byte(content), 0644)
	if err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf(
				"you do not have permission to update profiles. Any changes could not be saved")
		}
		return err
	}

	return pm.Reload(lines)
}

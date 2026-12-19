/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/macaroni-os/mark-devkit/pkg/helpers"
	kitops "github.com/macaroni-os/mark-devkit/pkg/kit"
	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/macaroni-os/macaronictl/pkg/utils"
)

type SyncOpts struct {
	// Sync the meta-repo
	Meta bool
	// Sync the kits
	Kits bool
	// Update repos.conf and profiles
	Config bool
	// Manually specify the destination of the meta-repo.
	Dest string
	// Override the depth of the kits defined in the config.
	Depth   int
	Verbose bool
	// Show the git progress.
	Progress bool
	// Reduce the output: hide the git progress and print
	// only one line for every synced repository.
	Quiet bool

	// The list of the synced kits with the commit sha1.
	Results []*specs.ReposcanKit
}

func NewSyncOpts() *SyncOpts {
	return &SyncOpts{
		Meta:     true,
		Kits:     true,
		Config:   true,
		Dest:     "",
		Depth:    -1,
		Verbose:  false,
		Progress: true,
		Results:  []*specs.ReposcanKit{},
	}
}

func (e *Ego) getDepth(opts *SyncOpts, kitDepth *int) int {
	depth := e.Config.GetKitsDepth()
	if opts.Depth >= 0 {
		depth = opts.Depth
	}

	if kitDepth != nil && depth != 0 {
		depth = *kitDepth
	}

	if depth <= 0 {
		depth = 1
	}

	return depth
}

func (e *Ego) newCloneOptions(opts *SyncOpts, depth int) *kitops.CloneOptions {
	ans := &kitops.CloneOptions{
		GitCloneOptions: &git.CloneOptions{
			SingleBranch: true,
			RemoteName:   "origin",
			Depth:        depth,
		},
		Verbose: opts.Verbose,
		Summary: true,
		Quiet:   opts.Quiet,
		Results: []*specs.ReposcanKit{},
	}
	if opts.Progress && !opts.Quiet {
		ans.GitCloneOptions.Progress = os.Stdout
	}
	return ans
}

// prepareRepoDir checks the target directory of a repository.
// An empty directory is removed to permit the clone.
func prepareRepoDir(name, dir string) error {
	if !utils.Exists(dir) {
		return nil
	}

	if utils.Exists(filepath.Join(dir, ".git")) {
		return nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return os.Remove(dir)
	}

	return fmt.Errorf(
		"%s exists on %s but does not appear to be a git repository. Can't sync",
		name, dir)
}

// getRepoBranch returns the branch tracked by the repository
// from the fetch refspecs of the remote. The repositories are cloned
// with single branch so the refspec contains the branch name.
// It returns an empty string if the branch is not identifiable
// (for example with a refspec with wildcard).
func getRepoBranch(dir, remoteName string) (string, error) {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return "", err
	}
	cfg, err := r.Config()
	if err != nil {
		return "", err
	}
	remote, ok := cfg.Remotes[remoteName]
	if !ok {
		return "", nil
	}
	for _, rs := range remote.Fetch {
		if rs.IsWildcard() {
			return "", nil
		}
		src := plumbing.ReferenceName(rs.Src())
		if src.IsBranch() {
			return src.Short(), nil
		}
	}
	return "", nil
}

// checkRepoBranch removes the repository directory if the
// branch tracked is different from the requested branch. go-git
// doesn't support the fetch of a new branch with a single
// branch clone so a new clone is needed.
func (e *Ego) checkRepoBranch(name, dir, branch string) error {
	if branch == "" || !utils.Exists(filepath.Join(dir, ".git")) {
		return nil
	}

	current, err := getRepoBranch(dir, "origin")
	if err != nil {
		return fmt.Errorf("error on read branch of %s: %s", dir, err.Error())
	}
	if current == "" || current == branch {
		return nil
	}

	e.Logger.InfoC(e.Logger.Aurora.Yellow(
		fmt.Sprintf(":recycling_symbol:[%s] Branch changed from %s to %s: re-cloning...",
			name, current, branch)))

	return os.RemoveAll(dir)
}

// syncInfo prints the message only when the quiet mode is disabled.
func (e *Ego) syncInfo(opts *SyncOpts, msg interface{}) {
	if opts.Quiet {
		e.Logger.Debug(msg)
	} else {
		e.Logger.InfoC(msg)
	}
}

// syncDone prints the result of the sync of a repository in quiet mode.
func (e *Ego) syncDone(opts *SyncOpts, name, branch string, results []*specs.ReposcanKit) {
	if !opts.Quiet || len(results) == 0 {
		return
	}
	sha1 := results[len(results)-1].CommitSha1
	if len(sha1) > 12 {
		sha1 = sha1[:12]
	}
	if branch == "" {
		branch = "(remote HEAD)"
	}
	e.Logger.InfoC(fmt.Sprintf(":check_mark_button:%s %s @ %s",
		e.Logger.Aurora.Bold(fmt.Sprintf("%-25s", name)),
		e.Logger.Aurora.Cyan(fmt.Sprintf("%-20s", branch)), sha1))
}

func (e *Ego) SyncMetaRepo(opts *SyncOpts) error {
	if e.Config.IsLocalMeta() {
		e.syncInfo(opts, e.Logger.Aurora.Bold(
			fmt.Sprintf(":file_folder:Using local meta-repo metadata from %s",
				e.Config.GetLocalMetadataDir())))
		return nil
	}

	metaRepoPath := e.Config.GetMetaRepoPath()
	kit := &specs.ReposcanKit{
		Name:   "meta-repo",
		Url:    e.Config.GetMetaRepoUrl(),
		Branch: e.Config.GetRelease(),
	}

	e.syncInfo(opts, e.Logger.Aurora.Bold(
		fmt.Sprintf(":factory:[%s] Syncing branch %s ...",
			kit.Name, kit.Branch)))

	err := prepareRepoDir(kit.Name, metaRepoPath)
	if err != nil {
		return err
	}

	err = e.checkRepoBranch(kit.Name, metaRepoPath, kit.Branch)
	if err != nil {
		return err
	}

	err = helpers.EnsureDirWithoutIds(filepath.Dir(metaRepoPath), 0755)
	if err != nil {
		return err
	}

	cloneOpts := e.newCloneOptions(opts, e.getDepth(opts, nil))
	err = kitops.Clone(kit, metaRepoPath, cloneOpts)
	if err != nil {
		return fmt.Errorf("error on sync meta-repo: %s", err.Error())
	}
	e.syncDone(opts, kit.Name, kit.Branch, cloneOpts.Results)

	return nil
}

func (e *Ego) syncKit(kit *EgoKit, opts *SyncOpts) error {
	kitDir := e.GetKitDir(kit)

	if kit.Branch == kit.DefaultBranch || kit.Source == KitSourceCustom {
		e.syncInfo(opts, e.Logger.Aurora.Bold(
			fmt.Sprintf(":factory:[%s] Syncing branch %s ...", kit.Name, kit.Branch)))
	} else {
		e.syncInfo(opts, e.Logger.Aurora.Bold(
			fmt.Sprintf(":factory:[%s] Syncing branch %s (non-default) ...",
				kit.Name, e.Logger.Aurora.Green(kit.Branch))))
	}

	err := prepareRepoDir(kit.Name, kitDir)
	if err != nil {
		return err
	}

	err = helpers.EnsureDirWithoutIds(filepath.Dir(kitDir), 0755)
	if err != nil {
		return err
	}

	err = e.checkRepoBranch(kit.Name, kitDir, kit.Branch)
	if err != nil {
		return err
	}

	// The kit is moved to the commit if defined, otherwise
	// it's used the HEAD of the branch.
	rkit := &specs.ReposcanKit{
		Name:       kit.Name,
		Url:        kit.Url,
		Branch:     kit.Branch,
		CommitSha1: kit.CommitSha1,
	}

	depth := e.getDepth(opts, kit.Depth)
	cloneOpts := e.newCloneOptions(opts, depth)
	err = kitops.Clone(rkit, kitDir, cloneOpts)
	if err != nil && rkit.CommitSha1 != "" && depth > 0 {
		// The sha1 could be not available with the fetched
		// commits. go-git doesn't support unshallow of an existing
		// repository so I retry with a new clone without depth limit.
		e.Logger.Warning(fmt.Sprintf(
			"[%s] %s. Retrying with a full clone...", kit.Name, err.Error()))
		if err = os.RemoveAll(kitDir); err != nil {
			return err
		}
		cloneOpts = e.newCloneOptions(opts, 0)
		err = kitops.Clone(rkit, kitDir, cloneOpts)
	}
	if err != nil {
		return err
	}

	opts.Results = append(opts.Results, cloneOpts.Results...)
	e.syncDone(opts, kit.Name, kit.Branch, cloneOpts.Results)

	return nil
}

func (e *Ego) SyncKits(res *KitsResolution, opts *SyncOpts) error {
	fails := []string{}

	for _, kit := range res.Kits {
		if !kit.Enabled {
			e.Logger.Debug(fmt.Sprintf("Skipping kit %s disabled (%s).",
				kit.Name, kit.Reason))
			continue
		}

		// The kits of the meta-repo are always moved to the commit
		// of kit-sha1.json: a branch without sha1 is not part of
		// the release. Only the kits of the user (extra_kits) could
		// use the HEAD of the branch.
		if kit.Source != KitSourceCustom && kit.CommitSha1 == "" {
			return fmt.Errorf(
				"specified %s branch %s is missing! Is it included in this release?",
				kit.Name, kit.Branch)
		}

		err := e.syncKit(kit, opts)
		if err != nil {
			e.Logger.Error(fmt.Sprintf("There was an error syncing %s: %s",
				kit.Name, err.Error()))
			fails = append(fails, kit.Name)
		}
	}

	if len(fails) > 0 {
		return fmt.Errorf("error on sync kits: %v", fails)
	}

	return nil
}

func (e *Ego) Sync(opts *SyncOpts) error {
	if opts.Dest != "" {
		dest, err := filepath.Abs(opts.Dest)
		if err != nil {
			return err
		}
		// Override the meta-repo paths with the destination directory.
		e.Config.RootPath = "/"
		e.Config.MetaRepoPath = dest
		e.Config.KitsPath = specs.EGO_DEFAULT_KITS_PATH
		e.Config.ExtraKitsPath = "extra-kits"
	}

	isRoot := os.Geteuid() == 0
	uid, gid := -1, -1
	if isRoot && opts.Dest == "" {
		var err error
		uid, gid, err = e.GetSyncOwner()
		if err != nil {
			e.Logger.Warning(err.Error())
		}
	}

	if opts.Meta {
		err := e.SyncMetaRepo(opts)
		if err != nil {
			return err
		}
	}

	err := e.LoadMetadata()
	if err != nil {
		return err
	}

	res, err := e.ResolveKits()
	if err != nil {
		return err
	}
	for _, w := range res.Warnings {
		e.Logger.Warning(w)
	}

	if opts.Kits {
		err = e.SyncKits(res, opts)
		if err != nil {
			return err
		}
	}

	// Restore the owner of the meta-repo files when the
	// sync is executed as root.
	if isRoot && uid > 0 {
		dirs := []string{
			e.Config.GetMetaRepoPath(),
			e.Config.GetKitsRoot(),
			e.Config.GetExtraKitsRoot(),
		}
		for _, dir := range dirs {
			if !utils.Exists(dir) {
				continue
			}
			if err := chownR(dir, uid, gid); err != nil {
				e.Logger.Warning(fmt.Sprintf("Error on change owner of %s: %s",
					dir, err.Error()))
			}
		}
	}

	if opts.Dest == "" && opts.Config {
		if !isRoot {
			e.Logger.Warning(
				"Running as regular user so I can't update repos.conf. Run as root if needed.")
		} else {
			err = e.UpdateReposConf(res)
			if err != nil {
				return err
			}

			pm, err := NewProfileManager(e, res)
			if err != nil {
				e.Logger.Warning(fmt.Sprintf("Could not update profiles: %s", err.Error()))
			} else if err = pm.Write(); err != nil {
				e.Logger.Warning(fmt.Sprintf("Could not update profiles: %s", err.Error()))
			}
		}
	}

	if !opts.Kits {
		e.Logger.InfoC(e.Logger.Aurora.Green(":party_popper:Sync successful!"))
	} else {
		e.Logger.InfoC(e.Logger.Aurora.Green(":party_popper:Sync successful and kits in alignment!"))
	}

	return nil
}

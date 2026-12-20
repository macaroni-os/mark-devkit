/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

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
	// Number of kits synced in parallel. 0 means the sync_jobs option.
	Jobs int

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
func (e *Ego) checkRepoBranch(name, dir, branch string, rep kitReporter) error {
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

	text := fmt.Sprintf("Branch changed from %s to %s: re-cloning...", current, branch)
	if rep != nil {
		rep.Info(text, e.Logger.Aurora.Yellow(
			fmt.Sprintf(":recycling_symbol:[%s] %s", name, text)))
	} else {
		e.Logger.InfoC(e.Logger.Aurora.Yellow(
			fmt.Sprintf(":recycling_symbol:[%s] %s", name, text)))
	}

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

	// The meta-repo uses the same output of the kits: the progress
	// bar when the kits are synced in parallel on a terminal.
	ekit := &EgoKit{Name: kit.Name, Branch: kit.Branch, DefaultBranch: kit.Branch}
	var bars *syncBars
	var rep kitReporter
	if e.getSyncJobs(opts) > 1 && useBars(opts) {
		bars = newSyncBars(e)
		rep = bars.newReporter(ekit, metaRepoPath)
	} else {
		rep = &logReporter{e: e, opts: opts, kit: ekit}
	}

	results, err := e.syncMetaRepo(kit, metaRepoPath, opts, rep)
	if bars != nil {
		rep.Done(results, err)
		bars.Wait()
	} else if err == nil {
		rep.Done(results, nil)
	}
	if err != nil {
		return fmt.Errorf("error on sync meta-repo: %s", err.Error())
	}

	return nil
}

func (e *Ego) syncMetaRepo(kit *specs.ReposcanKit, metaRepoPath string,
	opts *SyncOpts, rep kitReporter) ([]*specs.ReposcanKit, error) {

	rep.Start()

	err := prepareRepoDir(kit.Name, metaRepoPath)
	if err != nil {
		return nil, err
	}

	err = e.checkRepoBranch(kit.Name, metaRepoPath, kit.Branch, rep)
	if err != nil {
		return nil, err
	}

	err = helpers.EnsureDirWithoutIds(filepath.Dir(metaRepoPath), 0755)
	if err != nil {
		return nil, err
	}

	cloneOpts := e.newReporterCloneOptions(opts, e.getDepth(opts, nil), rep)
	err = kitops.Clone(kit, metaRepoPath, cloneOpts)
	if err != nil {
		return nil, err
	}

	return cloneOpts.Results, nil
}

// getSyncJobs returns the number of kits synced in parallel.
func (e *Ego) getSyncJobs(opts *SyncOpts) int {
	if opts.Jobs > 0 {
		return opts.Jobs
	}
	return e.Config.GetSyncJobs()
}

// newReporterCloneOptions returns the clone options with the git
// progress of the reporter, if available.
func (e *Ego) newReporterCloneOptions(opts *SyncOpts, depth int, rep kitReporter) *kitops.CloneOptions {
	ans := e.newCloneOptions(opts, depth)
	if w := rep.Progress(); w != nil {
		ans.GitCloneOptions.Progress = w
		// The messages of the clone are replaced by the reporter.
		ans.Quiet = true
	}
	return ans
}

// syncKit syncs the kit and returns the results of the sync.
func (e *Ego) syncKit(kit *EgoKit, opts *SyncOpts, rep kitReporter) ([]*specs.ReposcanKit, error) {
	kitDir := e.GetKitDir(kit)

	rep.Start()

	err := prepareRepoDir(kit.Name, kitDir)
	if err != nil {
		return nil, err
	}

	err = helpers.EnsureDirWithoutIds(filepath.Dir(kitDir), 0755)
	if err != nil {
		return nil, err
	}

	err = e.checkRepoBranch(kit.Name, kitDir, kit.Branch, rep)
	if err != nil {
		return nil, err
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
	cloneOpts := e.newReporterCloneOptions(opts, depth, rep)
	err = kitops.Clone(rkit, kitDir, cloneOpts)
	if err != nil && rkit.CommitSha1 != "" && depth > 0 {
		// The sha1 could be not available with the fetched
		// commits. go-git doesn't support unshallow of an existing
		// repository so I retry with a new clone without depth limit.
		rep.Warning(fmt.Sprintf("%s. Retrying with a full clone...", err.Error()))
		if err = os.RemoveAll(kitDir); err != nil {
			return nil, err
		}
		cloneOpts = e.newReporterCloneOptions(opts, 0, rep)
		err = kitops.Clone(rkit, kitDir, cloneOpts)
	}
	if err != nil {
		return nil, err
	}

	return cloneOpts.Results, nil
}

func (e *Ego) SyncKits(res *KitsResolution, opts *SyncOpts) error {
	kits := []*EgoKit{}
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
		kits = append(kits, kit)
	}

	jobs := max(min(e.getSyncJobs(opts), len(kits)), 1)

	// With more jobs the git progress of the kits is shown with
	// the progress bars or it's disabled.
	kopts := *opts
	var bars *syncBars
	if jobs > 1 {
		if useBars(opts) {
			bars = newSyncBars(e)
		} else {
			kopts.Progress = false
		}
	}

	// Every goroutine writes only the elements of its kit:
	// the results are merged at the end in the order of the kits.
	results := make([][]*specs.ReposcanKit, len(kits))
	errs := make([]error, len(kits))

	sem := make(chan struct{}, jobs)
	var wg sync.WaitGroup
	for i, kit := range kits {
		var rep kitReporter
		if bars != nil {
			rep = bars.newReporter(kit, e.GetKitDir(kit))
		} else {
			rep = &logReporter{e: e, opts: &kopts, kit: kit}
		}

		sem <- struct{}{}
		wg.Add(1)
		go func(i int, kit *EgoKit, rep kitReporter) {
			defer wg.Done()
			defer func() { <-sem }()
			results[i], errs[i] = e.syncKit(kit, &kopts, rep)
			rep.Done(results[i], errs[i])
		}(i, kit, rep)
	}
	wg.Wait()
	if bars != nil {
		bars.Wait()
	}

	fails := []string{}
	for i, kit := range kits {
		if errs[i] != nil {
			if bars != nil {
				// With the bars the errors are printed at the end.
				e.Logger.Error(fmt.Sprintf("There was an error syncing %s: %s",
					kit.Name, errs[i].Error()))
			}
			fails = append(fails, kit.Name)
			continue
		}
		opts.Results = append(opts.Results, results[i]...)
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

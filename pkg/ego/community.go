/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/macaroni-os/mark-devkit/pkg/helpers"
	kitops "github.com/macaroni-os/mark-devkit/pkg/kit"
	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/macaroni-os/macaronictl/pkg/utils"
)

// IsLocalCommunity returns true if the url of the community
// points to a directory of the local filesystem.
func IsLocalCommunity(community *specs.ReposcanKit) bool {
	return strings.HasPrefix(community.Url, "file://")
}

// GetCommunityName returns the default name of a community
// from the url: the last element without the .git suffix.
func GetCommunityName(url string) string {
	name := strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git")
	if idx := strings.LastIndexAny(name, "/:"); idx >= 0 {
		name = name[idx+1:]
	}
	return name
}

// GetCommunityDir returns the directory with the kits.json file
// of the community. The local communities are read directly from
// the directory of the url.
func (e *Ego) GetCommunityDir(community *specs.ReposcanKit) string {
	if IsLocalCommunity(community) {
		return specs.JoinRootPath(e.Config.RootPath,
			strings.TrimPrefix(community.Url, "file://"))
	}
	return filepath.Join(e.Config.GetCommunitiesRoot(), community.Name)
}

// SyncCommunity clones or updates the repository of the community.
// Nothing is done for the local communities.
func (e *Ego) SyncCommunity(community *specs.ReposcanKit, opts *SyncOpts) error {
	if IsLocalCommunity(community) {
		e.Logger.Debug(fmt.Sprintf("[%s] Local community: nothing to sync.",
			community.Name))
		return nil
	}

	dir := e.GetCommunityDir(community)

	e.syncInfo(opts, e.Logger.Aurora.Bold(
		fmt.Sprintf(":factory:[%s] Syncing community ...", community.Name)))

	err := prepareRepoDir(community.Name, dir)
	if err != nil {
		return err
	}

	err = e.checkRepoBranch(community.Name, dir, community.Branch, nil)
	if err != nil {
		return err
	}

	err = helpers.EnsureDirWithoutIds(filepath.Dir(dir), 0755)
	if err != nil {
		return err
	}

	rkit := &specs.ReposcanKit{
		Name:   community.Name,
		Url:    community.Url,
		Branch: community.Branch,
	}
	cloneOpts := e.newCloneOptions(opts, 1)
	err = kitops.Clone(rkit, dir, cloneOpts)
	if err != nil {
		return fmt.Errorf("error on sync community %s: %s", community.Name, err.Error())
	}
	e.syncDone(opts, community.Name, community.Branch, cloneOpts.Results)

	// Use the same owner of the meta-repo files when
	// the sync is executed as root.
	if os.Geteuid() == 0 {
		uid, gid, err := e.GetSyncOwner()
		if err == nil && uid > 0 {
			if err := chownR(dir, uid, gid); err != nil {
				e.Logger.Warning(fmt.Sprintf("Error on change owner of %s: %s",
					dir, err.Error()))
			}
		}
	}

	return nil
}

// LoadCommunity reads the kits.json file of the community. The
// repository is synced if the sync is requested or if the file
// is not available.
func (e *Ego) LoadCommunity(community *specs.ReposcanKit, sync bool,
	opts *SyncOpts) (*specs.EgoCommunity, error) {
	file := filepath.Join(e.GetCommunityDir(community), specs.EGO_COMMUNITY_KITS_FILE)

	if !IsLocalCommunity(community) && (sync || !utils.Exists(file)) {
		var old *specs.EgoCommunity
		if utils.Exists(file) {
			old, _ = specs.LoadEgoCommunity(file)
		}

		if err := e.SyncCommunity(community, opts); err != nil {
			return nil, err
		}

		ans, err := specs.LoadEgoCommunity(file)
		if err != nil {
			return nil, err
		}
		if old != nil && old.BumpDate != ans.BumpDate {
			e.syncInfo(opts, fmt.Sprintf("[%s] updated: %s -> %s",
				community.Name, old.BumpDate, ans.BumpDate))
		}
		return ans, nil
	}

	return specs.LoadEgoCommunity(file)
}

// FindCommunityKit searches the kit in the communities. If the
// community name is defined the kit is searched only in this community.
// It returns the kit and the name of the community.
func (e *Ego) FindCommunityKit(name, communityName string,
	opts *SyncOpts) (*specs.ReposcanKit, string, error) {
	communities := e.Config.CommunitiesKits
	if communityName != "" {
		c := e.Config.GetCommunity(communityName)
		if c == nil {
			return nil, "", fmt.Errorf("community %s not available", communityName)
		}
		communities = []*specs.ReposcanKit{c}
	}
	if len(communities) == 0 {
		return nil, "", fmt.Errorf(
			"no communities defined. Use 'mark-devkit ego kit add-community-url' to add one")
	}

	var ans *specs.ReposcanKit
	found := []string{}
	for _, c := range communities {
		community, err := e.LoadCommunity(c, false, opts)
		if err != nil {
			if communityName != "" {
				return nil, "", err
			}
			e.Logger.Warning(err.Error())
			continue
		}
		if kit := community.GetKit(name); kit != nil {
			ans = kit
			found = append(found, c.Name)
		}
	}

	switch len(found) {
	case 0:
		return nil, "", fmt.Errorf("kit %s not available in the communities", name)
	case 1:
		return ans, found[0], nil
	default:
		return nil, "", fmt.Errorf(
			"kit %s available in multiple communities (%s). Use the --community-name flag",
			name, strings.Join(found, ", "))
	}
}

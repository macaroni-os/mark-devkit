/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"

	log "github.com/macaroni-os/mark-devkit/pkg/logger"
	"github.com/macaroni-os/mark-devkit/pkg/specs"
)

type Ego struct {
	Config *specs.EgoConfig
	Logger *log.MarkDevkitLogger
	Meta   *MetaRepoData
}

func NewEgo(c *specs.EgoConfig) *Ego {
	return &Ego{
		Config: c,
		Logger: log.GetDefaultLogger(),
		Meta:   nil,
	}
}

func (e *Ego) MetadataExists() bool {
	return MetadataExists(e.Config.GetMetadataDir())
}

func (e *Ego) LoadMetadata() error {
	meta, err := LoadMetaRepoData(e.Config.GetMetadataDir())
	if err != nil {
		return err
	}
	e.Meta = meta
	return nil
}

func (e *Ego) ResolveKits() (*KitsResolution, error) {
	if e.Meta == nil {
		if err := e.LoadMetadata(); err != nil {
			return nil, err
		}
	}
	return ResolveKits(e.Config, e.Meta)
}

// GetSyncOwner returns the uid/gid of the user to use for the
// files of the meta-repo and kits. If the meta-repo directory exists
// it's used the owner of the directory else the sync_user.
func (e *Ego) GetSyncOwner() (int, int, error) {
	metaRepoPath := e.Config.GetMetaRepoPath()
	if info, err := os.Stat(metaRepoPath); err == nil {
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			return int(st.Uid), int(st.Gid), nil
		}
	}

	u, err := user.Lookup(e.Config.GetSyncUser())
	if err != nil {
		return -1, -1, fmt.Errorf("error on retrieve sync user %s: %s",
			e.Config.GetSyncUser(), err.Error())
	}
	uid, _ := strconv.Atoi(u.Uid)
	gid, _ := strconv.Atoi(u.Gid)
	return uid, gid, nil
}

// chownR changes the owner of all files under the directory.
func chownR(dir string, uid, gid int) error {
	return filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			if int(st.Uid) == uid && int(st.Gid) == gid {
				return nil
			}
		}
		return os.Lchown(p, uid, gid)
	})
}

// GetKitDir returns the directory of the kit. The custom kits
// are stored under the extra kits path.
func (e *Ego) GetKitDir(kit *EgoKit) string {
	if kit.Source == KitSourceCustom {
		return filepath.Join(e.Config.GetExtraKitsRoot(), kit.Name)
	}
	return filepath.Join(e.Config.GetKitsRoot(), kit.Name)
}

// GetUnprefixedKitDir returns the directory of the kit without
// the ROOT prefix. This is the path used in the repos.conf files.
func (e *Ego) GetUnprefixedKitDir(kit *EgoKit) string {
	if kit.Source == KitSourceCustom {
		return filepath.Join(e.Config.GetUnprefixedExtraKitsRoot(), kit.Name)
	}
	return filepath.Join(e.Config.GetUnprefixedKitsRoot(), kit.Name)
}

// GetDefaultPythonProfile returns the python profile to use when
// it isn't defined in the make.profile/parent file. The value is
// read from the python_profile option of the config, then from
// the default_python_profile field of the meta-repo kit-info.json
// file and as fallback it's used the default value.
func (e *Ego) GetDefaultPythonProfile() string {
	if e.Config.PythonProfile != "" {
		return e.Config.PythonProfile
	}
	if e.Meta != nil && e.Meta.KitInfo != nil &&
		e.Meta.KitInfo.DefaultPythonProfile != "" {
		return e.Meta.KitInfo.DefaultPythonProfile
	}
	return specs.EGO_DEFAULT_PYTHON_PROFILE
}

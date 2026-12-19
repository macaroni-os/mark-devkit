/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package kit

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/macaroni-os/macaronictl/pkg/utils"
)

// RunCommunity generates the kits.json file of a community
// repository from the specfile in input.
func (r *ReleaseBot) RunCommunity(specfile string, opts *ReleaseOpts) error {
	spec := specs.NewCommunitySpec()

	err := spec.LoadFile(specfile)
	if err != nil {
		return err
	}

	err = spec.Validate()
	if err != nil {
		return fmt.Errorf("invalid specfile %s: %s", specfile, err.Error())
	}

	// Check that the branches of the kits exist.
	for _, kit := range spec.Community.Kits {
		if kit.Branch == "" {
			continue
		}
		exists, err := BranchExists(kit.Url, kit.Branch)
		if err != nil {
			return fmt.Errorf("error on check branch %s of kit %s: %s",
				kit.Branch, kit.Name, err.Error())
		}
		if !exists {
			return fmt.Errorf("branch %s of kit %s not found", kit.Branch, kit.Name)
		}
	}

	target := &spec.Community.Target

	// Clone target repository
	err = r.cloneTargetKit(target, opts)
	if err != nil {
		return err
	}

	err = r.prepareCommunityFile(spec)
	if err != nil {
		return err
	}

	if len(r.files2Add) > 0 {
		err = r.bumpRelease(target, "Bump community kits", opts)
		if err != nil {
			return err
		}
	} else {
		r.Logger.InfoC(fmt.Sprintf(":check_mark_button:[%s] kits already updated.",
			target.Name))
	}

	if opts.Push {
		repoDir := filepath.Join(r.GetTargetDir(), target.Name)

		pushOpts := NewPushOptions()
		err = Push(repoDir, pushOpts)
		if err != nil {
			return err
		}
	}

	return nil
}

// prepareCommunityFile writes the kits.json file. The bump date is
// updated only if the content of the file is changed.
func (r *ReleaseBot) prepareCommunityFile(spec *specs.CommunitySpec) error {
	target := &spec.Community.Target
	file := filepath.Join(r.GetTargetDir(), target.Name, specs.EGO_COMMUNITY_KITS_FILE)
	community := spec.GetEgoCommunity()

	if utils.Exists(file) {
		current, err := specs.LoadEgoCommunity(file)
		if err != nil {
			r.Logger.Warning(fmt.Sprintf("%s. The file will be replaced.", err.Error()))
		} else if current.SameContent(community) {
			return nil
		}
	}

	community.BumpDate = time.Now().UTC().Format(time.RFC3339)

	data, err := community.Json()
	if err != nil {
		return err
	}

	err = os.WriteFile(file, data, 0644)
	if err != nil {
		return err
	}
	r.files2Add = append(r.files2Add, file)

	return nil
}

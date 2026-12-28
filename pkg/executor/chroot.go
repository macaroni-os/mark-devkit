/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package executor

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	specs "github.com/macaroni-os/mark-devkit/pkg/specs"
)

const (
	FchrootBackend = "fchroot"
	NativeBackend  = "native"
	BuildahBackend = "buildah"
)

// ChrootBackends is the list of the supported chroot backends.
var ChrootBackends = []string{FchrootBackend, NativeBackend, BuildahBackend}

// ChrootExecutor runs a command inside a rootfs.
// The binds map contains the sources by target.
type ChrootExecutor interface {
	RunCommandWithOutput(
		command string, envs map[string]string,
		outBuffer, errBuffer io.WriteCloser,
		entrypoint []string,
		rootfsdir string,
		binds map[string]string) (int, error)
}

type ChrootOpts struct {
	// Chroot backend. If empty fchroot is used.
	Backend string
	// Anise configuration file with the box options.
	// Used only by the native and buildah backends.
	BoxConfig string
	Quiet     bool
	Fchroot   *FchrootOpts
}

// sortedTargets returns the targets of the binds sorted: in this way
// a parent path is always mounted before its children.
func sortedTargets(binds map[string]string) []string {
	return slices.Sorted(maps.Keys(binds))
}

func isFchroot(backend string) bool {
	return backend == "" || backend == FchrootBackend
}

// ApplyJobBox integrates the options with the chroot_box section of the job.
// The options already defined (from CLI) win over the options of the job.
//
// It returns the function to call at the end of the job to remove the
// temporary file created when there are inline options.
func (o *ChrootOpts) ApplyJobBox(box *specs.ChrootBox) (func(), error) {
	cleanup := func() {}

	if box != nil {
		fromJob := o.Backend == ""
		if fromJob {
			o.Backend = box.Backend
		}
		if isFchroot(o.Backend) {
			if fromJob && (box.Config != "" || box.HasInlineOpts()) {
				return cleanup, fmt.Errorf(
					"The chroot_box options require the backend %s or %s",
					NativeBackend, BuildahBackend)
			}
		} else if o.BoxConfig == "" {
			o.BoxConfig = box.Config
			if box.HasInlineOpts() {
				file, err := WriteBoxConfig(box.Config, box)
				if err != nil {
					return cleanup, err
				}
				o.BoxConfig = file
				cleanup = func() { os.Remove(file) }
			}
		}
	}

	return cleanup, nil
}

// Validate checks if the options are supported by the selected backend.
func (o *ChrootOpts) Validate() error {
	if isFchroot(o.Backend) {
		if o.BoxConfig != "" {
			return fmt.Errorf(
				"The box config is not supported by the fchroot backend")
		}
		return nil
	}

	if !slices.Contains(ChrootBackends, o.Backend) {
		return fmt.Errorf("Invalid chroot backend %s. Supported values: %s",
			o.Backend, strings.Join(ChrootBackends, ", "))
	}

	if o.Fchroot != nil && (o.Fchroot.Cpu != "" || o.Fchroot.Debug) {
		return fmt.Errorf(
			"The fchroot options (cpu, debug) are not supported by the %s backend",
			o.Backend)
	}

	// NOTE: Anise ignores a missing configuration file.
	if o.BoxConfig != "" {
		if _, err := os.Stat(o.BoxConfig); err != nil {
			return fmt.Errorf("Invalid box config: %w", err)
		}
	}

	return nil
}

// NewChrootExecutor returns the executor of the selected backend.
func NewChrootExecutor(c *specs.MarkDevkitConfig, o *ChrootOpts) (ChrootExecutor, error) {
	if err := o.Validate(); err != nil {
		return nil, err
	}

	if isFchroot(o.Backend) {
		fopts := o.Fchroot
		if fopts == nil {
			fopts = NewFchrootOpts()
		}
		ans := NewFchrootExecutor(c, fopts)
		ans.Quiet = o.Quiet
		return ans, nil
	}

	ans := NewAniseBoxExecutor(c, o.Backend, o.BoxConfig)
	ans.Quiet = o.Quiet
	return ans, nil
}

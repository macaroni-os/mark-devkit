/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package packer

import (
	"fmt"
	"os"
	"path/filepath"

	specs "github.com/macaroni-os/mark-devkit/pkg/specs"
)

func (p *Packer) checkISO(out *specs.JobOutput) error {
	image := filepath.Join(out.Dir, out.Name)
	info, err := os.Lstat(image)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("ISO hook must produce a non-empty regular file at %s", image)
	}
	return nil
}

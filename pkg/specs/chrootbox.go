/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// ChrootBox defines the backend used to run the chroot hooks of a job.
// The options could be defined through an anise configuration file, inline
// or with both: the inline options override the options of the file.
type ChrootBox struct {
	// Backend: fchroot, native, buildah
	Backend string `yaml:"backend,omitempty" json:"backend,omitempty"`
	// Path of the anise configuration file with the box section.
	Config string `yaml:"config,omitempty" json:"config,omitempty"`

	NativeOpts  *BoxNativeOpts  `yaml:"native_opts,omitempty" json:"native_opts,omitempty"`
	BuildahOpts *BoxBuildahOpts `yaml:"buildah_opts,omitempty" json:"buildah_opts,omitempty"`
}

// BoxNativeOpts contains the box.native_opts options of anise.
// The mounts option isn't available: the mounts are defined by chroot_binds.
type BoxNativeOpts struct {
	Cpu string `yaml:"cpu,omitempty" json:"cpu,omitempty"`
	// Pointer to permit the override of the value of the file with false.
	NoBind *bool `yaml:"nobind,omitempty" json:"nobind,omitempty"`
}

// UnmarshalYAML refuses the mounts option of anise, otherwise it
// would be silently ignored.
func (o *BoxNativeOpts) UnmarshalYAML(node *yaml.Node) error {
	type opts BoxNativeOpts
	data := struct {
		opts   `yaml:",inline"`
		Mounts yaml.Node `yaml:"mounts"`
	}{}
	if err := node.Decode(&data); err != nil {
		return err
	}
	if !data.Mounts.IsZero() {
		return fmt.Errorf(
			"line %d: mounts not supported in native_opts: use chroot_binds",
			data.Mounts.Line)
	}
	*o = BoxNativeOpts(data.opts)
	return nil
}

// BoxBuildahOpts contains the box.buildah_opts options of anise.
type BoxBuildahOpts struct {
	Isolation string   `yaml:"isolation,omitempty" json:"isolation,omitempty"`
	Args      []string `yaml:"args,omitempty" json:"args,omitempty"`
}

// HasInlineOpts returns true if there are options defined inline.
func (b *ChrootBox) HasInlineOpts() bool {
	return b.NativeOpts != nil || b.BuildahOpts != nil
}

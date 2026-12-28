/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package executor_test

import (
	"os"
	"path/filepath"

	. "github.com/macaroni-os/mark-devkit/pkg/executor"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Job chroot_box", func() {
	inline := &specs.BoxNativeOpts{Cpu: "max"}
	noop := func(o *ChrootOpts, box *specs.ChrootBox) error {
		cleanup, err := o.ApplyJobBox(box)
		cleanup()
		return err
	}

	It("maintains the options without the section", func() {
		o := &ChrootOpts{}
		Expect(noop(o, nil)).To(Succeed())
		Expect(*o).To(Equal(ChrootOpts{}))
	})
	It("uses backend and file of the job", func() {
		o := &ChrootOpts{}
		Expect(noop(o, &specs.ChrootBox{Backend: "native", Config: "/a.yaml"})).To(Succeed())
		Expect(o.Backend).To(Equal("native"))
		Expect(o.BoxConfig).To(Equal("/a.yaml"))
	})
	It("gives precedence to the CLI", func() {
		o := &ChrootOpts{Backend: "buildah", BoxConfig: "/cli.yaml"}
		Expect(noop(o, &specs.ChrootBox{Backend: "native", Config: "/a.yaml",
			NativeOpts: inline})).To(Succeed())
		Expect(o.Backend).To(Equal("buildah"))
		Expect(o.BoxConfig).To(Equal("/cli.yaml"))

		o = &ChrootOpts{Backend: "fchroot"}
		Expect(noop(o, &specs.ChrootBox{Backend: "native", NativeOpts: inline})).To(Succeed())
		Expect(o.BoxConfig).To(BeEmpty())
	})
	It("rejects options with fchroot", func() {
		Expect(noop(&ChrootOpts{}, &specs.ChrootBox{NativeOpts: inline})).ToNot(Succeed())
		Expect(noop(&ChrootOpts{}, &specs.ChrootBox{
			Backend: "fchroot", Config: "/a.yaml"})).ToNot(Succeed())
	})
	It("merges the inline options over the file", func() {
		base := filepath.Join(GinkgoT().TempDir(), "a.yaml")
		Expect(os.WriteFile(base, []byte(`
general:
  debug: true
box:
  native_opts:
    cpu: old
    nobind: true
    mounts: [/a]
`), 0644)).To(Succeed())
		disabled := false
		o := &ChrootOpts{}
		cleanup, err := o.ApplyJobBox(&specs.ChrootBox{
			Backend: "native", Config: base,
			NativeOpts:  &specs.BoxNativeOpts{Cpu: "max", NoBind: &disabled},
			BuildahOpts: &specs.BoxBuildahOpts{Args: []string{"--cap-add=all"}},
		})
		Expect(err).ToNot(HaveOccurred())
		data, err := os.ReadFile(o.BoxConfig)
		Expect(err).ToNot(HaveOccurred())
		Expect(string(data)).To(MatchYAML(`
general:
  debug: true
box:
  native_opts:
    cpu: max
    nobind: false
    mounts: [/a]
  buildah_opts:
    args: ["--cap-add=all"]
`))
		cleanup()
		Expect(o.BoxConfig).ToNot(BeAnExistingFile())
		Expect(base).To(BeAnExistingFile())
	})
	It("reports a missing file", func() {
		Expect(noop(&ChrootOpts{}, &specs.ChrootBox{Backend: "native",
			Config: "/nonexistent.yaml", NativeOpts: inline})).ToNot(Succeed())
	})
	It("loads the section and resolves the path from the specfile", func() {
		spec := specs.NewMetroSpec()
		Expect(spec.LoadYaml([]byte(`
jobs:
- name: j
  workspacedir: ./ws
  options: {arch: arm64}
  chroot_box:
    backend: native
    config: "./box-{{ .Values.arch }}.yaml"
    native_opts: {cpu: max, nobind: true}
`), "x")).To(Succeed())
		r, err := spec.GetJob("j").Render("/specs/metro.yaml")
		Expect(err).ToNot(HaveOccurred())
		Expect(r.ChrootBox.Config).To(Equal("/specs/box-arm64.yaml"))
		Expect(r.ChrootBox.NativeOpts.Cpu).To(Equal("max"))
		Expect(*r.ChrootBox.NativeOpts.NoBind).To(BeTrue())
	})
	It("refuses the mounts: they are defined by chroot_binds", func() {
		err := specs.NewMetroSpec().LoadYaml([]byte(`
jobs:
- name: j
  chroot_box:
    backend: native
    native_opts: {mounts: ["/a:/b"]}
`), "x")
		Expect(err).To(MatchError(ContainSubstring("use chroot_binds")))
	})
})

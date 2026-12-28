/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package executor_test

import (
	"bytes"
	"os"
	"path/filepath"

	. "github.com/macaroni-os/mark-devkit/pkg/executor"
	log "github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type buffer struct{ bytes.Buffer }

func (b *buffer) Close() error { return nil }

var _ = Describe("Chroot executors", func() {
	config := specs.NewMarkDevkitConfig(nil)
	log.NewMarkDevkitLogger(config).SetAsDefault()

	Context("Options", func() {
		It("uses fchroot as default", func() {
			e, err := NewChrootExecutor(config, &ChrootOpts{})
			Expect(err).ToNot(HaveOccurred())
			Expect(e).To(BeAssignableToTypeOf(&FchrootExecutor{}))
		})
		It("selects the anise box", func() {
			for _, b := range []string{NativeBackend, BuildahBackend} {
				e, err := NewChrootExecutor(config, &ChrootOpts{
					Backend: b, BoxConfig: "/dev/null", Quiet: true,
					Fchroot: NewFchrootOpts()})
				Expect(err).ToNot(HaveOccurred())
				box := e.(*AniseBoxExecutor)
				Expect(box.Backend).To(Equal(b))
				Expect(box.BoxConfig).To(Equal("/dev/null"))
				Expect(box.Quiet).To(BeTrue())
			}
		})
		It("rejects invalid options", func() {
			for _, o := range []*ChrootOpts{
				{Backend: "foo"},
				{Backend: FchrootBackend, BoxConfig: "/dev/null"},
				{Backend: NativeBackend, BoxConfig: "/nonexistent.yaml"},
				{Backend: NativeBackend, Fchroot: &FchrootOpts{Cpu: "max"}},
				{Backend: NativeBackend, Fchroot: &FchrootOpts{Debug: true}},
			} {
				_, err := NewChrootExecutor(config, o)
				Expect(err).To(HaveOccurred())
			}
		})
	})

	Context("Fchroot", func() {
		It("sorts the binds by target", func() {
			o := &FchrootOpts{}
			Expect(o.GetFlags(map[string]string{
				"/mnt/x/y": "/a", "/mnt/x": "/z", "/mnt/w": "/a",
			})).To(Equal([]string{
				"--bind=/a:/mnt/w", "--bind=/z:/mnt/x", "--bind=/a:/mnt/x/y",
			}))
		})
	})

	Context("Anise box", func() {
		It("creates the arguments", func() {
			e := NewAniseBoxExecutor(config, NativeBackend, "/box.yaml")
			args, err := e.GetArgs("echo a", map[string]string{"B": "2", "PATH": "/bin"},
				[]string{"/bin/bash", "-ec"}, "/rootfs",
				map[string]string{"/mnt/x/y": "/a", "/mnt/x": "/z", "/mnt/w": "/a"})
			Expect(err).ToNot(HaveOccurred())
			Expect(args).To(Equal([]string{
				"box", "exec", "--config", "/box.yaml",
				"--backend", "native", "--rootfs", "/rootfs",
				"--entrypoint", "/bin/bash",
				"--mount", "/a:/mnt/w", "--mount", "/z:/mnt/x", "--mount", "/a:/mnt/x/y",
				"--env", "B=2", "--env", "HOME=/root", "--env", "PATH=/bin",
				"--", "-ec", "echo a",
			}))
		})
		It("uses bash without an entrypoint", func() {
			e := NewAniseBoxExecutor(config, NativeBackend, "")
			args, err := e.GetArgs("ls", nil, nil, "/rootfs", nil)
			Expect(err).ToNot(HaveOccurred())
			Expect(args).To(ContainElements("--entrypoint", "/bin/bash"))
			Expect(args[len(args)-3:]).To(Equal([]string{"--", "-c", "ls"}))
		})
		It("rejects a bind with a colon", func() {
			e := NewAniseBoxExecutor(config, NativeBackend, "")
			_, err := e.GetArgs("ls", nil, nil, "/rootfs",
				map[string]string{"/c": "/a:b"})
			Expect(err).To(HaveOccurred())
		})

		run := func(script string) (int, error, string, string) {
			bin := filepath.Join(GinkgoT().TempDir(), "fake-anise")
			Expect(os.WriteFile(bin, []byte("#!/bin/sh\n"+script), 0755)).To(Succeed())
			e := NewAniseBoxExecutor(config, NativeBackend, "")
			e.Binary = bin
			e.Quiet = true
			out, stderr := &buffer{}, &buffer{}
			res, err := e.RunCommandWithOutput("ls", nil, out, stderr, nil, "/r", nil)
			return res, err, out.String(), stderr.String()
		}
		It("returns exit code and output", func() {
			res, err, out, stderr := run("echo out; echo err >&2; exit 42")
			Expect(err).ToNot(HaveOccurred())
			Expect(res).To(Equal(42))
			Expect(out).To(Equal("out\n"))
			Expect(stderr).To(Equal("err\n"))

			res, err, _, _ = run("exit 0")
			Expect(err).ToNot(HaveOccurred())
			Expect(res).To(Equal(0))
		})
		It("returns an exit code > 0 when killed by a signal", func() {
			res, err, _, _ := run("kill -KILL $$")
			Expect(err).ToNot(HaveOccurred())
			Expect(res).To(Equal(137))
		})
		It("returns an error without anise", func() {
			e := NewAniseBoxExecutor(config, NativeBackend, "")
			e.Binary = "/nonexistent/anise"
			_, err := e.RunCommandWithOutput("ls", nil, &buffer{}, &buffer{}, nil, "/r", nil)
			Expect(err).To(HaveOccurred())
		})
	})
})

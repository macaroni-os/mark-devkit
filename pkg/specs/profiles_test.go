/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs_test

import (
	"os"
	"path/filepath"

	. "github.com/macaroni-os/mark-devkit/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Profiles spec", func() {

	load := func(content string) (*EgoProfilesSpec, error) {
		file := filepath.Join(GinkgoT().TempDir(), EGO_PROFILES_FILE)
		Expect(os.WriteFile(file, []byte(content), 0644)).To(Succeed())
		return LoadEgoProfilesSpec(file)
	}

	It("Load", func() {
		s, err := load(`
version: 1
profiles:
  arch: mark/arch/
  build: mark/build
  flavor: ./mark/flavors
  mix-ins: mark/mix-ins
  python: funtoo/kits/python-kit
`)
		Expect(err).Should(BeNil())
		Expect(s.GetPath("arch")).To(Equal("mark/arch"))
		Expect(s.GetPath("flavor")).To(Equal("mark/flavors"))
		Expect(s.GetPath("python")).To(Equal("funtoo/kits/python-kit"))
		Expect(s.GetPath("subarch")).To(BeEmpty())
	})

	DescribeTable("Invalid", func(content, msg string) {
		_, err := load(content)
		Expect(err).To(MatchError(ContainSubstring(msg)))
	},
		Entry("version", "version: 2\n", "version 2 not supported"),
		Entry("key", "profiles:\n  subarch: a\n", "key subarch not supported"),
		Entry("empty path", "profiles:\n  flavor: ''\n", "key flavor without path"),
		Entry("same directory", "profiles:\n  flavor: mark/a\n  mix-ins: mark/a/\n",
			"keys flavor and mix-ins use the same directory mark/a"),
		Entry("absolute path", "profiles:\n  flavor: /mark/a\n", "must be relative"),
		Entry("parent path", "profiles:\n  flavor: ../a\n", "must be relative"),
		Entry("yaml", "profiles: [", "error on parse file"),
	)
})

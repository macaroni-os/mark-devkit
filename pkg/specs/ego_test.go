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

var _ = Describe("Ego Config Test", func() {

	Context("Legacy ego.conf", func() {
		It("Parse", func() {
			file := filepath.Join(GinkgoT().TempDir(), "ego.conf")
			os.WriteFile(file, []byte(`[global]
release = mark-unstable
python_kit_profile = mark
sync_base_url = https://github.com/macaroni-os/{repo}
kits_depth = 5

[kits]
games-kit = skip
core-kit = mark-testing
`), 0644)

			c, err := LoadEgoConfig(file, "/")
			Expect(err).Should(BeNil())
			Expect(c.Format).To(Equal(EGO_CONFIG_FORMAT_INI))
			Expect(c.GetRelease()).To(Equal("mark-unstable"))
			Expect(c.PythonProfile).To(Equal("mark"))
			Expect(c.GetKitsDepth()).To(Equal(5))
			Expect(c.IsKitDisabled("games-kit")).To(BeTrue())
			Expect(c.GetKitBranch("core-kit")).To(Equal("mark-testing"))
			Expect(c.GetMetaRepoUrl()).To(Equal("https://github.com/macaroni-os/meta-repo"))
			Expect(c.GetKitUrl("core-kit")).To(Equal("https://github.com/macaroni-os/core-kit"))
			Expect(c.GetMainRepo()).To(Equal("core-kit"))
			Expect(c.GetProfilesRepos()).To(Equal([]string{"core-kit"}))
			Expect(c.Write()).ShouldNot(BeNil())
		})
	})

	Context("mark-ego.yml", func() {
		var file string
		var c *EgoConfig
		var err error

		BeforeEach(func() {
			file = filepath.Join(GinkgoT().TempDir(), "mark-ego.yml")
			os.WriteFile(file, []byte(`
release: mark-testing
meta_repo_url: https://gitlab.com/myorg/meta-repo
main_repo: mark-kit
profiles_repos:
- foo-kit
- mark-kit
- foo-kit
extra_kits:
- name: kit-extra1
  priority: 10
  url: https://myrepo.git
`), 0644)
			c, err = LoadEgoConfig(file, "/myroot")
		})

		It("Parse", func() {
			Expect(err).Should(BeNil())
			Expect(c.Format).To(Equal(EGO_CONFIG_FORMAT_YAML))
			Expect(c.GetRelease()).To(Equal("mark-testing"))
			Expect(c.IsLocalMeta()).To(BeFalse())
			Expect(c.GetKitUrl("core-kit")).To(Equal("https://gitlab.com/myorg/core-kit"))
			Expect(c.GetMainRepo()).To(Equal("mark-kit"))
			Expect(c.GetProfilesRepos()).To(Equal([]string{"mark-kit", "foo-kit"}))
			Expect(c.GetMetaRepoPath()).To(Equal("/myroot/var/git/meta-repo"))
			Expect(c.GetKitsRoot()).To(Equal("/myroot/var/git/meta-repo/kits"))
			Expect(c.GetUnprefixedKitsRoot()).To(Equal("/var/git/meta-repo/kits"))
			Expect(c.GetExtraKitsRoot()).To(Equal("/myroot/var/git/extra-kits"))
			Expect(c.GetUnprefixedExtraKitsRoot()).To(Equal("/var/git/extra-kits"))
			c.ExtraKitsPath = "extra-kits"
			Expect(c.GetExtraKitsRoot()).To(Equal("/myroot/var/git/meta-repo/extra-kits"))
			c.ExtraKitsPath = ""
			Expect(len(c.ExtraKits)).To(Equal(1))
			Expect(c.ExtraKits[0].GetPriority()).To(Equal(10))
		})

		It("Enable/Disable", func() {
			c.EnableKit("xlibre-kit")
			c.DisableKit("games-kit")
			c.EnableKitProfile("xlibre")
			Expect(c.Write()).Should(BeNil())

			c2, err := LoadEgoConfig(file, "/")
			Expect(err).Should(BeNil())
			Expect(c2.IsKitEnabled("xlibre-kit")).To(BeTrue())
			Expect(c2.IsKitDisabled("games-kit")).To(BeTrue())
			Expect(c2.IsKitProfileEnabled("xlibre")).To(BeTrue())

			c2.DisableKit("xlibre-kit")
			Expect(c2.IsKitEnabled("xlibre-kit")).To(BeFalse())
			Expect(c2.IsKitDisabled("xlibre-kit")).To(BeTrue())
		})

		It("Add extra kit", func() {
			priority := 20
			Expect(c.AddExtraKit(&ReposcanKit{Name: "kit-extra1", Url: "https://x"})).ShouldNot(BeNil())
			Expect(c.AddExtraKit(&ReposcanKit{Name: "kit-extra2"})).ShouldNot(BeNil())
			Expect(c.AddExtraKit(&ReposcanKit{
				Name: "kit-extra2", Url: "https://kit-extra2.git", Priority: &priority,
			})).Should(BeNil())
			Expect(c.Write()).Should(BeNil())

			c2, err := LoadEgoConfig(file, "/")
			Expect(err).Should(BeNil())
			Expect(len(c2.ExtraKits)).To(Equal(2))
			Expect(c2.GetExtraKit("kit-extra2").Url).To(Equal("https://kit-extra2.git"))
			Expect(c2.GetExtraKit("kit-extra2").GetPriority()).To(Equal(20))

			c2.DisableKit("kit-extra2")
			Expect(c2.RemoveExtraKit("kit-extra2")).Should(BeNil())
			Expect(c2.RemoveExtraKit("kit-extra2")).ShouldNot(BeNil())
			Expect(c2.GetExtraKit("kit-extra2")).To(BeNil())
			Expect(c2.IsKitDisabled("kit-extra2")).To(BeFalse())
			Expect(len(c2.ExtraKits)).To(Equal(1))
		})
	})

	Context("Extra kit definition directories", func() {
		It("loads the default directory under ROOT without a main configuration", func() {
			root := GinkgoT().TempDir()
			dir := JoinRootPath(root, EGO_DEFAULT_EXTRA_KITS_DIR)
			Expect(os.MkdirAll(dir, 0755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(dir, "external.yml"),
				[]byte("name: external-kit\nurl: https://example.org/external.git\n"), 0644)).To(Succeed())

			c, err := LoadEgoConfig("", root)
			Expect(err).NotTo(HaveOccurred())
			Expect(c.GetExtraKit("external-kit")).NotTo(BeNil())
			Expect(c.ExtraKits).To(BeEmpty())
			Expect(c.RemoveExtraKit("external-kit")).To(MatchError(ContainSubstring("extra_kits_dirs")))
			c.DisableKit("external-kit")
			Expect(c.Write()).To(Succeed())
			contents, err := os.ReadFile(c.File)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(contents)).To(ContainSubstring("disabled_kits:"))
			Expect(string(contents)).NotTo(ContainSubstring("https://example.org/external.git"))
		})

		It("loads multiple configured directories and reports duplicate names", func() {
			root := GinkgoT().TempDir()
			first := JoinRootPath(root, "/first")
			second := JoinRootPath(root, "/second")
			Expect(os.Mkdir(first, 0755)).To(Succeed())
			Expect(os.Mkdir(second, 0755)).To(Succeed())
			file := filepath.Join(root, "mark-ego.yml")
			Expect(os.WriteFile(file, []byte(`extra_kits_dirs: [/first, /missing, /second]
extra_kits:
  - name: inline-kit
    url: https://example.org/inline.git
`), 0644)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(first, "one.yml"),
				[]byte("name: first-kit\nurl: https://example.org/first.git\n"), 0644)).To(Succeed())
			fragment := filepath.Join(second, "two.yml")
			Expect(os.WriteFile(fragment,
				[]byte("name: second-kit\nurl: https://example.org/second.git\n"), 0644)).To(Succeed())

			c, err := LoadEgoConfig(file, root)
			Expect(err).NotTo(HaveOccurred())
			Expect(c.GetExtraKits()).To(HaveLen(3))
			Expect(c.AddExtraKit(&ReposcanKit{Name: "second-kit", Url: "https://example.org/dup.git"})).
				To(MatchError(ContainSubstring("already present")))

			Expect(os.WriteFile(fragment,
				[]byte("name: inline-kit\nurl: https://example.org/dup.git\n"), 0644)).To(Succeed())
			_, err = LoadEgoConfig(file, root)
			Expect(err).To(MatchError(And(ContainSubstring(fragment), ContainSubstring(file))))
		})

		It("loads .yaml files and follows the symlinks", func() {
			root := GinkgoT().TempDir()
			dir := JoinRootPath(root, EGO_DEFAULT_EXTRA_KITS_DIR)
			Expect(os.MkdirAll(dir, 0755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(dir, "yaml.yaml"),
				[]byte("name: yaml-kit\nurl: https://example.org/yaml.git\n"), 0644)).To(Succeed())
			target := filepath.Join(root, "linked.yml")
			Expect(os.WriteFile(target,
				[]byte("name: linked-kit\nurl: https://example.org/linked.git\n"), 0644)).To(Succeed())
			Expect(os.Symlink(target, filepath.Join(dir, "linked.yml"))).To(Succeed())
			Expect(os.Mkdir(filepath.Join(dir, "subdir.yml"), 0755)).To(Succeed())

			c, err := LoadEgoConfig("", root)
			Expect(err).NotTo(HaveOccurred())
			Expect(c.GetExtraKit("yaml-kit")).NotTo(BeNil())
			Expect(c.GetExtraKit("linked-kit")).NotTo(BeNil())
			Expect(c.GetExtraKits()).To(HaveLen(2))
		})
	})

	Context("Local meta", func() {
		c := NewEgoConfig()
		c.MetaRepoUrl = "file:///var/tmp/meta"

		It("Check", func() {
			Expect(c.IsLocalMeta()).To(BeTrue())
			Expect(c.GetMetadataDir()).To(Equal("/var/tmp/meta"))
		})
	})
})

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

	Context("Local meta", func() {
		c := NewEgoConfig()
		c.MetaRepoUrl = "file:///var/tmp/meta"

		It("Check", func() {
			Expect(c.IsLocalMeta()).To(BeTrue())
			Expect(c.GetMetadataDir()).To(Equal("/var/tmp/meta"))
		})
	})
})

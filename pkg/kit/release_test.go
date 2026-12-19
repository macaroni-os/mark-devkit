/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package kit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/macaroni-os/mark-devkit/pkg/logger"
	"github.com/macaroni-os/mark-devkit/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestKit(t *testing.T) {
	RegisterFailHandler(Fail)
	logger.NewMarkDevkitLogger(specs.NewMarkDevkitConfig(nil)).SetAsDefault()
	RunSpecs(t, "Kit Suite")
}

const releaseBase = `
release:
  target:
    name: meta-repo
    url: https://example.com/meta-repo
    branch: mark-iii
  sources:
    - name: core-kit
      url: https://example.com/core-kit
      branch: mark-iii
      commit_sha1: aaaa
`

const releaseExtras = releaseBase + `
  extras:
    - name: xlibre-kit
      url: https://example.com/xlibre-kit
      branch: mark-xl
      commit_sha1: bbbb
      priority: 5
      depth: 3
  kit_profiles:
    xlibre:
      conflicts: [xorg-kit]
      depends: [core-kit]
  default_python_profile: mark
`

var _ = Describe("Bump release", func() {

	var bot *ReleaseBot

	generate := func(data string) (*specs.MetaKitInfo, map[string]map[string]interface{}) {
		release := specs.NewKitReleaseSpec()
		Expect(release.LoadYaml([]byte(data), "test.yml")).To(Succeed())
		Expect(release.Release.Validate()).To(Succeed())
		bot.files2Add = nil
		Expect(bot.prepareReposConfDir(release, NewReleaseOpts())).To(Succeed())
		Expect(bot.prepareMetadataDir(release, NewReleaseOpts())).To(Succeed())

		dir := filepath.Join(bot.GetTargetDir(), "meta-repo", "metadata")
		info := &specs.MetaKitInfo{}
		content, err := os.ReadFile(filepath.Join(dir, "kit-info.json"))
		Expect(err).Should(BeNil())
		Expect(json.Unmarshal(content, info)).To(Succeed())
		sha1 := map[string]map[string]interface{}{}
		content, err = os.ReadFile(filepath.Join(dir, "kit-sha1.json"))
		Expect(err).Should(BeNil())
		Expect(json.Unmarshal(content, &sha1)).To(Succeed())
		return info, sha1
	}

	BeforeEach(func() {
		bot = NewReleaseBot(specs.NewMarkDevkitConfig(nil))
		bot.SetWorkDir(GinkgoT().TempDir())
	})

	It("Without the new fields", func() {
		info, sha1 := generate(releaseBase)
		// Stability and type are needed by the original ego tool.
		Expect(info.KitSettings).NotTo(BeEmpty())
		for name, s := range info.KitSettings {
			Expect(s.Stability).To(Equal(map[string]string{
				info.ReleaseDefs[name][0]: "prime"}), name)
			Expect(s.Type).To(Equal("auto"), name)
		}
		Expect(info.KitExtras).To(BeEmpty())
		Expect(info.KitProfiles).To(BeEmpty())
		Expect(info.DefaultPythonProfile).To(BeEmpty())
		Expect(sha1).To(HaveLen(1))
	})

	It("With extras, kit profiles and python profile", func() {
		info, sha1 := generate(releaseExtras)

		Expect(info.KitExtras).To(HaveLen(1))
		extra := info.KitExtras["xlibre-kit"]
		Expect(extra.Stability).To(Equal(map[string]string{"mark-xl": "prime"}))
		Expect(extra.Type).To(Equal("auto"))
		Expect(*extra.Priority).To(Equal(5))
		Expect(info.KitProfiles["xlibre"].Conflicts).To(Equal([]string{"xorg-kit"}))
		Expect(info.KitProfiles["xlibre"].Depends).To(Equal([]string{"core-kit"}))
		Expect(info.DefaultPythonProfile).To(Equal("mark"))

		Expect(sha1["core-kit"]["mark-iii"]).To(Equal("aaaa"))
		Expect(sha1["xlibre-kit"]["mark-xl"]).To(Equal(
			map[string]interface{}{"sha1": "bbbb", "depth": float64(3)}))

		// The extra kits must be not visible to the original ego tool.
		Expect(info.KitOrder).To(Equal([]string{"core-kit"}))
		Expect(info.KitSettings).NotTo(HaveKey("xlibre-kit"))
		Expect(info.ReleaseDefs).NotTo(HaveKey("xlibre-kit"))
		Expect(filepath.Join(bot.GetTargetDir(), "meta-repo", "repos.conf",
			"xlibre-kit")).NotTo(BeAnExistingFile())

		// A second bump without changes doesn't update the files.
		generate(releaseExtras)
		Expect(bot.files2Add).To(BeEmpty())
	})

	DescribeTable("Invalid extras", func(kit *specs.ReposcanKit, msg string) {
		r := &specs.KitRelease{
			Sources: []*specs.ReposcanKit{{Name: "core-kit"}},
			Extras:  []*specs.ReposcanKit{kit},
		}
		Expect(r.Validate()).To(MatchError(ContainSubstring(msg)))
	},
		Entry("name", &specs.ReposcanKit{Url: "u", Branch: "b"}, "without name"),
		Entry("url", &specs.ReposcanKit{Name: "x", Branch: "b"}, "without url"),
		Entry("branch", &specs.ReposcanKit{Name: "x", Url: "u"}, "without branch"),
		Entry("duplicate", &specs.ReposcanKit{Name: "core-kit", Url: "u", Branch: "b"},
			"already defined"),
	)
})

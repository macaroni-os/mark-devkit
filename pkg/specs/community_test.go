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

var _ = Describe("Community Test", func() {

	writeFile := func(content string) string {
		file := filepath.Join(GinkgoT().TempDir(), EGO_COMMUNITY_KITS_FILE)
		Expect(os.WriteFile(file, []byte(content), 0644)).To(Succeed())
		return file
	}

	Context("kits.json", func() {
		It("Load", func() {
			c, err := LoadEgoCommunity(writeFile(`{
  "version": 1,
  "bump_date": "2026-12-17T21:30:00Z",
  "description": "Foo community",
  "kits": [
    { "name": "foo-kit", "url": "https://example.com/foo-kit", "branch": "main" },
    { "name": "bar-kit", "url": "https://example.com/bar-kit", "priority": 10 }
  ]
}`))
			Expect(err).Should(BeNil())
			Expect(c.BumpDate).To(Equal("2026-12-17T21:30:00Z"))
			Expect(c.Description).To(Equal("Foo community"))
			Expect(c.Kits).To(HaveLen(2))
			Expect(c.GetKit("foo-kit").Branch).To(Equal("main"))
			Expect(*c.GetKit("bar-kit").Priority).To(Equal(10))
			Expect(c.GetKit("baz-kit")).To(BeNil())
		})

		DescribeTable("Invalid", func(content, msg string) {
			_, err := LoadEgoCommunity(writeFile(content))
			Expect(err).To(MatchError(ContainSubstring(msg)))
		},
			Entry("version", `{"version": 2}`, "version 2 not supported"),
			Entry("name", `{"kits": [{"url": "u"}]}`, "kit without name"),
			Entry("url", `{"kits": [{"name": "a"}]}`, "kit a without url"),
			Entry("duplicate", `{"kits": [{"name": "a", "url": "u"}, {"name": "a", "url": "u"}]}`,
				"kit a defined multiple times"),
			Entry("json", `{`, "error on parse file"),
		)

		It("Same content", func() {
			c1 := &EgoCommunity{Version: 1, BumpDate: "a",
				Kits: []*ReposcanKit{{Name: "a", Url: "u"}}}
			c2 := &EgoCommunity{Version: 1, BumpDate: "b",
				Kits: []*ReposcanKit{{Name: "a", Url: "u"}}}
			Expect(c1.SameContent(c2)).To(BeTrue())
			Expect(c1.BumpDate).To(Equal("a"))
			c2.Kits = []*ReposcanKit{{Name: "a", Url: "u", Branch: "b"}}
			Expect(c1.SameContent(c2)).To(BeFalse())
		})
	})

	Context("Specfile", func() {
		It("Load", func() {
			s := NewCommunitySpec()
			Expect(s.LoadYaml([]byte(`
community:
  description: Foo community
  target:
    name: community-kits
    url: https://example.com/community-kits
    branch: main
  kits:
    - name: foo-kit
      url: https://example.com/foo-kit
      branch: main
`), "test.yml")).To(Succeed())
			Expect(s.Validate()).To(Succeed())
			c := s.GetEgoCommunity()
			Expect(c.Version).To(Equal(EGO_COMMUNITY_VERSION))
			Expect(c.Description).To(Equal("Foo community"))
			Expect(c.Kits).To(HaveLen(1))
		})

		DescribeTable("Invalid", func(spec *CommunitySpec, msg string) {
			Expect(spec.Validate()).To(MatchError(ContainSubstring(msg)))
		},
			Entry("community", &CommunitySpec{}, "community section not defined"),
			Entry("target name", &CommunitySpec{Community: &CommunityRelease{
				Target: KitReleaseTarget{Url: "u", Branch: "b"}}}, "target without name"),
			Entry("target branch", &CommunitySpec{Community: &CommunityRelease{
				Target: KitReleaseTarget{Name: "n", Url: "u"}}}, "target without branch"),
			Entry("target url", &CommunitySpec{Community: &CommunityRelease{
				Target: KitReleaseTarget{Name: "n", Branch: "b"}}}, "Target repo url not present"),
			Entry("kit", &CommunitySpec{Community: &CommunityRelease{
				Target: KitReleaseTarget{Name: "n", Url: "u", Branch: "b"},
				Kits:   []*ReposcanKit{{Name: "a"}}}}, "kit a without url"),
		)
	})

	Context("Config", func() {
		It("Add and remove", func() {
			c := NewEgoConfig()
			Expect(c.AddCommunity(&ReposcanKit{Name: "foo", Url: "https://example.com/foo"})).To(Succeed())
			Expect(c.AddCommunity(&ReposcanKit{Name: "foo", Url: "https://example.com/bar"})).To(
				MatchError(ContainSubstring("already present")))
			Expect(c.AddCommunity(&ReposcanKit{Name: "bar", Url: "https://example.com/foo"})).To(
				MatchError(ContainSubstring("already present with name foo")))
			Expect(c.AddCommunity(&ReposcanKit{Name: "bar"})).To(
				MatchError(ContainSubstring("without url")))
			Expect(c.GetCommunity("foo")).NotTo(BeNil())

			data, err := c.Yaml()
			Expect(err).Should(BeNil())
			Expect(string(data)).To(ContainSubstring("communities_kits:\n  - name: foo\n"))

			Expect(c.RemoveCommunity("foo")).To(Succeed())
			Expect(c.RemoveCommunity("foo")).To(MatchError(ContainSubstring("not present")))
			Expect(c.CommunitiesKits).To(BeEmpty())
		})

		It("Communities root", func() {
			c := NewEgoConfig()
			c.RootPath = "/tmp/root"
			Expect(c.GetCommunitiesRoot()).To(Equal("/tmp/root/var/git/communities"))
		})
	})
})

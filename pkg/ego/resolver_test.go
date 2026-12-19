/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego_test

import (
	. "github.com/macaroni-os/mark-devkit/pkg/ego"
	"github.com/macaroni-os/mark-devkit/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func newTestMeta() *MetaRepoData {
	m := NewMetaRepoData("")
	m.KitInfo = &specs.MetaKitInfo{
		KitOrder: []string{"core-kit", "core-gl-kit", "xorg-kit", "games-kit"},
		KitSettings: map[string]specs.MetaKitSetting{
			"core-kit":    {},
			"core-gl-kit": {},
			"xorg-kit":    {},
			"games-kit":   {},
		},
		KitExtras: map[string]specs.MetaKitSetting{
			"xlibre-kit": {},
		},
		KitProfiles: map[string]specs.MetaKitProfile{
			"xlibre": {
				Conflicts: []string{"xorg-kit"},
				Depends:   []string{"core-kit", "core-gl-kit"},
			},
		},
		ReleaseDefs: map[string][]string{
			"core-kit":    {"mark-testing"},
			"core-gl-kit": {"mark-testing"},
			"xorg-kit":    {"mark-testing"},
			"games-kit":   {"mark-testing"},
		},
	}
	m.KitSha1 = map[string]map[string]interface{}{
		"core-kit": {"mark-testing": "aaaa"},
		"core-gl-kit": {"mark-testing": map[string]interface{}{
			"sha1": "bbbb", "depth": float64(10),
		}},
		"xorg-kit":   {"mark-testing": "cccc"},
		"games-kit":  {"mark-testing": "dddd"},
		"xlibre-kit": {"mark-testing": "eeee"},
	}
	return m
}

var _ = Describe("Kits Resolver", func() {

	Context("Default", func() {
		c := specs.NewEgoConfig()
		res, err := ResolveKits(c, newTestMeta())

		It("Resolve", func() {
			Expect(err).Should(BeNil())
			Expect(len(res.Kits)).To(Equal(5))
			Expect(len(res.GetEnabledKits())).To(Equal(4))
			Expect(res.GetKit("xlibre-kit").Enabled).To(BeFalse())
			Expect(res.GetKit("xlibre-kit").Source).To(Equal(KitSourceExtra))
			Expect(res.GetKit("core-kit").CommitSha1).To(Equal("aaaa"))
			Expect(res.GetKit("core-kit").Url).To(Equal("https://github.com/macaroni-os/core-kit"))
			Expect(res.GetKit("core-gl-kit").CommitSha1).To(Equal("bbbb"))
			Expect(*res.GetKit("core-gl-kit").Depth).To(Equal(10))
		})
	})

	Context("Disabled kits and custom kits", func() {
		c := specs.NewEgoConfig()
		c.DisabledKits = []string{"games-kit"}
		c.EnabledKits = []string{"xlibre-kit"}
		prio := 10
		c.ExtraKits = []*specs.ReposcanKit{
			{Name: "my-kit", Url: "https://myrepo.git", Priority: &prio},
		}
		res, err := ResolveKits(c, newTestMeta())

		It("Resolve", func() {
			Expect(err).Should(BeNil())
			Expect(res.GetKit("games-kit").Enabled).To(BeFalse())
			Expect(res.GetKit("xlibre-kit").Enabled).To(BeTrue())
			Expect(res.GetKit("my-kit").Enabled).To(BeTrue())
			Expect(res.GetKit("my-kit").Priority).To(Equal(10))
			Expect(*res.GetKit("my-kit").Depth).To(Equal(specs.EGO_DEFAULT_KITS_DEPTH))
			Expect(res.GetKit("my-kit").Source).To(Equal(KitSourceCustom))
		})
	})

	Context("Kit profile", func() {
		c := specs.NewEgoConfig()
		c.KitProfiles = []string{"xlibre"}
		res, err := ResolveKits(c, newTestMeta())

		It("Resolve", func() {
			Expect(err).Should(BeNil())
			Expect(res.GetKit("xlibre-kit").Enabled).To(BeTrue())
			Expect(res.GetKit("xorg-kit").Enabled).To(BeFalse())
			Expect(res.GetKit("core-gl-kit").Enabled).To(BeTrue())
		})
	})

	Context("Kit profile conflicts", func() {
		It("Enabled conflict", func() {
			c := specs.NewEgoConfig()
			c.KitProfiles = []string{"xlibre"}
			c.EnabledKits = []string{"xorg-kit"}
			_, err := ResolveKits(c, newTestMeta())
			Expect(err).ShouldNot(BeNil())
		})

		It("Disabled dependency", func() {
			c := specs.NewEgoConfig()
			c.KitProfiles = []string{"xlibre"}
			c.DisabledKits = []string{"core-gl-kit"}
			_, err := ResolveKits(c, newTestMeta())
			Expect(err).ShouldNot(BeNil())
		})

		It("Unknown profile", func() {
			c := specs.NewEgoConfig()
			c.KitProfiles = []string{"foo"}
			_, err := ResolveKits(c, newTestMeta())
			Expect(err).ShouldNot(BeNil())
		})
	})

	Context("Default branch", func() {
		m := newTestMeta()

		It("From release_defs", func() {
			Expect(m.GetDefaultBranch("core-kit")).To(Equal("mark-testing"))
		})

		It("From the only branch of kit-sha1.json", func() {
			Expect(m.GetDefaultBranch("xlibre-kit")).To(Equal("mark-testing"))
		})

		It("Without release_defs and with more branches", func() {
			m.KitSha1["xlibre-kit"]["mark-xl"] = "ffff"
			Expect(m.GetDefaultBranch("xlibre-kit")).To(BeEmpty())
		})
	})
})

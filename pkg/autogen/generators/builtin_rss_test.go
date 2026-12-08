/*
Copyright © 2024-2025 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package generators

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/geaaru/rest-guard/pkg/guard"
	guard_specs "github.com/geaaru/rest-guard/pkg/specs"
)

func TestRssGenerator(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "RSS Generator Suite")
}

var _ = Describe("RSS Generator", func() {
	Describe("extractVersionFromTitle", func() {
		It("should extract version from filename with dash separator", func() {
			result := extractVersionFromTitle("package-1.2.3.tar.gz", "")
			Expect(result).To(Equal("1.2.3"))
		})

		It("should extract version from filename with underscore separator", func() {
			result := extractVersionFromTitle("package_1.2.3.tar.gz", "")
			Expect(result).To(Equal("1.2.3"))
		})

		It("should extract version from path", func() {
			result := extractVersionFromTitle("/path/to/package-1.2.3.tar.gz", "")
			Expect(result).To(Equal("1.2.3"))
		})

		It("should extract version with custom matcher", func() {
			result := extractVersionFromTitle("version-2.0.0-release", "version-(\\d+\\.\\d+\\.\\d+)")
			Expect(result).To(Equal("2.0.0"))
		})

		It("should return empty string when no version found", func() {
			result := extractVersionFromTitle("no-version-here.txt", "")
			Expect(result).To(Equal(""))
		})

		It("should extract version from date-stamped filename", func() {
			result := extractVersionFromTitle("package-20221026.tar.gz", "")
			Expect(result).To(Equal("20221026"))
		})
	})

	Describe("collectVersionLinks", func() {
		It("should keep every source link and artifact name for a version", func() {
			items := []rssFeedItem{
				{Title: "/pkg/pkg-1.2.3.tar.xz", Download: "https://example.test/first", Name: "pkg-1.2.3.tar.xz"},
				{Title: "/pkg/pkg-1.2.3.tar.bz2", Download: "https://example.test/second", Name: "pkg-1.2.3.tar.bz2"},
				{Title: "/pkg/pkg-1.2.3.tar.xz", Download: "https://example.test/first", Name: "pkg-1.2.3.tar.xz"},
			}
			links := collectVersionLinks(items, "", defaultArtifactPatterns, defaultExcludePatterns)
			Expect(links["1.2.3"]).To(HaveLen(2))
			Expect(links["1.2.3"]).To(ContainElement(rssArtifact{
				Download: "https://example.test/first",
				Name:     "pkg-1.2.3.tar.xz",
			}))
			Expect(links["1.2.3"]).To(ContainElement(rssArtifact{
				Download: "https://example.test/second",
				Name:     "pkg-1.2.3.tar.bz2",
			}))
		})

		It("should keep media hashes from feed items", func() {
			items := []rssFeedItem{{
				Title:    "pkg-1.2.3.tar.gz",
				Download: "https://example.test/source",
				Name:     "pkg-1.2.3.tar.gz",
				MD5:      "ABC123",
			}}
			links := collectVersionLinks(items, "", defaultArtifactPatterns, defaultExcludePatterns)
			Expect(links["1.2.3"]).To(HaveLen(1))
			Expect(links["1.2.3"][0].MD5).To(Equal("ABC123"))
		})

		It("should skip excluded artifacts", func() {
			items := []rssFeedItem{
				{Title: "pkg-1.2.3.tar.gz", Download: "https://example.test/source", Name: "pkg-1.2.3.tar.gz"},
				{Title: "pkg-1.2.3-w32.zip", Download: "https://example.test/binary", Name: "pkg-1.2.3-w32.zip"},
			}
			links := collectVersionLinks(items, "", defaultArtifactPatterns, defaultExcludePatterns)
			Expect(links["1.2.3"]).To(HaveLen(1))
			Expect(links["1.2.3"][0].Download).To(Equal("https://example.test/source"))
		})

		It("should use the spec matcher", func() {
			items := []rssFeedItem{{Title: "pkg-4.5.6.tar.gz", Download: "https://example.test/source", Name: "pkg-4.5.6.tar.gz"}}
			links := collectVersionLinks(items, "", defaultArtifactPatterns, defaultExcludePatterns)
			Expect(links["4.5.6"]).To(HaveLen(1))
			Expect(links["4.5.6"][0].Download).To(Equal("https://example.test/source"))
		})
	})

	Describe("isDesiredArtifact", func() {
		It("should accept tarball files by default", func() {
			Expect(isDesiredArtifact("package-1.0.tar.gz", nil, nil)).To(BeTrue())
		})

		It("should accept bz2 files", func() {
			Expect(isDesiredArtifact("package-1.0.tar.bz2", nil, nil)).To(BeTrue())
		})

		It("should accept xz files", func() {
			Expect(isDesiredArtifact("package-1.0.tar.xz", nil, nil)).To(BeTrue())
		})

		It("should accept zst files", func() {
			Expect(isDesiredArtifact("package-1.0.tar.zst", nil, nil)).To(BeTrue())
		})

		It("should reject windows binaries", func() {
			Expect(isDesiredArtifact("package-1.0-win.exe", nil, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject linux binaries", func() {
			Expect(isDesiredArtifact("package-1.0-linux-amd64.deb", nil, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject git-hourly builds", func() {
			Expect(isDesiredArtifact("package-1.0-git-hourly.tar.gz", nil, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject git-daily builds", func() {
			Expect(isDesiredArtifact("package-1.0-git-daily.tar.gz", nil, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject snapshot builds", func() {
			Expect(isDesiredArtifact("package-1.0-snapshot.tar.gz", nil, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject dev builds", func() {
			Expect(isDesiredArtifact("package-1.0-dev.tar.gz", nil, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject rc builds", func() {
			Expect(isDesiredArtifact("package-1.0-rc1.tar.gz", nil, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject text files", func() {
			Expect(isDesiredArtifact("package-1.0.txt", nil, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject checksum files", func() {
			Expect(isDesiredArtifact("package-1.0.sha256", defaultArtifactPatterns, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject signature files", func() {
			Expect(isDesiredArtifact("package-1.0.asc", defaultArtifactPatterns, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject md5 files", func() {
			Expect(isDesiredArtifact("package-1.0.md5", defaultArtifactPatterns, defaultExcludePatterns)).To(BeFalse())
		})

		It("should reject 32-bit Windows binaries", func() {
			Expect(isDesiredArtifact("package-1.0-w32.zip", defaultArtifactPatterns, defaultExcludePatterns)).To(BeFalse())
		})

		It("should accept tarball when custom patterns match", func() {
			patterns := []*regexp.Regexp{regexp.MustCompile(`(?i)\.tar\.gz$`)}
			Expect(isDesiredArtifact("package-1.0.tar.gz", patterns, nil)).To(BeTrue())
		})

		It("should reject tarball when custom patterns don't match", func() {
			patterns := []*regexp.Regexp{regexp.MustCompile(`(?i)\.zip$`)}
			Expect(isDesiredArtifact("package-1.0.tar.gz", patterns, nil)).To(BeFalse())
		})
	})

	Describe("processVars", func() {
		It("should bind pn without mutating a nil vars map", func() {
			atom := &specs.AutogenAtom{Name: "package"}
			vars := processVars(atom)
			Expect(vars["pn"]).To(Equal("package"))
			Expect(atom.Vars).To(BeNil())
		})

		It("should copy existing variables", func() {
			atom := &specs.AutogenAtom{Name: "package", Vars: map[string]interface{}{"foo": "bar"}}
			vars := processVars(atom)
			Expect(vars["pn"]).To(Equal("package"))
			Expect(vars["foo"]).To(Equal("bar"))
			Expect(atom.Vars["pn"]).To(BeNil())
		})
	})

	Describe("legacy rss_feed", func() {
		It("should read rss_feed and artifacts_filter from vars", func() {
			atom := &specs.AutogenAtom{
				Name: "pkg",
				Vars: map[string]interface{}{
					"rss_feed": map[string]interface{}{
						"url":              "https://example.test/rss",
						"matcher":          `pkg-(\d+(?:\.\d+)+)`,
						"artifact_pattern": `\.tar\.xz$`,
						"exclude_patterns": []interface{}{"-w32-"},
					},
					"artifacts_filter": map[string]interface{}{
						"exclude_patterns": []interface{}{"-git-daily"},
					},
				},
			}
			rss := rssProps(atom)
			Expect(rss).NotTo(BeNil())
			Expect(rss.Url).To(Equal("https://example.test/rss"))
			Expect(rss.ArtifactPattern).To(Equal(`\.tar\.xz$`))
			Expect(rss.ExcludePatterns).To(ConsistOf("-w32-", "-git-daily"))
		})
	})

	Describe("version ordering", func() {
		It("should honor a requested version pin", func() {
			links := map[string][]rssArtifact{
				"2.14.0": {{Download: "https://example.test/old", Name: "pkg-2.14.0.tar.gz"}},
				"2.15.0": {{Download: "https://example.test/new", Name: "pkg-2.15.0.tar.gz"}},
			}
			versions, pinned, err := applyRssVersionPin(links, []string{"2.15.0", "2.14.0"}, "2.14.0")
			Expect(err).NotTo(HaveOccurred())
			Expect(versions).To(Equal([]string{"2.14.0"}))
			Expect(pinned).To(HaveLen(1))
			Expect(pinned["2.14.0"][0].Download).To(Equal("https://example.test/old"))
		})

		It("should error when the requested pin is missing", func() {
			links := map[string][]rssArtifact{
				"2.15.0": {{Download: "https://example.test/new", Name: "pkg-2.15.0.tar.gz"}},
			}
			_, _, err := applyRssVersionPin(links, []string{"2.15.0"}, "2.14.0")
			Expect(err).To(HaveOccurred())
		})
	})

	Describe("buildAssetArtefacts", func() {
		It("should match an RSS artifact by asset matcher and carry its hash", func() {
			atom := &specs.AutogenAtom{
				Name: "pkg",
				Assets: []*specs.AutogenAsset{
					{Matcher: `\.tar\.xz$`},
				},
			}
			available := []rssArtifact{{
				Download: "https://example.test/pkg-1.2.3.tar.xz",
				Name:     "pkg-1.2.3.tar.xz",
				MD5:      "ABC123",
			}}
			artefacts, err := buildAssetArtefacts(atom, map[string]interface{}{}, available)
			Expect(err).NotTo(HaveOccurred())
			Expect(artefacts).To(HaveLen(1))
			Expect(artefacts[0].Name).To(Equal("pkg-1.2.3.tar.xz"))
			Expect(artefacts[0].SrcUri[0]).To(Equal("https://example.test/pkg-1.2.3.tar.xz"))
			Expect(artefacts[0].Hashes["md5"]).To(Equal("abc123"))
		})
	})

	Describe("SetVersion", func() {
		It("should emit every artifact for the selected version with its real name", func() {
			atom := &specs.AutogenAtom{Name: "timidity++"}
			values := map[string]interface{}{
				"original_version": "2.15.0",
				"links": map[string][]rssArtifact{
					"2.15.0": {
						{Download: "https://example.test/TiMidity++-2.15.0.tar.xz", Name: "TiMidity++-2.15.0.tar.xz", MD5: "AA"},
						{Download: "https://example.test/TiMidity++-2.15.0.tar.bz2", Name: "TiMidity++-2.15.0.tar.bz2"},
						{Download: "https://example.test/TiMidity++-2.15.0.tar.gz", Name: "TiMidity++-2.15.0.tar.gz"},
					},
				},
			}
			g := &RssGenerator{BaseGenerator: NewBaseGenerator(nil)}
			Expect(g.SetVersion(atom, "2.15.0", &values)).To(Succeed())

			artefacts, ok := values["artefacts"].([]*specs.AutogenArtefact)
			Expect(ok).To(BeTrue())
			Expect(artefacts).To(HaveLen(3))
			Expect(artefacts[0].Name).To(Equal("TiMidity++-2.15.0.tar.xz"))
			Expect(artefacts[0].Hashes["md5"]).To(Equal("aa"))
			Expect(artefacts[1].Name).To(Equal("TiMidity++-2.15.0.tar.bz2"))
			Expect(values["src_uri"]).To(Equal("https://example.test/TiMidity++-2.15.0.tar.xz"))
			Expect(values).NotTo(HaveKey("links"))
		})
	})

	Describe("rssAssets", func() {
		It("should read legacy vars.assets without mutating atom.Vars", func() {
			atom := &specs.AutogenAtom{
				Name: "pkg",
				Vars: map[string]interface{}{
					"assets": []interface{}{
						map[string]interface{}{
							"url":  "https://example.test/pkg-{{ .Values.version }}.tar.gz",
							"name": "pkg-{{ .Values.version }}.tar.gz",
							"use":  "test",
						},
					},
				},
			}
			assets := rssAssets(atom)
			Expect(assets).To(HaveLen(1))
			Expect(assets[0].Url).To(Equal("https://example.test/pkg-{{ .Values.version }}.tar.gz"))
			Expect(assets[0].Use).To(Equal("test"))
		})
	})

	Describe("parseXmlFeed", func() {
		It("should parse RSS 2.0 items", func() {
			body := strings.NewReader(`<rss version="2.0"><channel><item><title>package-1.2.3.tar.gz</title><link>https://example.test/package-1.2.3.tar.gz</link></item></channel></rss>`)
			items, err := parseXmlFeed(body)
			Expect(err).NotTo(HaveOccurred())
			Expect(items).To(HaveLen(1))
			Expect(items[0].Title).To(Equal("package-1.2.3.tar.gz"))
			Expect(items[0].Link).To(Equal("https://example.test/package-1.2.3.tar.gz"))
		})

		It("should parse Atom entries", func() {
			body := strings.NewReader(`<feed xmlns="http://www.w3.org/2005/Atom"><entry><title>package-2.0.0.tar.gz</title><link href="https://example.test/package-2.0.0.tar.gz" rel="alternate"/><updated>2026-01-01T00:00:00Z</updated></entry></feed>`)
			items, err := parseXmlFeed(body)
			Expect(err).NotTo(HaveOccurred())
			Expect(items).To(HaveLen(1))
			Expect(items[0].Title).To(Equal("package-2.0.0.tar.gz"))
			Expect(items[0].Link).To(Equal("https://example.test/package-2.0.0.tar.gz"))
			Expect(items[0].Updated).To(Equal("2026-01-01T00:00:00Z"))
		})

		It("should parse SourceForge RDF media content", func() {
			body := strings.NewReader(`<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:media="http://video.search.yahoo.com/mrss/"><item><title>package-3.0.0.tar.gz</title><link>https://example.test/package-3.0.0.tar.gz</link><media:content url="https://example.test/package-3.0.0.tar.gz" filesize="123" hash="abc"/></item></rdf:RDF>`)
			items, err := parseXmlFeed(body)
			Expect(err).NotTo(HaveOccurred())
			Expect(items).To(HaveLen(1))
			Expect(items[0].Title).To(Equal("package-3.0.0.tar.gz"))
			Expect(items[0].MediaContent.URL).To(Equal("https://example.test/package-3.0.0.tar.gz"))
			Expect(items[0].MediaContent.Filesize).To(Equal("123"))
			Expect(items[0].MediaContent.Hash).To(Equal("abc"))
		})

		It("should parse malformed feeds with the regex fallback", func() {
			body := strings.NewReader(`<feed><item><title>pkg-1.2.3.tar.gz</title><link>https://example.test/pkg-1.2.3.tar.gz</link></item></feed>`)
			items, err := parseXmlFeed(body)
			Expect(err).NotTo(HaveOccurred())
			Expect(items).To(HaveLen(1))
			Expect(items[0].Title).To(Equal("pkg-1.2.3.tar.gz"))
			Expect(items[0].Link).To(Equal("https://example.test/pkg-1.2.3.tar.gz"))
		})

		It("should reject an unknown body type", func() {
			_, err := parseXmlFeed("not a reader")
			Expect(err).To(HaveOccurred())
		})
	})

	Describe("buildExcludePatterns", func() {
		It("should apply defaults when the spec declares no excludes", func() {
			pats, err := buildExcludePatterns("pkg", &specs.AutogenRssProps{})
			Expect(err).NotTo(HaveOccurred())
			Expect(pats).To(HaveLen(len(defaultExcludePatterns)))
		})

		It("should apply defaults when enable_default_excludes is true", func() {
			on := true
			rss := &specs.AutogenRssProps{EnableDefaultExcludes: &on}
			pats, err := buildExcludePatterns("pkg", rss)
			Expect(err).NotTo(HaveOccurred())
			Expect(pats).To(HaveLen(len(defaultExcludePatterns)))
		})

		It("should replace defaults when the spec declares excludes", func() {
			rss := &specs.AutogenRssProps{
				Exclude:         []string{"-foo"},
				ExcludePatterns: []string{"-bar"},
			}
			pats, err := buildExcludePatterns("pkg", rss)
			Expect(err).NotTo(HaveOccurred())
			Expect(pats).To(HaveLen(2))
			Expect(pats[0].MatchString("pkg-1.0-foo.tar.gz")).To(BeTrue())
			Expect(pats[1].MatchString("pkg-1.0-bar.tar.gz")).To(BeTrue())
			Expect(pats[0].MatchString("pkg-1.0-dev.tar.gz")).To(BeFalse())
		})

		It("should disable defaults when enable_default_excludes is false", func() {
			off := false
			rss := &specs.AutogenRssProps{EnableDefaultExcludes: &off}
			pats, err := buildExcludePatterns("pkg", rss)
			Expect(err).NotTo(HaveOccurred())
			Expect(pats).To(BeEmpty())
		})

		It("should honor user excludes with defaults disabled", func() {
			off := false
			rss := &specs.AutogenRssProps{
				Exclude:               []string{"-foo"},
				EnableDefaultExcludes: &off,
			}
			pats, err := buildExcludePatterns("pkg", rss)
			Expect(err).NotTo(HaveOccurred())
			Expect(pats).To(HaveLen(1))
			Expect(pats[0].MatchString("pkg-1.0-foo.tar.gz")).To(BeTrue())
			Expect(pats[0].MatchString("pkg-1.0-dev.tar.gz")).To(BeFalse())
		})

		It("should reject an invalid user exclude pattern", func() {
			rss := &specs.AutogenRssProps{Exclude: []string{"-foo-("}}
			_, err := buildExcludePatterns("pkg", rss)
			Expect(err).To(HaveOccurred())
		})
	})

	Describe("legacy enable_default_excludes", func() {
		It("should map the flag from vars.rss_feed", func() {
			atom := &specs.AutogenAtom{
				Name: "pkg",
				Vars: map[string]interface{}{
					"rss_feed": map[string]interface{}{
						"url":                     "https://example.test/rss",
						"enable_default_excludes": false,
					},
				},
			}
			rss := rssProps(atom)
			Expect(rss).NotTo(BeNil())
			Expect(rss.EnableDefaultExcludes).NotTo(BeNil())
			Expect(*rss.EnableDefaultExcludes).To(BeFalse())
		})
	})
})

var _ = Describe("fetchRssFeed query forwarding", func() {
	It("should forward the feed URL query arguments to the request", func() {
		var gotPath, gotRawQuery string
		srv := httptest.NewServer(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				gotRawQuery = r.URL.RawQuery
				w.Header().Set("Content-Type", "application/rss+xml")
				fmt.Fprint(w, `<rss version="2.0"><channel><item><title>package-1.2.3.tar.gz</title><link>https://example.test/package-1.2.3.tar.gz</link></item></channel></rss>`)
			}))
		defer srv.Close()

		rg, err := guard.NewRestGuard(&guard_specs.RestGuardConfig{
			IdleConnTimeout: 30,
			ReqsTimeout:     60,
			MaxIdleConns:    4,
		})
		Expect(err).NotTo(HaveOccurred())

		g := &RssGenerator{
			BaseGenerator: NewBaseGenerator(nil),
			RestGuard:     rg,
			MapServices:   make(map[string]*guard_specs.RestService),
			UserAgent:     "rss-generator/1.0",
		}

		items, err := g.fetchRssFeed(
			srv.URL + "/projects/pkg/rss?path=/pkg")
		Expect(err).NotTo(HaveOccurred())
		Expect(gotPath).To(Equal("/projects/pkg/rss"))
		Expect(gotRawQuery).To(Equal("path=/pkg"))
		Expect(items).To(HaveLen(1))
	})
})

/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego_test

import (
	"os"
	"path/filepath"
	"time"

	. "github.com/macaroni-os/mark-devkit/pkg/ego"
	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func writeKitsJson(dir string, c *specs.EgoCommunity) {
	Expect(os.MkdirAll(dir, 0755)).To(Succeed())
	data, err := c.Json()
	Expect(err).Should(BeNil())
	Expect(os.WriteFile(filepath.Join(dir, specs.EGO_COMMUNITY_KITS_FILE), data, 0644)).To(Succeed())
}

// newCommunityRepo creates or updates a git repository with
// the kits.json file.
func newCommunityRepo(dir string, c *specs.EgoCommunity) {
	r, err := git.PlainOpen(dir)
	if err != nil {
		r, err = git.PlainInit(dir, false)
		Expect(err).Should(BeNil())
		Expect(r.Storer.SetReference(plumbing.NewSymbolicReference(
			plumbing.HEAD, plumbing.NewBranchReferenceName("main")))).To(Succeed())
	}
	writeKitsJson(dir, c)
	w, err := r.Worktree()
	Expect(err).Should(BeNil())
	_, err = w.Add(specs.EGO_COMMUNITY_KITS_FILE)
	Expect(err).Should(BeNil())
	_, err = w.Commit("bump", &git.CommitOptions{
		Author: &object.Signature{Name: "test", Email: "test@example.com", When: time.Now()},
	})
	Expect(err).Should(BeNil())
}

var _ = Describe("Communities", func() {

	var root, srcDir string
	var e *Ego
	opts := NewSyncOpts()
	opts.Progress = false
	opts.Quiet = true

	foo := &specs.EgoCommunity{
		Version:  1,
		BumpDate: "2026-12-17T21:30:00Z",
		Kits: []*specs.ReposcanKit{
			{Name: "foo-kit", Url: "https://example.com/foo-kit", Branch: "main"},
			{Name: "common-kit", Url: "https://example.com/foo/common-kit"},
		},
	}
	local := &specs.EgoCommunity{
		Version: 1,
		Kits: []*specs.ReposcanKit{
			{Name: "local-kit", Url: "https://example.com/local-kit"},
			{Name: "common-kit", Url: "https://example.com/local/common-kit"},
		},
	}

	BeforeEach(func() {
		root = GinkgoT().TempDir()
		srcDir = GinkgoT().TempDir()
		newCommunityRepo(filepath.Join(srcDir, "foo"), foo)
		writeKitsJson(filepath.Join(root, "srv", "local"), local)

		c := specs.NewEgoConfig()
		c.RootPath = root
		Expect(c.AddCommunity(&specs.ReposcanKit{
			Name: "foo", Url: filepath.Join(srcDir, "foo"), Branch: "main"})).To(Succeed())
		Expect(c.AddCommunity(&specs.ReposcanKit{
			Name: "local", Url: "file:///srv/local"})).To(Succeed())
		e = NewEgo(c)
	})

	It("Community name", func() {
		Expect(GetCommunityName("https://github.com/foo/community-kits.git")).To(Equal("community-kits"))
		Expect(GetCommunityName("git@github.com:foo/bar/")).To(Equal("bar"))
		Expect(GetCommunityName("file:///srv/local")).To(Equal("local"))
		Expect(GetCommunityName("git@host:repo")).To(Equal("repo"))
	})

	It("Sync automatically the remote community", func() {
		c := e.Config.GetCommunity("foo")
		dir := filepath.Join(root, "var", "git", "communities", "foo")
		Expect(e.GetCommunityDir(c)).To(Equal(dir))
		Expect(dir).NotTo(BeADirectory())

		community, err := e.LoadCommunity(c, false, opts)
		Expect(err).Should(BeNil())
		Expect(community.BumpDate).To(Equal(foo.BumpDate))
		Expect(community.GetKit("foo-kit")).NotTo(BeNil())
		Expect(filepath.Join(dir, specs.EGO_COMMUNITY_KITS_FILE)).To(BeAnExistingFile())

		// With the sync the repository is updated.
		updated := *foo
		updated.BumpDate = "2026-12-18T10:00:00Z"
		newCommunityRepo(filepath.Join(srcDir, "foo"), &updated)
		community, err = e.LoadCommunity(c, false, opts)
		Expect(err).Should(BeNil())
		Expect(community.BumpDate).To(Equal(foo.BumpDate))
		community, err = e.LoadCommunity(c, true, opts)
		Expect(err).Should(BeNil())
		Expect(community.BumpDate).To(Equal(updated.BumpDate))
	})

	It("Read the local community", func() {
		c := e.Config.GetCommunity("local")
		Expect(IsLocalCommunity(c)).To(BeTrue())
		Expect(e.GetCommunityDir(c)).To(Equal(filepath.Join(root, "srv", "local")))

		community, err := e.LoadCommunity(c, true, opts)
		Expect(err).Should(BeNil())
		Expect(community.GetKit("local-kit")).NotTo(BeNil())
		Expect(filepath.Join(root, "var", "git", "communities")).NotTo(BeADirectory())

		Expect(os.Remove(filepath.Join(root, "srv", "local", specs.EGO_COMMUNITY_KITS_FILE))).To(Succeed())
		_, err = e.LoadCommunity(c, false, opts)
		Expect(err).NotTo(BeNil())
	})

	It("Find kit", func() {
		kit, name, err := e.FindCommunityKit("foo-kit", "", opts)
		Expect(err).Should(BeNil())
		Expect(name).To(Equal("foo"))
		Expect(kit.Url).To(Equal("https://example.com/foo-kit"))

		kit, name, err = e.FindCommunityKit("local-kit", "", opts)
		Expect(err).Should(BeNil())
		Expect(name).To(Equal("local"))

		_, _, err = e.FindCommunityKit("common-kit", "", opts)
		Expect(err).To(MatchError(ContainSubstring("available in multiple communities (foo, local)")))

		kit, name, err = e.FindCommunityKit("common-kit", "local", opts)
		Expect(err).Should(BeNil())
		Expect(name).To(Equal("local"))
		Expect(kit.Url).To(Equal("https://example.com/local/common-kit"))

		_, _, err = e.FindCommunityKit("foo-kit", "local", opts)
		Expect(err).To(MatchError(ContainSubstring("kit foo-kit not available")))

		_, _, err = e.FindCommunityKit("foo-kit", "bar", opts)
		Expect(err).To(MatchError(ContainSubstring("community bar not available")))
	})

	It("No communities", func() {
		e.Config.CommunitiesKits = nil
		_, _, err := e.FindCommunityKit("foo-kit", "", opts)
		Expect(err).To(MatchError(ContainSubstring("no communities defined")))
	})
})

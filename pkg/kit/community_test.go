/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package kit

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// newTestRepo creates a git repository with a commit
// on the branch in input.
func newTestRepo(dir, branch string) {
	r, err := git.PlainInit(dir, false)
	Expect(err).Should(BeNil())
	Expect(r.Storer.SetReference(plumbing.NewSymbolicReference(
		plumbing.HEAD, plumbing.NewBranchReferenceName(branch)))).To(Succeed())
	Expect(os.WriteFile(filepath.Join(dir, "README"), []byte(dir), 0644)).To(Succeed())
	w, err := r.Worktree()
	Expect(err).Should(BeNil())
	_, err = w.Add("README")
	Expect(err).Should(BeNil())
	_, err = w.Commit("init", &git.CommitOptions{
		Author: &object.Signature{Name: "test", Email: "test@example.com", When: time.Now()},
	})
	Expect(err).Should(BeNil())
}

var _ = Describe("Bump community", func() {

	var dir string

	writeSpec := func(kitBranch string) string {
		file := filepath.Join(dir, "community.yml")
		Expect(os.WriteFile(file, []byte(fmt.Sprintf(`
community:
  description: Foo community
  target:
    name: community-kits
    url: %s
    branch: main
  kits:
    - name: foo-kit
      url: %s
      branch: %s
    - name: bar-kit
      url: https://example.com/bar-kit
`, filepath.Join(dir, "community-kits"), filepath.Join(dir, "foo-kit"), kitBranch)), 0644)).To(Succeed())
		return file
	}

	run := func(spec string) (*ReleaseBot, error) {
		bot := NewReleaseBot(specs.NewMarkDevkitConfig(nil))
		bot.SetWorkDir(filepath.Join(dir, "workdir"))
		return bot, bot.RunCommunity(spec, NewReleaseOpts())
	}

	countCommits := func() int {
		r, err := git.PlainOpen(filepath.Join(dir, "workdir", "dest", "community-kits"))
		Expect(err).Should(BeNil())
		iter, err := r.Log(&git.LogOptions{})
		Expect(err).Should(BeNil())
		n := 0
		Expect(iter.ForEach(func(*object.Commit) error { n++; return nil })).To(Succeed())
		return n
	}

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		newTestRepo(filepath.Join(dir, "community-kits"), "main")
		newTestRepo(filepath.Join(dir, "foo-kit"), "main")
	})

	It("Bump", func() {
		file := filepath.Join(dir, "workdir", "dest", "community-kits", specs.EGO_COMMUNITY_KITS_FILE)

		bot, err := run(writeSpec("main"))
		Expect(err).Should(BeNil())
		Expect(bot.files2Add).To(HaveLen(1))
		Expect(countCommits()).To(Equal(2))

		c, err := specs.LoadEgoCommunity(file)
		Expect(err).Should(BeNil())
		Expect(c.Version).To(Equal(specs.EGO_COMMUNITY_VERSION))
		Expect(c.Description).To(Equal("Foo community"))
		Expect(c.Kits).To(HaveLen(2))
		Expect(c.GetKit("foo-kit").CommitSha1).To(BeEmpty())
		_, err = time.Parse(time.RFC3339, c.BumpDate)
		Expect(err).Should(BeNil())

		// Without changes the file and the bump date are not updated.
		c.BumpDate = "2000-01-01T00:00:00Z"
		data, _ := c.Json()
		Expect(os.WriteFile(file, data, 0644)).To(Succeed())
		bot, err = run(writeSpec("main"))
		Expect(err).Should(BeNil())
		Expect(bot.files2Add).To(BeEmpty())
		Expect(countCommits()).To(Equal(2))
		c, _ = specs.LoadEgoCommunity(file)
		Expect(c.BumpDate).To(Equal("2000-01-01T00:00:00Z"))
	})

	It("Branch not found", func() {
		_, err := run(writeSpec("devel"))
		Expect(err).To(MatchError(ContainSubstring("branch devel of kit foo-kit not found")))
	})
})

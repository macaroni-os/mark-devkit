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

// newKitRepo creates a git repository on the mark-testing branch
// with two commits and returns the sha1 of the commits.
func newKitRepo(dir string) []string {
	r, err := git.PlainInit(dir, false)
	Expect(err).Should(BeNil())
	Expect(r.Storer.SetReference(plumbing.NewSymbolicReference(
		plumbing.HEAD, plumbing.NewBranchReferenceName("mark-testing")))).To(Succeed())
	w, err := r.Worktree()
	Expect(err).Should(BeNil())

	ans := []string{}
	for _, c := range []string{"first", "second"} {
		Expect(os.WriteFile(filepath.Join(dir, "README"), []byte(c), 0644)).To(Succeed())
		_, err = w.Add("README")
		Expect(err).Should(BeNil())
		h, err := w.Commit(c, &git.CommitOptions{
			Author: &object.Signature{Name: "test", Email: "test@example.com", When: time.Now()},
		})
		Expect(err).Should(BeNil())
		ans = append(ans, h.String())
	}
	return ans
}

func repoHead(dir string) string {
	r, err := git.PlainOpen(dir)
	Expect(err).Should(BeNil())
	ref, err := r.Head()
	Expect(err).Should(BeNil())
	return ref.Hash().String()
}

var _ = Describe("Sync kits", func() {

	var e *Ego
	var commits []string
	var url string
	opts := NewSyncOpts()
	opts.Progress = false
	opts.Quiet = true

	BeforeEach(func() {
		url = filepath.Join(GinkgoT().TempDir(), "my-kit")
		commits = newKitRepo(url)
		c := specs.NewEgoConfig()
		c.RootPath = GinkgoT().TempDir()
		e = NewEgo(c)
		e.Meta = newTestMeta()
	})

	custom := func(sha1 string) *EgoKit {
		return &EgoKit{
			Name: "my-kit", Url: url, Branch: "mark-testing", CommitSha1: sha1,
			Source: KitSourceCustom, Enabled: true,
		}
	}

	It("Custom kit with commit sha1", func() {
		Expect(e.Config.AddExtraKit(&specs.ReposcanKit{
			Name: "my-kit", Url: url, Branch: "mark-testing", CommitSha1: commits[0],
		})).To(Succeed())
		res, err := ResolveKits(e.Config, e.Meta)
		Expect(err).Should(BeNil())
		kit := res.GetKit("my-kit")
		Expect(kit.CommitSha1).To(Equal(commits[0]))

		// Only the custom kit is synced.
		Expect(e.SyncKits(&KitsResolution{Kits: []*EgoKit{kit}}, opts)).To(Succeed())
		Expect(repoHead(e.GetKitDir(kit))).To(Equal(commits[0]))
	})

	It("Custom kit without commit sha1", func() {
		kit := custom("")
		Expect(e.SyncKits(&KitsResolution{Kits: []*EgoKit{kit}}, opts)).To(Succeed())
		Expect(repoHead(e.GetKitDir(kit))).To(Equal(commits[1]))
	})

	It("Extra kit of the meta-repo without commit sha1", func() {
		kit := &EgoKit{
			Name: "xlibre-kit", Url: url, Branch: "mark-xl",
			Source: KitSourceExtra, Enabled: true,
		}
		Expect(e.SyncKits(&KitsResolution{Kits: []*EgoKit{kit}}, opts)).To(
			MatchError(ContainSubstring("specified xlibre-kit branch mark-xl is missing")))
	})

	It("Kit of the release without commit sha1", func() {
		kit := &EgoKit{
			Name: "core-kit", Url: url, Branch: "mark-testing",
			Source: KitSourceMeta, Enabled: true,
		}
		Expect(e.SyncKits(&KitsResolution{Kits: []*EgoKit{kit}}, opts)).To(
			MatchError(ContainSubstring("specified core-kit branch mark-testing is missing")))
	})
})

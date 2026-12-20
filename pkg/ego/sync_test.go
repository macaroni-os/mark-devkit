/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego_test

import (
	"fmt"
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

	It("Kits synced in parallel", func() {
		res := &KitsResolution{}
		heads := []string{}
		dir := GinkgoT().TempDir()
		for i := 0; i < 5; i++ {
			name := fmt.Sprintf("kit%d", i)
			u := filepath.Join(dir, name)
			c := newKitRepo(u)
			heads = append(heads, c[1])
			res.Kits = append(res.Kits, &EgoKit{
				Name: name, Url: u, Branch: "mark-testing",
				Source: KitSourceCustom, Enabled: true,
			})
		}
		// A kit with an invalid url fails without stopping the others.
		res.Kits = append(res.Kits[:2], append([]*EgoKit{{
			Name: "bad-kit", Url: filepath.Join(dir, "missing"), Branch: "mark-testing",
			Source: KitSourceCustom, Enabled: true,
		}}, res.Kits[2:]...)...)

		popts := NewSyncOpts()
		popts.Progress = false
		popts.Quiet = true
		popts.Jobs = 3
		err := e.SyncKits(res, popts)
		Expect(err).To(MatchError(ContainSubstring("[bad-kit]")))

		// The results are in the order of the kits.
		names := []string{}
		for _, r := range popts.Results {
			names = append(names, r.Name)
		}
		Expect(names).To(Equal([]string{"kit0", "kit1", "kit2", "kit3", "kit4"}))
		for i, r := range popts.Results {
			Expect(r.CommitSha1).To(Equal(heads[i]))
			Expect(repoHead(e.GetKitDir(res.GetKit(r.Name)))).To(Equal(heads[i]))
		}
	})

	It("Sync jobs of the configuration", func() {
		Expect(e.Config.GetSyncJobs()).To(Equal(1))
		e.Config.SyncJobs = 4
		Expect(e.Config.GetSyncJobs()).To(Equal(4))
	})
})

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
	"github.com/go-git/go-git/v5/plumbing/object"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Clone", func() {

	var remote, local string
	var counter int
	var kit *specs.ReposcanKit

	// addCommits adds n commits to the remote repository and
	// returns the sha1 of the last commit.
	addCommits := func(n int) string {
		r, err := git.PlainOpen(remote)
		Expect(err).Should(BeNil())
		w, err := r.Worktree()
		Expect(err).Should(BeNil())
		ans := ""
		for i := 0; i < n; i++ {
			counter++
			Expect(os.WriteFile(filepath.Join(remote, "README"),
				[]byte(fmt.Sprintf("%d", counter)), 0644)).To(Succeed())
			_, err = w.Add("README")
			Expect(err).Should(BeNil())
			h, err := w.Commit(fmt.Sprintf("commit %d", counter), &git.CommitOptions{
				Author: &object.Signature{Name: "test", Email: "test@example.com", When: time.Now()},
			})
			Expect(err).Should(BeNil())
			ans = h.String()
		}
		return ans
	}

	clone := func(depth int) {
		o := &CloneOptions{
			GitCloneOptions: &git.CloneOptions{
				SingleBranch: true,
				RemoteName:   "origin",
				Depth:        depth,
			},
			Quiet: true,
		}
		Expect(Clone(kit, local, o)).To(Succeed())
	}

	head := func() string {
		r, err := git.PlainOpen(local)
		Expect(err).Should(BeNil())
		ref, err := r.Head()
		Expect(err).Should(BeNil())
		return ref.Hash().String()
	}

	readme := func() string {
		data, err := os.ReadFile(filepath.Join(local, "README"))
		Expect(err).Should(BeNil())
		return string(data)
	}

	BeforeEach(func() {
		dir := GinkgoT().TempDir()
		remote = filepath.Join(dir, "remote")
		local = filepath.Join(dir, "local")
		counter = 0
		newTestRepo(remote, "mark-unstable")
		kit = &specs.ReposcanKit{Name: "meta-repo", Url: remote, Branch: "mark-unstable"}
	})

	It("Shallow repository with more new commits of the depth", func() {
		clone(1)

		last := addCommits(1)
		clone(1)
		Expect(head()).To(Equal(last))

		last = addCommits(3)
		clone(1)
		Expect(head()).To(Equal(last))
		Expect(readme()).To(Equal("4"))

		// Already up to date
		clone(1)
		Expect(head()).To(Equal(last))
	})

	It("Shallow repository with commit sha1", func() {
		clone(1)

		kit.CommitSha1 = addCommits(3)
		clone(1)
		Expect(head()).To(Equal(kit.CommitSha1))
		Expect(readme()).To(Equal("3"))

		// Move from the detached HEAD to the branch.
		kit.CommitSha1 = ""
		last := addCommits(2)
		clone(1)
		Expect(head()).To(Equal(last))
		Expect(readme()).To(Equal("5"))
	})

	It("Full repository updated with depth", func() {
		// Like a kit cloned without depth limit and synced with depth.
		kit.CommitSha1 = addCommits(1)
		clone(0)
		Expect(head()).To(Equal(kit.CommitSha1))

		for _, n := range []int{3, 1, 4} {
			kit.CommitSha1 = addCommits(n)
			clone(2)
			Expect(head()).To(Equal(kit.CommitSha1))
			Expect(readme()).To(Equal(fmt.Sprintf("%d", counter)))
		}
	})

	It("Full repository", func() {
		clone(0)

		last := addCommits(3)
		clone(0)
		Expect(head()).To(Equal(last))
		Expect(readme()).To(Equal("3"))
	})
})

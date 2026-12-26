/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/macaroni-os/mark-devkit/pkg/ego"
	"github.com/macaroni-os/mark-devkit/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const markProfiles = `version: 1
profiles:
  arch: mark/arch
  build: mark/build
  flavor: mark/flavors
  mix-ins: mark/mixins
  python: mark/python
`

var _ = Describe("Profiles", func() {

	var root string

	kitDir := func(kit string) string {
		return filepath.Join(root, "var", "git", "meta-repo", "kits", kit)
	}

	// addKit creates the kit with the profiles directories in input,
	// the profiles.mark.yaml file (if not empty) and the repos.conf file.
	addKit := func(kit, profiles string, dirs ...string) {
		for _, d := range dirs {
			Expect(os.MkdirAll(filepath.Join(kitDir(kit), "profiles", d), 0755)).To(Succeed())
		}
		Expect(os.MkdirAll(filepath.Join(kitDir(kit), "profiles"), 0755)).To(Succeed())
		if profiles != "" {
			Expect(os.WriteFile(filepath.Join(kitDir(kit), "profiles", specs.EGO_PROFILES_FILE),
				[]byte(profiles), 0644)).To(Succeed())
		}
		reposConf := filepath.Join(root, "etc", "portage", "repos.conf")
		Expect(os.MkdirAll(reposConf, 0755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(reposConf, "ego-"+kit), []byte(fmt.Sprintf(
			"[%s]\nlocation = /var/git/meta-repo/kits/%s\npriority = 1\n", kit, kit)), 0644)).To(Succeed())
	}

	writeParent := func(lines ...string) {
		dir := filepath.Join(root, "etc", "portage", "make.profile")
		Expect(os.MkdirAll(dir, 0755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, "parent"),
			[]byte(strings.Join(lines, "\n")+"\n"), 0644)).To(Succeed())
	}

	readParent := func() []string {
		data, err := os.ReadFile(filepath.Join(root, "etc", "portage", "make.profile", "parent"))
		Expect(err).Should(BeNil())
		return strings.Split(strings.TrimSpace(string(data)), "\n")
	}

	newManager := func(profilesRepos ...string) *ProfileManager {
		c := specs.NewEgoConfig()
		c.RootPath = root
		c.ProfilesRepos = profilesRepos
		pm, err := NewProfileManager(NewEgo(c), nil)
		Expect(err).Should(BeNil())
		return pm
	}

	names := func(pm *ProfileManager, t ProfileType) []string {
		ans := []string{}
		for _, n := range pm.GetChildren(nil, t) {
			ans = append(ans, n.Spec.Name())
		}
		return ans
	}

	markDirs := []string{
		"mark/arch/x86-64bit/subarch/generic_64",
		"mark/arch/x86-64bit/subarch/intel64-haswell",
		"mark/build/mark",
		"mark/flavors/desktop", "mark/flavors/server",
		"mark/mixins/gnome", "mark/mixins/kde",
		"mark/mixins/x86-64bit/mix-ins/cpu",
		"mark/python/mark", "mark/python/python3.11",
	}
	legacyDirs := []string{
		"funtoo/1.0/linux-gnu/arch/x86-64bit/subarch/generic_64",
		"funtoo/1.0/linux-gnu/build/mark",
		"funtoo/1.0/linux-gnu/flavor/core",
		"funtoo/1.0/linux-gnu/mix-ins/gnome",
		"funtoo/kits/python-kit/mark",
	}

	BeforeEach(func() {
		root = GinkgoT().TempDir()
	})

	Context("Custom directories", func() {
		BeforeEach(func() {
			addKit("core-kit", markProfiles, markDirs...)
			writeParent(
				"core-kit:mark/arch/x86-64bit",
				"core-kit:mark/arch/x86-64bit/subarch/generic_64",
				"core-kit:mark/build/mark",
				"core-kit:mark/flavors/desktop",
				"core-kit:mark/mixins/gnome",
				"core-kit:mark/mixins/x86-64bit/mix-ins/cpu",
				"core-kit:mark/python/mark",
			)
		})

		It("Classify the entries from the paths of the file", func() {
			pm := newManager()
			Expect(names(pm, ProfileArch)).To(Equal([]string{"x86-64bit"}))
			Expect(names(pm, ProfileSubarch)).To(Equal([]string{"generic_64"}))
			Expect(names(pm, ProfileBuild)).To(Equal([]string{"mark"}))
			Expect(names(pm, ProfileFlavor)).To(Equal([]string{"desktop"}))
			Expect(names(pm, ProfileMixIn)).To(Equal([]string{"gnome", "cpu"}))
			Expect(pm.Python).To(Equal("mark"))
			Expect(pm.GetPythonProfilesDir()).To(Equal("mark/python"))
			Expect(pm.List(ProfileFlavor)).To(Equal([]string{"desktop", "server"}))
			Expect(pm.List(ProfilePython)).To(Equal([]string{"mark", "python3.11"}))
		})

		It("Replace the flavor and the python profile", func() {
			pm := newManager()
			Expect(pm.SetSingleProfile(ProfileFlavor, "server")).To(Succeed())
			Expect(pm.SetSingleProfile(ProfilePython, "python3.11")).To(Succeed())
			Expect(pm.ChangeMixIns([]string{"-gnome", "+kde"})).To(Succeed())
			Expect(pm.Finalize()).To(Succeed())

			Expect(readParent()).To(Equal([]string{
				"core-kit:mark/arch/x86-64bit",
				"core-kit:mark/arch/x86-64bit/subarch/generic_64",
				"core-kit:mark/build/mark",
				"core-kit:mark/flavors/server",
				"core-kit:mark/mixins/x86-64bit/mix-ins/cpu",
				"core-kit:mark/mixins/kde",
				"core-kit:mark/python/python3.11",
			}))
		})
	})

	Context("Entries of the original ego tool", func() {
		BeforeEach(func() {
			addKit("core-kit", markProfiles, append(markDirs, legacyDirs...)...)
			writeParent(
				"core-kit:funtoo/1.0/linux-gnu/arch/x86-64bit",
				"core-kit:funtoo/1.0/linux-gnu/arch/x86-64bit/subarch/generic_64",
				"core-kit:funtoo/1.0/linux-gnu/build/mark",
				"core-kit:funtoo/1.0/linux-gnu/flavor/core",
				"core-kit:funtoo/1.0/linux-gnu/mix-ins/gnome",
				"core-kit:funtoo/kits/python-kit/mark",
			)
		})

		It("Classify and replace the legacy entries", func() {
			pm := newManager()
			Expect(names(pm, ProfileFlavor)).To(Equal([]string{"core"}))
			Expect(names(pm, ProfileMixIn)).To(Equal([]string{"gnome"}))
			Expect(pm.Python).To(Equal("mark"))

			Expect(pm.SetSingleProfile(ProfileFlavor, "desktop")).To(Succeed())
			pm.Writeout = true
			Expect(pm.Finalize()).To(Succeed())

			Expect(readParent()).To(Equal([]string{
				"core-kit:funtoo/1.0/linux-gnu/arch/x86-64bit",
				"core-kit:funtoo/1.0/linux-gnu/arch/x86-64bit/subarch/generic_64",
				"core-kit:funtoo/1.0/linux-gnu/build/mark",
				"core-kit:mark/flavors/desktop",
				"core-kit:funtoo/1.0/linux-gnu/mix-ins/gnome",
				"core-kit:mark/python/mark",
			}))
		})
	})

	It("Add the python profiles of all kits", func() {
		addKit("core-kit", markProfiles, markDirs...)
		addKit("dev-kit", "", "mark/python/mark")
		writeParent("core-kit:mark/python/mark", "dev-kit:mark/python/mark")

		pm := newManager()
		Expect(pm.PythonNodes).To(HaveLen(2))
		Expect(pm.SetSingleProfile(ProfilePython, "python3.11")).To(Succeed())
		Expect(pm.Finalize()).To(Succeed())
		Expect(readParent()).To(Equal([]string{"core-kit:mark/python/python3.11"}))

		Expect(os.MkdirAll(filepath.Join(kitDir("dev-kit"), "profiles", "mark/python/python3.11"), 0755)).To(Succeed())
		pm = newManager()
		pm.Writeout = true
		Expect(pm.Finalize()).To(Succeed())
		Expect(readParent()).To(ContainElements(
			"core-kit:mark/python/python3.11", "dev-kit:mark/python/python3.11"))
	})

	It("Mix-ins of another kit", func() {
		addKit("core-kit", markProfiles, markDirs...)
		addKit("foo-kit", "version: 1\nprofiles:\n  mix-ins: foo/extras\n  arch: foo/arch\n",
			"foo/extras/foo", "foo/arch/arm64")
		writeParent("core-kit:mark/flavors/desktop")

		// Without profiles_repos only the main repository is used.
		pm := newManager()
		Expect(pm.Catalogs).To(HaveLen(1))
		Expect(pm.List(ProfileMixIn)).NotTo(ContainElement("foo-kit:foo"))

		pm = newManager("foo-kit")
		Expect(pm.List(ProfileMixIn)).To(ContainElement("foo-kit:foo"))
		Expect(pm.List(ProfileArch)).NotTo(ContainElement("arm64"))
		Expect(pm.ChangeMixIns([]string{"foo-kit:foo"})).To(Succeed())
		Expect(names(pm, ProfileMixIn)).To(Equal([]string{"foo-kit:foo"}))
		Expect(pm.ChangeMixIns([]string{"-foo-kit:foo"})).To(Succeed())
		Expect(names(pm, ProfileMixIn)).To(BeEmpty())
	})

	It("Invalid file of the main repository", func() {
		addKit("core-kit", "profiles:\n  flavor: a\n  mix-ins: a\n")
		c := specs.NewEgoConfig()
		c.RootPath = root
		_, err := NewProfileManager(NewEgo(c), nil)
		Expect(err).To(MatchError(ContainSubstring("use the same directory")))
	})

	It("Updates the parent after disabling a kit", func() {
		addKit("core-kit", markProfiles, markDirs...)
		addKit("extra-kit", markProfiles, "mark/mixins/extra", "mark/python/mark")
		writeParent(
			"core-kit:mark/arch/x86-64bit",
			"core-kit:mark/mixins/gnome",
			"extra-kit:mark/mixins/extra",
			"extra-kit:mark/python/mark",
		)

		c := specs.NewEgoConfig()
		c.RootPath = root
		e := NewEgo(c)
		Expect(e.RemoveKitReposConf("extra-kit")).To(Succeed())
		pm, err := NewProfileManager(e, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(pm.RemoveRepoProfiles([]string{"extra-kit"})).To(Succeed())
		pm.Writeout = true
		Expect(pm.Finalize()).To(Succeed())
		Expect(readParent()).To(Equal([]string{
			"core-kit:mark/arch/x86-64bit",
			"core-kit:mark/mixins/gnome",
			"core-kit:mark/python/mark",
		}))
	})

	It("Invalid file of another kit", func() {
		addKit("core-kit", markProfiles, markDirs...)
		addKit("foo-kit", "profiles:\n  flavor: a\n  mix-ins: a\n", "a/foo")
		pm := newManager("foo-kit")
		Expect(pm.Catalogs).To(HaveLen(1))
		Expect(pm.List(ProfileMixIn)).To(ContainElements("gnome", "kde"))
		Expect(pm.List(ProfileMixIn)).NotTo(ContainElement("foo-kit:foo"))
	})

	It("Main repository without file", func() {
		addKit("core-kit", "", legacyDirs...)
		writeParent("core-kit:funtoo/1.0/linux-gnu/flavor/core", "core-kit:funtoo/kits/python-kit/mark")
		pm := newManager()
		Expect(pm.Catalogs).To(BeEmpty())
		Expect(pm.List(ProfileFlavor)).To(BeEmpty())
		Expect(pm.List(ProfilePython)).To(BeEmpty())
		Expect(names(pm, ProfileFlavor)).To(Equal([]string{"core"}))

		pm.Writeout = true
		Expect(pm.Finalize()).To(Succeed())
		Expect(readParent()).To(Equal([]string{
			"core-kit:funtoo/1.0/linux-gnu/flavor/core", "core-kit:funtoo/kits/python-kit/mark"}))
	})

	It("The main repository is always used", func() {
		addKit("core-kit", markProfiles, markDirs...)
		addKit("foo-kit", "version: 1\nprofiles:\n  mix-ins: foo/mixins\n", "foo/mixins/foo")
		addKit("bar-kit", "", "bar/mixins/bar")

		pm := newManager("foo-kit", "core-kit", "bar-kit", "missing-kit")
		repos := []string{}
		for _, c := range pm.Catalogs {
			repos = append(repos, c.RepoName)
		}
		Expect(repos).To(Equal([]string{"core-kit", "foo-kit"}))
		Expect(pm.List(ProfileMixIn)).To(ContainElements("gnome", "foo-kit:foo"))
	})

	It("Same mix-in on multiple kits", func() {
		addKit("core-kit", markProfiles, markDirs...)
		for _, k := range []string{"foo-kit", "bar-kit"} {
			addKit(k, markProfiles, "mark/mixins/gnome")
		}
		writeParent("core-kit:mark/flavors/desktop")

		pm := newManager("foo-kit", "bar-kit")
		Expect(pm.List(ProfileMixIn)).To(ContainElements("gnome", "foo-kit:gnome", "bar-kit:gnome"))
		Expect(pm.ChangeMixIns([]string{"+gnome", "+foo-kit:gnome", "+bar-kit:gnome"})).To(Succeed())
		Expect(names(pm, ProfileMixIn)).To(Equal([]string{"gnome", "foo-kit:gnome", "bar-kit:gnome"}))

		Expect(pm.ChangeMixIns([]string{"-foo-kit:gnome"})).To(Succeed())
		Expect(names(pm, ProfileMixIn)).To(Equal([]string{"gnome", "bar-kit:gnome"}))
		Expect(pm.ChangeMixIns([]string{"-gnome"})).To(Succeed())
		Expect(names(pm, ProfileMixIn)).To(Equal([]string{"bar-kit:gnome"}))
	})

	It("Remove the mix-ins no longer available", func() {
		addKit("core-kit", markProfiles, markDirs...)
		addKit("foo-kit", markProfiles, "mark/mixins/gnome")
		writeParent("core-kit:mark/mixins/gnome", "foo-kit:mark/mixins/gnome")

		// The kit is no longer in profiles_repos.
		pm := newManager()
		Expect(names(pm, ProfileMixIn)).To(Equal([]string{"gnome", "foo-kit:gnome"}))
		Expect(pm.ChangeMixIns([]string{"-foo-kit:gnome"})).To(Succeed())
		Expect(names(pm, ProfileMixIn)).To(Equal([]string{"gnome"}))
		Expect(pm.Finalize()).To(Succeed())
		Expect(readParent()).To(Equal([]string{
			"core-kit:mark/mixins/gnome", "core-kit:mark/python/mark"}))

		// The mix-in directory is removed.
		Expect(os.RemoveAll(filepath.Join(kitDir("core-kit"), "profiles", "mark/mixins/gnome"))).To(Succeed())
		pm = newManager()
		Expect(pm.ChangeMixIns([]string{"-gnome"})).To(Succeed())
		Expect(names(pm, ProfileMixIn)).To(BeEmpty())

		// The new mix-ins are still validated.
		Expect(pm.ChangeMixIns([]string{"+foo-kit:gnome"})).To(
			MatchError(ContainSubstring("foo-kit:gnome is not a valid mix-in")))
	})
})

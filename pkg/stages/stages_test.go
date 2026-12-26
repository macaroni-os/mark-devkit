/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package stages

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var now = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func loadSpec() *specs.StagesSpec {
	s := specs.NewStagesSpec()
	ExpectWithOffset(1, s.LoadFile("testdata/stage3-terragon.yml")).To(Succeed())
	ExpectWithOffset(1, s.Validate()).To(Succeed())
	return s
}

// loadObjects reads the output of "mc ls -r" of the bucket.
func loadObjects() []*Object {
	f, err := os.Open("testdata/mc-ls.txt")
	ExpectWithOffset(1, err).NotTo(HaveOccurred())
	defer f.Close()

	r := regexp.MustCompile(`^\[(\S+ \S+) \S+\]\s+(\d+)MiB \S+ (\S+)$`)
	ans := []*Object{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := r.FindStringSubmatch(sc.Text())
		ExpectWithOffset(1, m).NotTo(BeNil(), "invalid line %s", sc.Text())
		ts, _ := time.Parse("2006-01-02 15:04:05", m[1])
		size, _ := strconv.ParseInt(m[2], 10, 64)
		ans = append(ans, &Object{Key: m[3], Size: size << 20, LastModified: ts})
	}
	return ans
}

func groupKeys(a *Analysis) map[string]int {
	ans := map[string]int{}
	for _, g := range a.Groups {
		ans[g.Key] = len(g.Stages)
	}
	return ans
}

func writeFile(root, rel string, age time.Duration) {
	p := filepath.Join(root, filepath.FromSlash(rel))
	ExpectWithOffset(1, os.MkdirAll(filepath.Dir(p), 0755)).To(Succeed())
	ExpectWithOffset(1, os.WriteFile(p, []byte(rel), 0644)).To(Succeed())
	ts := time.Now().Add(-age)
	ExpectWithOffset(1, os.Chtimes(p, ts, ts)).To(Succeed())
}

var _ = Describe("Stages", func() {

	Context("Analyze", func() {

		It("Recognizes the stages of the bucket", func() {
			spec := loadSpec()
			a, err := Analyze(spec, loadObjects())
			Expect(err).NotTo(HaveOccurred())
			Expect(a.Ignored).To(BeEmpty())

			Expect(groupKeys(a)).To(Equal(map[string]int{
				"mark terragon - x86-64bit generic_64":                 2,
				"mark terragon mark-xl x86-64bit generic_64":           11,
				"mark terragon mark-unstable x86-64bit generic_64":     8,
				"mark terragon mark-iii x86-64bit generic_64":          4,
				"mark terragon mark-v x86-64bit generic_64":            4,
				"mark terragon mark-experimental x86-64bit generic_64": 2,
				"next terragon minimal x86-64bit generic_64":           2,
			}))

			// The most recent stage is the first.
			for _, g := range a.Groups {
				if g.Fields["branch"] == "mark-xl" {
					Expect(g.Stages[0].Name()).To(Equal(
						"stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-11-28.tar.xz"))
				}
			}
		})

		It("Supports subarch with separators", func() {
			spec := loadSpec()
			a, err := Analyze(spec, []*Object{
				{Key: "stage3-arm-32bit-arm32-banana+pro-mark-31+terragon+minimal-2026-05-31.tar.xz"},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(a.Groups).To(HaveLen(1))
			Expect(a.Ignored).To(BeEmpty())

			s := a.Groups[0].Stages[0]
			Expect(s.Fields["arch"]).To(Equal("arm-32bit"))
			Expect(s.Fields["subarch"]).To(Equal("arm32-banana+pro"))
			Expect(s.Fields["release"]).To(Equal("mark-31"))
			Expect(s.Labels).To(Equal([]string{"terragon", "minimal"}))
		})
	})

	Context("Plan", func() {

		It("Applies keep and the retention rules", func() {
			spec := loadSpec()
			a, err := Analyze(spec, loadObjects())
			Expect(err).NotTo(HaveOccurred())
			plan, err := Plan(spec, a, now)
			Expect(err).NotTo(HaveOccurred())

			removed := map[string]int{}
			keep := map[string]int{}
			for _, gp := range plan {
				n := 0
				for _, item := range gp.Items {
					if item.Remove {
						n++
					}
				}
				removed[gp.Group.Fields["branch"]+"/"+gp.Group.Fields["release"]] = n
				keep[gp.Group.Fields["branch"]] = gp.Keep
			}

			Expect(removed).To(Equal(map[string]int{
				"/mark":                  0, // 2 versions, keep 3
				"mark-xl/mark":           8,
				"mark-unstable/mark":     5,
				"mark-iii/mark":          0, // keep 5
				"mark-v/mark":            1,
				"mark-experimental/mark": 1, // keep 1
				"minimal/next":           0,
			}))
			Expect(keep["mark-iii"]).To(Equal(5))
			Expect(keep["mark-experimental"]).To(Equal(1))
			Expect(keep["mark-xl"]).To(Equal(3))
		})

		It("Protects the recent stages and removes the duplicates", func() {
			spec := loadSpec()
			spec.Retention.Keep = 1
			objs := []*Object{
				{Key: "a/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-11-01.tar.xz", LastModified: now.Add(-48 * time.Hour)},
				{Key: "b/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-11-01.tar.xz", LastModified: now.Add(-72 * time.Hour)},
				{Key: "stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-10-01.tar.xz", LastModified: now.Add(-10 * time.Minute)},
				{Key: "stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-09-01.tar.xz", LastModified: now.Add(-100 * time.Hour)},
				// The recent companion protects the stage.
				{Key: "stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-08-01.tar.xz", LastModified: now.Add(-100 * time.Hour)},
				{Key: "stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-08-01.tar.xz.md5", LastModified: now.Add(-1 * time.Minute)},
			}
			a, err := Analyze(spec, objs)
			Expect(err).NotTo(HaveOccurred())
			plan, err := Plan(spec, a, now)
			Expect(err).NotTo(HaveOccurred())

			got := map[string]string{}
			for _, item := range plan[0].Items {
				got[item.Stage.Key] = item.Reason
			}
			Expect(got).To(Equal(map[string]string{
				objs[0].Key: ReasonKeep,
				objs[1].Key: ReasonDuplicate,
				objs[2].Key: ReasonRecent,
				objs[3].Key: ReasonRemove,
				objs[4].Key: ReasonRecent,
			}))
		})
	})

	Context("Prune", func() {

		It("Removes the old versions from a directory", func() {
			spec := loadSpec()
			spec.Retention.Keep = 2
			root := GinkgoT().TempDir()
			old := 30 * 24 * time.Hour
			files := []string{
				// With the date directory.
				"mark/2026-01-01/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-01-01.tar.xz",
				"mark/2026-01-01/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-01-01.tar.xz.md5",
				"mark/2026-02-01/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-02-01.tar.xz",
				// Without the date directory.
				"mark/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-03-01.tar.xz",
				"mark/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-04-01.tar.xz",
				"mark/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-04-01.tar.xz.md5",
				// Not recognized.
				"mark/2026-01-01/notes.txt",
				"mark/stage3-old.tar.xz",
			}
			for _, f := range files {
				writeFile(root, f, old)
			}

			spec.Targets[1].Path = root
			st, err := NewStorage(spec.Targets[1], nil)
			Expect(err).NotTo(HaveOccurred())
			objs, err := st.List()
			Expect(err).NotTo(HaveOccurred())
			Expect(objs).To(HaveLen(len(files)))

			a, err := Analyze(spec, objs)
			Expect(err).NotTo(HaveOccurred())
			Expect(a.Ignored).To(HaveLen(2))
			plan, err := Plan(spec, a, time.Now())
			Expect(err).NotTo(HaveOccurred())
			res := Prune(st, plan)
			Expect(res.Errors).To(BeEmpty())
			Expect(res.Removed).To(HaveLen(3))

			path := func(rel string) string { return filepath.Join(root, rel) }
			// The empty date directory is removed.
			Expect(path("mark/2026-02-01")).NotTo(BeAnExistingFile())
			// The files not recognized are not removed.
			Expect(path("mark/2026-01-01/notes.txt")).To(BeAnExistingFile())
			Expect(path("mark/stage3-old.tar.xz")).To(BeAnExistingFile())
			// The latest versions are not removed.
			Expect(path(files[3])).To(BeAnExistingFile())
			Expect(path(files[4])).To(BeAnExistingFile())
			Expect(path(files[5])).To(BeAnExistingFile())
			// The old version is removed with its companion.
			Expect(path(files[0])).NotTo(BeAnExistingFile())
			Expect(path(files[1])).NotTo(BeAnExistingFile())
		})

		It("Lists only the first level without recursive", func() {
			spec := loadSpec()
			root := GinkgoT().TempDir()
			writeFile(root, "mark/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-03-01.tar.xz", 0)

			f := false
			spec.Targets[1].Path = root
			spec.Targets[1].Recursive = &f
			st, err := NewStorage(spec.Targets[1], nil)
			Expect(err).NotTo(HaveOccurred())
			Expect(st.List()).To(BeEmpty())
		})

		It("Handles a missing directory as empty", func() {
			st := &DirStorage{Path: filepath.Join(GinkgoT().TempDir(), "missing"), Recursive: true}
			Expect(st.List()).To(BeEmpty())
		})
	})

	Context("Catalog", func() {

		It("Generates the catalog of the bucket", func() {
			spec := loadSpec()
			objs := loadObjects()
			key := "terragon/mark/x86-64bit/generic_64/2026-11-28/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-11-28.tar.xz"
			objs = append(objs, &Object{Key: key + ".md5"}, &Object{Key: key + ".sha256"})
			a, err := Analyze(spec, objs)
			Expect(err).NotTo(HaveOccurred())
			c := NewCatalog(spec, a)

			// One entry for every group without the next release.
			Expect(c.Stage3).To(HaveLen(6))
			Expect(c.Stage3[0].Date).To(Equal("2026-11-29"))
			Expect(c.Stage3[0].Release).To(Equal("mark-v"))

			var xl *CatalogEntry
			for _, e := range c.Stage3 {
				if e.Release == "mark-xl" {
					xl = e
				}
				Expect(e.Url).NotTo(ContainSubstring("//terragon"))
				if e.Release == "mark" {
					Expect(e.Date).To(Equal("2024-10-31"))
				}
				if e.Release != "mark-xl" {
					Expect(e.Md5Url).To(BeEmpty())
				}
			}
			Expect(xl).NotTo(BeNil())
			Expect(xl.Arch).To(Equal("x86-64bit"))
			Expect(xl.Subarch).To(Equal("generic_64"))
			Expect(xl.Size).To(Equal("567 MiB"))
			Expect(xl.Filename).To(Equal(filepath.Base(key)))
			Expect(xl.Url).To(Equal("https://cdn.example.org/mark-stages-terragon/terragon/mark/x86-64bit/generic_64/2026-11-28/stage3-x86-64bit-generic_64-mark%2Bterragon%2Bmark-xl-2026-11-28.tar.xz"))
			Expect(xl.Md5Url).To(Equal(xl.Url + ".md5"))
			Expect(xl.ChecksumUrl).To(Equal(xl.Url + ".sha256"))

			file := filepath.Join(GinkgoT().TempDir(), "meta", "stage3.json")
			written, err := c.WriteFile(file)
			Expect(err).NotTo(HaveOccurred())
			Expect(written).To(BeTrue())
			// The file is not written without changes.
			written, err = c.WriteFile(file)
			Expect(err).NotTo(HaveOccurred())
			Expect(written).To(BeFalse())

			data, err := os.ReadFile(file)
			Expect(err).NotTo(HaveOccurred())
			var check map[string][]map[string]interface{}
			Expect(json.Unmarshal(data, &check)).To(Succeed())
			Expect(check["stage3"]).To(HaveLen(6))
			Expect(check["stage3"][0]).To(HaveKeyWithValue("arch", "x86-64bit"))
			Expect(check["stage3"][0]).To(HaveKeyWithValue("subarch", "generic_64"))
			Expect(check["stage3"][0]).NotTo(HaveKey("md5_url"))
		})

		It("Reads the labels from the name of the stage", func() {
			spec := loadSpec()
			spec.Stages.Pattern = `^stage3-(?P<release>[^+-]+)(?:\+[^+]+)*(?:-(?P<date>\d{4}-\d{2}-\d{2}))\.tar\.xz$`
			spec.Stages.GroupBy = []string{"release"}
			a, err := Analyze(spec, []*Object{
				{Key: "stage3-mark+terragon+mark-xl+desktop-2026-11-28.tar.xz"},
				{Key: "stage3-other-2026-11-27.tar.xz"},
			})
			Expect(err).NotTo(HaveOccurred())
			data, err := NewCatalog(spec, a).Json()
			Expect(err).NotTo(HaveOccurred())

			var result Catalog
			Expect(json.Unmarshal(data, &result)).To(Succeed())
			Expect(result.Stage3).To(HaveLen(2))
			Expect(result.Stage3[0].Labels).To(Equal([]string{"terragon", "mark-xl", "desktop"}))
			// The labels are an empty array and not null.
			Expect(result.Stage3[1].Labels).NotTo(BeNil())
			Expect(result.Stage3[1].Labels).To(BeEmpty())
		})
	})

	Context("Validate", func() {

		DescribeTable("Invalid specfile",
			func(msg string, fn func(s *specs.StagesSpec)) {
				s := loadSpec()
				fn(s)
				Expect(s.Validate()).To(MatchError(ContainSubstring(msg)))
			},
			Entry(nil, "must have the group date",
				func(s *specs.StagesSpec) { s.Stages.Pattern = `^(?P<arch>.+)$` }),
			Entry(nil, "foo is not a group",
				func(s *specs.StagesSpec) { s.Stages.GroupBy = []string{"foo"} }),
			Entry(nil, "keep must be greater than 0",
				func(s *specs.StagesSpec) { s.Retention.Keep = 0 }),
			Entry(nil, "invalid min_age",
				func(s *specs.StagesSpec) { s.Retention.MinAge = "1x" }),
			Entry(nil, "defined multiple times",
				func(s *specs.StagesSpec) { s.Targets[1].Name = "cdn" }),
			Entry(nil, "without path",
				func(s *specs.StagesSpec) { s.Targets[1].Path = "" }),
			Entry(nil, "invalid type",
				func(s *specs.StagesSpec) { s.Targets[0].Type = "ftp" }),
			Entry(nil, "catalog without targets",
				func(s *specs.StagesSpec) { s.Catalog.Targets = []string{} }),
			Entry(nil, "catalog target \"foo\" not defined",
				func(s *specs.StagesSpec) { s.Catalog.Targets = []string{"cdn", "foo"} }),
			Entry(nil, "catalog target \"cdn\" listed multiple times",
				func(s *specs.StagesSpec) { s.Catalog.Targets = []string{"cdn", "cdn"} }),
			Entry(nil, "catalog target and targets cannot be used together",
				func(s *specs.StagesSpec) { s.Catalog.Target = "cdn" }),
			Entry(nil, "catalog without base_url",
				func(s *specs.StagesSpec) { s.Catalog.BaseUrl = "" }),
			Entry(nil, "retention rule 1: bar is not",
				func(s *specs.StagesSpec) { s.Retention.Rules[0].Match = map[string]string{"bar": "x"} }),
		)
	})
})

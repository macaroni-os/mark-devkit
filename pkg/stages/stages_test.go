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
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/specs"
)

var now = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func loadSpec(t *testing.T) *specs.StagesSpec {
	t.Helper()
	s := specs.NewStagesSpec()
	if err := s.LoadFile("testdata/stage3-terragon.yml"); err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	return s
}

// loadObjects reads the output of "mc ls -r" of the bucket.
func loadObjects(t *testing.T) []*Object {
	t.Helper()
	f, err := os.Open("testdata/mc-ls.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	r := regexp.MustCompile(`^\[(\S+ \S+) \S+\]\s+(\d+)MiB \S+ (\S+)$`)
	ans := []*Object{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := r.FindStringSubmatch(sc.Text())
		if m == nil {
			t.Fatalf("invalid line %s", sc.Text())
		}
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

func TestAnalyzeBucket(t *testing.T) {
	spec := loadSpec(t)
	a, err := Analyze(spec, loadObjects(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Ignored) != 0 {
		t.Errorf("ignored files: %d", len(a.Ignored))
	}

	want := map[string]int{
		"mark terragon - x86-64bit generic_64":                 2,
		"mark terragon mark-xl x86-64bit generic_64":           11,
		"mark terragon mark-unstable x86-64bit generic_64":     8,
		"mark terragon mark-iii x86-64bit generic_64":          4,
		"mark terragon mark-v x86-64bit generic_64":            4,
		"mark terragon mark-experimental x86-64bit generic_64": 2,
		"next terragon minimal x86-64bit generic_64":           2,
	}
	got := groupKeys(a)
	if len(got) != len(want) {
		t.Fatalf("groups: %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("group %q: got %d stages, want %d", k, got[k], v)
		}
	}

	// The most recent stage is the first.
	for _, g := range a.Groups {
		if g.Fields["branch"] == "mark-xl" &&
			g.Stages[0].Name() != "stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-11-28.tar.xz" {
			t.Errorf("wrong order: %s", g.Stages[0].Name())
		}
	}
}

func TestPlanBucket(t *testing.T) {
	spec := loadSpec(t)
	a, _ := Analyze(spec, loadObjects(t))
	plan, err := Plan(spec, a, now)
	if err != nil {
		t.Fatal(err)
	}

	removed := map[string]int{}
	keep := map[string]int{}
	for _, gp := range plan {
		for _, item := range gp.Items {
			if item.Remove {
				removed[gp.Group.Fields["branch"]+"/"+gp.Group.Fields["release"]]++
			}
		}
		keep[gp.Group.Fields["branch"]] = gp.Keep
	}

	want := map[string]int{
		"/mark":                  0, // 2 versions, keep 3
		"mark-xl/mark":           8,
		"mark-unstable/mark":     5,
		"mark-iii/mark":          0, // keep 5
		"mark-v/mark":            1,
		"mark-experimental/mark": 1, // keep 1
		"minimal/next":           0,
	}
	for k, v := range want {
		if removed[k] != v {
			t.Errorf("%s: removed %d, want %d", k, removed[k], v)
		}
	}
	if keep["mark-iii"] != 5 || keep["mark-experimental"] != 1 || keep["mark-xl"] != 3 {
		t.Errorf("wrong keep: %v", keep)
	}
}

func TestPlanMinAgeAndDuplicates(t *testing.T) {
	spec := loadSpec(t)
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
	a, _ := Analyze(spec, objs)
	plan, _ := Plan(spec, a, now)
	got := map[string]string{}
	for _, item := range plan[0].Items {
		got[item.Stage.Key] = item.Reason
	}
	want := map[string]string{
		objs[0].Key: ReasonKeep,
		objs[1].Key: ReasonDuplicate,
		objs[2].Key: ReasonRecent,
		objs[3].Key: ReasonRemove,
		objs[4].Key: ReasonRecent,
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q, want %q", k, got[k], v)
		}
	}
}

func writeFile(t *testing.T, root, rel string, age time.Duration) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(rel), 0644); err != nil {
		t.Fatal(err)
	}
	ts := time.Now().Add(-age)
	if err := os.Chtimes(p, ts, ts); err != nil {
		t.Fatal(err)
	}
}

func TestPruneDir(t *testing.T) {
	spec := loadSpec(t)
	spec.Retention.Keep = 2
	root := t.TempDir()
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
		writeFile(t, root, f, old)
	}

	spec.Targets[1].Path = root
	st, err := NewStorage(spec.Targets[1], nil)
	if err != nil {
		t.Fatal(err)
	}
	objs, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(objs) != len(files) {
		t.Fatalf("listed %d files", len(objs))
	}
	a, _ := Analyze(spec, objs)
	if len(a.Ignored) != 2 {
		t.Errorf("ignored: %d", len(a.Ignored))
	}
	plan, _ := Plan(spec, a, time.Now())
	res := Prune(st, plan)
	if len(res.Errors) > 0 {
		t.Fatal(res.Errors)
	}
	if len(res.Removed) != 3 {
		t.Errorf("removed %d files", len(res.Removed))
	}

	exists := func(rel string) bool {
		_, err := os.Stat(filepath.Join(root, rel))
		return err == nil
	}
	if exists("mark/2026-02-01") {
		t.Errorf("empty date directory not removed")
	}
	if !exists("mark/2026-01-01/notes.txt") || !exists("mark/stage3-old.tar.xz") {
		t.Errorf("not recognized files removed")
	}
	if !exists(files[3]) || !exists(files[4]) || !exists(files[5]) {
		t.Errorf("latest versions removed")
	}
	if exists(files[0]) || exists(files[1]) {
		t.Errorf("old version not removed")
	}

	// Without recursive only the first level is listed.
	f := false
	spec.Targets[1].Recursive = &f
	st, _ = NewStorage(spec.Targets[1], nil)
	objs, _ = st.List()
	if len(objs) != 0 {
		t.Errorf("not recursive: listed %d files", len(objs))
	}

	// A missing directory is empty.
	st = &DirStorage{Path: filepath.Join(root, "missing"), Recursive: true}
	if objs, err := st.List(); err != nil || len(objs) != 0 {
		t.Errorf("missing directory: %v %d", err, len(objs))
	}
}

func TestCatalog(t *testing.T) {
	spec := loadSpec(t)
	objs := loadObjects(t)
	key := "terragon/mark/x86-64bit/generic_64/2026-11-28/stage3-x86-64bit-generic_64-mark+terragon+mark-xl-2026-11-28.tar.xz"
	objs = append(objs, &Object{Key: key + ".md5"}, &Object{Key: key + ".sha256"})
	a, _ := Analyze(spec, objs)
	c := NewCatalog(spec, a)

	// One entry for every group without the next release.
	if len(c.Stage3) != 6 {
		t.Fatalf("entries: %d", len(c.Stage3))
	}
	first := c.Stage3[0]
	if first.Date != "2026-11-29" || first.Release != "mark-v" {
		t.Errorf("wrong first entry: %+v", first)
	}
	var xl *CatalogEntry
	for _, e := range c.Stage3 {
		if e.Release == "mark-xl" {
			xl = e
		}
		if strings.Contains(e.Url, "//terragon") {
			t.Errorf("wrong url %s", e.Url)
		}
	}
	if xl == nil || xl.Arch != "x86-64bit" || xl.Subarch != "generic_64" || xl.Size != "567 MiB" ||
		xl.Filename != filepath.Base(key) ||
		xl.Url != "https://cdn.example.org/mark-stages-terragon/terragon/mark/x86-64bit/generic_64/2026-11-28/stage3-x86-64bit-generic_64-mark%2Bterragon%2Bmark-xl-2026-11-28.tar.xz" ||
		xl.Md5Url != xl.Url+".md5" || xl.ChecksumUrl != xl.Url+".sha256" {
		t.Errorf("wrong mark-xl entry: %+v", xl)
	}
	for _, e := range c.Stage3 {
		if e.Release == "mark" && e.Date != "2024-10-31" {
			t.Errorf("wrong entry without branch: %+v", e)
		}
		if e.Release != "mark-xl" && e.Md5Url != "" {
			t.Errorf("md5_url without md5 file: %+v", e)
		}
	}

	file := filepath.Join(t.TempDir(), "meta", "stage3.json")
	if w, err := c.WriteFile(file); err != nil || !w {
		t.Fatalf("first write: %v %v", w, err)
	}
	if w, err := c.WriteFile(file); err != nil || w {
		t.Errorf("second write: %v %v", w, err)
	}
	data, _ := os.ReadFile(file)
	var check map[string][]map[string]interface{}
	if err := json.Unmarshal(data, &check); err != nil || len(check["stage3"]) != 6 {
		t.Fatalf("invalid json: %v", err)
	}
	if entry := check["stage3"][0]; entry["arch"] != "x86-64bit" || entry["subarch"] != "generic_64" {
		t.Errorf("wrong architecture fields in JSON: %v", entry)
	}
	if _, ok := check["stage3"][0]["md5_url"]; ok {
		t.Errorf("md5_url must be omitted")
	}
}

func TestCatalogLabels(t *testing.T) {
	spec := loadSpec(t)
	spec.Stages.Pattern = `^stage3-(?P<release>[^+-]+)(?:\+[^+]+)*(?:-(?P<date>\d{4}-\d{2}-\d{2}))\.tar\.xz$`
	spec.Stages.GroupBy = []string{"release"}
	a, err := Analyze(spec, []*Object{
		{Key: "stage3-mark+terragon+mark-xl+desktop-2026-11-28.tar.xz"},
		{Key: "stage3-other-2026-11-27.tar.xz"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := NewCatalog(spec, a).Json()
	if err != nil {
		t.Fatal(err)
	}
	var result Catalog
	if err := json.Unmarshal(data, &result); err != nil || len(result.Stage3) != 2 {
		t.Fatalf("invalid catalog: %s (%v)", data, err)
	}
	if got := result.Stage3[0].Labels; !slices.Equal(got, []string{"terragon", "mark-xl", "desktop"}) {
		t.Errorf("labels: %q", got)
	}
	if got := result.Stage3[1].Labels; got == nil || len(got) != 0 {
		t.Errorf("expected empty labels array, got %#v", got)
	}
}

func TestTerragonSubarchWithSeparators(t *testing.T) {
	spec := loadSpec(t)
	a, err := Analyze(spec, []*Object{
		{Key: "stage3-arm-32bit-arm32-banana+pro-mark-31+terragon+minimal-2026-05-31.tar.xz"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Groups) != 1 || len(a.Ignored) != 0 {
		t.Fatalf("expected one recognized stage, got %+v", a)
	}
	s := a.Groups[0].Stages[0]
	if s.Fields["arch"] != "arm-32bit" || s.Fields["subarch"] != "arm32-banana+pro" ||
		s.Fields["release"] != "mark-31" || !slices.Equal(s.Labels, []string{"terragon", "minimal"}) {
		t.Errorf("unexpected fields %v and labels %v", s.Fields, s.Labels)
	}
}

func TestValidate(t *testing.T) {
	cases := map[string]func(s *specs.StagesSpec){
		"must have the group date":    func(s *specs.StagesSpec) { s.Stages.Pattern = `^(?P<arch>.+)$` },
		"foo is not a group":          func(s *specs.StagesSpec) { s.Stages.GroupBy = []string{"foo"} },
		"keep must be greater than 0": func(s *specs.StagesSpec) { s.Retention.Keep = 0 },
		"invalid min_age":             func(s *specs.StagesSpec) { s.Retention.MinAge = "1x" },
		"defined multiple times":      func(s *specs.StagesSpec) { s.Targets[1].Name = "cdn" },
		"without path":                func(s *specs.StagesSpec) { s.Targets[1].Path = "" },
		"invalid type":                func(s *specs.StagesSpec) { s.Targets[0].Type = "ftp" },
		"catalog without targets":     func(s *specs.StagesSpec) { s.Catalog.Targets = []string{} },
		"catalog target \"foo\" not defined": func(s *specs.StagesSpec) {
			s.Catalog.Targets = []string{"cdn", "foo"}
		},
		"catalog target \"cdn\" listed multiple times": func(s *specs.StagesSpec) {
			s.Catalog.Targets = []string{"cdn", "cdn"}
		},
		"catalog target and targets cannot be used together": func(s *specs.StagesSpec) {
			s.Catalog.Target = "cdn"
		},
		"catalog without base_url":     func(s *specs.StagesSpec) { s.Catalog.BaseUrl = "" },
		"retention rule 1: bar is not": func(s *specs.StagesSpec) { s.Retention.Rules[0].Match = map[string]string{"bar": "x"} },
	}
	for msg, fn := range cases {
		s := loadSpec(t)
		fn(s)
		err := s.Validate()
		if err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%s: got %v", msg, err)
		}
	}
}

/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package stages

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/specs"
)

// Stage is a stage file recognized by the pattern with its companions.
type Stage struct {
	*Object
	Date       time.Time
	Fields     map[string]string
	Labels     []string
	Companions []*Object
}

// GetCompanion returns the companion with the suffix in input.
func (s *Stage) GetCompanion(suffix string) *Object {
	for _, c := range s.Companions {
		if c.Name() == s.Name()+suffix {
			return c
		}
	}
	return nil
}

// Files returns the stage and its companions.
func (s *Stage) Files() []*Object {
	return append([]*Object{s.Object}, s.Companions...)
}

// TotalSize returns the size of the stage and its companions.
func (s *Stage) TotalSize() int64 {
	ans := int64(0)
	for _, f := range s.Files() {
		ans += f.Size
	}
	return ans
}

// Group contains the versions of the same stage, the most recent first.
type Group struct {
	Key    string
	Fields map[string]string
	Stages []*Stage
}

// Analysis is the result of the elaboration of the files of a target.
type Analysis struct {
	Groups []*Group
	// Files not recognized: they are never removed.
	Ignored []*Object
}

// Analyze recognizes the stages from the name of the files and
// groups them with the group_by fields.
func Analyze(spec *specs.StagesSpec, objects []*Object) (*Analysis, error) {
	r, err := spec.GetRegex()
	if err != nil {
		return nil, err
	}

	ans := &Analysis{Groups: []*Group{}, Ignored: []*Object{}}
	stages := map[string]*Stage{}
	companions := []*Object{}
	groupNames := r.SubexpNames()
	releaseGroup := r.SubexpIndex("release")
	dateGroup := r.SubexpIndex(specs.STAGES_DATE_GROUP)

	for _, o := range objects {
		name := o.Name()
		m := r.FindStringSubmatchIndex(name)
		if m == nil {
			companions = append(companions, o)
			continue
		}
		fields := map[string]string{}
		for i, n := range groupNames {
			if n != "" {
				fields[n] = ""
				if start := m[2*i]; start >= 0 {
					fields[n] = name[start:m[2*i+1]]
				}
			}
		}
		date, err := time.Parse(specs.STAGES_DATE_FORMAT, fields[specs.STAGES_DATE_GROUP])
		if err != nil {
			ans.Ignored = append(ans.Ignored, o)
			continue
		}
		var labels []string
		if releaseGroup > 0 {
			releaseEnd, dateStart := m[2*releaseGroup+1], m[2*dateGroup]
			if releaseEnd >= 0 && releaseEnd < dateStart && name[releaseEnd] == '+' {
				tokens := strings.TrimSuffix(name[releaseEnd:dateStart], "-")
				labels = strings.FieldsFunc(tokens, func(r rune) bool { return r == '+' })
			}
		}
		stages[o.Key] = &Stage{Object: o, Date: date, Fields: fields, Labels: labels}
	}

	// The companions are in the same directory of the stage.
	for _, o := range companions {
		var stage *Stage
		for _, suffix := range spec.Stages.Companions {
			if !strings.HasSuffix(o.Key, suffix) {
				continue
			}
			if s, ok := stages[strings.TrimSuffix(o.Key, suffix)]; ok {
				stage = s
				break
			}
		}
		if stage != nil {
			stage.Companions = append(stage.Companions, o)
		} else {
			ans.Ignored = append(ans.Ignored, o)
		}
	}

	groups := map[string]*Group{}
	for _, s := range stages {
		values := []string{}
		gfields := map[string]string{}
		for _, f := range spec.Stages.GroupBy {
			v := s.Fields[f]
			gfields[f] = v
			if v == "" {
				v = "-"
			}
			values = append(values, v)
		}
		key := strings.Join(values, " ")
		g, ok := groups[key]
		if !ok {
			g = &Group{Key: key, Fields: gfields}
			groups[key] = g
			ans.Groups = append(ans.Groups, g)
		}
		g.Stages = append(g.Stages, s)
	}

	for _, g := range ans.Groups {
		sort.SliceStable(g.Stages, func(i, j int) bool {
			a, b := g.Stages[i], g.Stages[j]
			if !a.Date.Equal(b.Date) {
				return a.Date.After(b.Date)
			}
			if !a.LastModified.Equal(b.LastModified) {
				return a.LastModified.After(b.LastModified)
			}
			return a.Key < b.Key
		})
	}
	sort.Slice(ans.Groups, func(i, j int) bool {
		return ans.Groups[i].Key < ans.Groups[j].Key
	})
	sort.Slice(ans.Ignored, func(i, j int) bool {
		return ans.Ignored[i].Key < ans.Ignored[j].Key
	})

	return ans, nil
}

// latest returns the first n versions of the group: a stage with
// the same name of a more recent stage (in another directory) is
// a duplicate and it isn't counted.
func (g *Group) latest(n int) (kept, others []*Stage, duplicates map[*Stage]bool) {
	names := []string{}
	duplicates = map[*Stage]bool{}
	for _, s := range g.Stages {
		if slices.Contains(names, s.Name()) {
			duplicates[s] = true
			others = append(others, s)
			continue
		}
		if len(names) < n {
			kept = append(kept, s)
		} else {
			others = append(others, s)
		}
		names = append(names, s.Name())
	}
	return
}

const (
	ReasonKeep      = "keep"
	ReasonRecent    = "too recent"
	ReasonRemove    = "old version"
	ReasonDuplicate = "duplicate"
)

// PlanItem is the action on a stage.
type PlanItem struct {
	Stage  *Stage
	Remove bool
	Reason string
}

type GroupPlan struct {
	Group *Group
	Keep  int
	Items []*PlanItem
}

// Plan returns the stages to keep and to remove of every group.
func Plan(spec *specs.StagesSpec, a *Analysis, now time.Time) ([]*GroupPlan, error) {
	minAge, err := spec.GetMinAge()
	if err != nil {
		return nil, err
	}

	ans := []*GroupPlan{}
	for _, g := range a.Groups {
		keep := spec.GetKeep(g.Fields)
		kept, _, duplicates := g.latest(keep)
		gp := &GroupPlan{Group: g, Keep: keep}
		for _, s := range g.Stages {
			item := &PlanItem{Stage: s, Reason: ReasonKeep}
			if !slices.Contains(kept, s) {
				item.Remove = true
				item.Reason = ReasonRemove
				if duplicates[s] {
					item.Reason = ReasonDuplicate
				}
				// The recent files are never removed: they could
				// be still in upload.
				for _, f := range s.Files() {
					if now.Sub(f.LastModified) < minAge {
						item.Remove = false
						item.Reason = ReasonRecent
						break
					}
				}
			}
			gp.Items = append(gp.Items, item)
		}
		ans = append(ans, gp)
	}
	return ans, nil
}

// PruneResult is the result of the execution of the plan.
type PruneResult struct {
	Removed    []*Object
	FreedBytes int64
	Errors     []error
}

// Prune removes the stages of the plan with their companions. The
// companions are removed before the stage.
func Prune(st Storage, plan []*GroupPlan) *PruneResult {
	ans := &PruneResult{}
	for _, gp := range plan {
		for _, item := range gp.Items {
			if !item.Remove {
				continue
			}
			files := append(slices.Clone(item.Stage.Companions), item.Stage.Object)
			for _, f := range files {
				if err := st.Remove(f.Key); err != nil {
					ans.Errors = append(ans.Errors,
						fmt.Errorf("error on remove %s: %s", f.Key, err.Error()))
					continue
				}
				ans.Removed = append(ans.Removed, f)
				ans.FreedBytes += f.Size
			}
		}
	}
	return ans
}

// FormatSize returns the size in a human readable format.
func FormatSize(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit && exp < 5; n /= unit {
		div *= unit
		exp++
	}
	v := float64(b) / float64(div)
	if v >= 100 {
		return fmt.Sprintf("%.0f %ciB", v, "KMGTPE"[exp])
	}
	return fmt.Sprintf("%.1f %ciB", v, "KMGTPE"[exp])
}

/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package stages

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/macaroni-os/mark-devkit/pkg/specs"
)

// Catalog is the list of stages used by the website
// (site/static/meta/stage3.json of macaroni-site).
type Catalog struct {
	Stage3 []*CatalogEntry `json:"stage3"`
}

type CatalogEntry struct {
	Filename    string   `json:"filename"`
	Url         string   `json:"url"`
	Md5Url      string   `json:"md5_url,omitempty"`
	Date        string   `json:"date"`
	Arch        string   `json:"arch,omitempty"`
	Subarch     string   `json:"subarch,omitempty"`
	Release     string   `json:"release,omitempty"`
	Labels      []string `json:"labels"`
	Size        string   `json:"size,omitempty"`
	ChecksumUrl string   `json:"checksum_url,omitempty"`
}

// NewCatalog generates the catalog with the latest versions of
// every group not excluded.
//
// The fields of the entries are read from the pattern groups:
//   - arch and subarch: the corresponding named groups.
//   - release: <branch>, or <release> if the branch is not available.
func NewCatalog(spec *specs.StagesSpec, a *Analysis) *Catalog {
	c := spec.Catalog
	baseUrl := strings.TrimSuffix(c.BaseUrl, "/")
	url := func(o *Object) string {
		key := strings.TrimPrefix(o.Key, "/")
		return baseUrl + "/" + strings.ReplaceAll(key, "+", "%2B")
	}

	ans := &Catalog{Stage3: []*CatalogEntry{}}
	for _, g := range a.Groups {
		if c.IsExcluded(g.Fields) {
			continue
		}
		kept, _, _ := g.latest(c.GetKeep())
		for _, s := range kept {
			e := &CatalogEntry{
				Filename: s.Name(),
				Url:      url(s.Object),
				Date:     s.Date.Format(specs.STAGES_DATE_FORMAT),
				Arch:     s.Fields["arch"],
				Subarch:  s.Fields["subarch"],
				Labels:   append([]string{}, s.Labels...),
				Size:     FormatSize(s.Size),
			}

			e.Release = s.Fields["branch"]
			if e.Release == "" {
				e.Release = s.Fields["release"]
			}

			if o := s.GetCompanion(".md5"); o != nil {
				e.Md5Url = url(o)
			}
			if o := s.GetCompanion(".sha256"); o != nil {
				e.ChecksumUrl = url(o)
			}
			ans.Stage3 = append(ans.Stage3, e)
		}
	}

	sort.SliceStable(ans.Stage3, func(i, j int) bool {
		a, b := ans.Stage3[i], ans.Stage3[j]
		if a.Date != b.Date {
			return a.Date > b.Date
		}
		return a.Filename < b.Filename
	})

	return ans
}

func (c *Catalog) Json() ([]byte, error) {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// WriteFile writes the catalog only if the content is changed.
// It returns true if the file is written.
func (c *Catalog) WriteFile(file string) (bool, error) {
	data, err := c.Json()
	if err != nil {
		return false, err
	}

	if current, err := os.ReadFile(file); err == nil && bytes.Equal(current, data) {
		return false, nil
	}

	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		return false, err
	}
	return true, os.WriteFile(file, data, 0644)
}

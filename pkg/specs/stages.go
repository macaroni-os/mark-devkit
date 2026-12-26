/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"time"

	"gopkg.in/yaml.v3"
)

func NewStagesSpec() *StagesSpec {
	return &StagesSpec{
		Targets: []*StagesTarget{},
	}
}

func (s *StagesSpec) LoadFile(file string) error {
	content, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	return s.LoadYaml(content, file)
}

func (s *StagesSpec) LoadYaml(data []byte, file string) error {
	if err := yaml.Unmarshal(data, s); err != nil {
		return err
	}
	s.File = file
	return nil
}

// GetRegex returns the compiled pattern of the stages.
func (s *StagesSpec) GetRegex() (*regexp.Regexp, error) {
	r, err := regexp.Compile(s.Stages.Pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid pattern: %s", err.Error())
	}
	return r, nil
}

func (s *StagesSpec) GetMinAge() (time.Duration, error) {
	v := s.Retention.MinAge
	if v == "" {
		v = STAGES_DEFAULT_MIN_AGE
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid min_age %s: %s", v, err.Error())
	}
	return d, nil
}

// GetKeep returns the number of versions to keep for the stage
// with the fields in input.
func (s *StagesSpec) GetKeep(fields map[string]string) int {
	for _, r := range s.Retention.Rules {
		if MatchStagesFields(r.Match, fields) {
			return r.Keep
		}
	}
	return s.Retention.Keep
}

func (s *StagesSpec) GetTarget(name string) *StagesTarget {
	for _, t := range s.Targets {
		if t.Name == name {
			return t
		}
	}
	return nil
}

func (t *StagesTarget) IsRecursive() bool {
	return t.Recursive == nil || *t.Recursive
}

func (c *StagesCatalog) GetTargets() []string {
	if c.Targets == nil && c.Target != "" {
		return []string{c.Target}
	}
	return c.Targets
}

func (c *StagesCatalog) GetKeep() int {
	if c.Keep <= 0 {
		return 1
	}
	return c.Keep
}

// IsExcluded returns true if the stage fields match an exclude rule.
func (c *StagesCatalog) IsExcluded(fields map[string]string) bool {
	for _, m := range c.Exclude {
		if MatchStagesFields(m, fields) {
			return true
		}
	}
	return false
}

// MatchStagesFields returns true if all the values of match are
// equal to the values of fields.
func MatchStagesFields(match, fields map[string]string) bool {
	for k, v := range match {
		if fields[k] != v {
			return false
		}
	}
	return true
}

func (s *StagesSpec) Validate() error {
	r, err := s.GetRegex()
	if err != nil {
		return err
	}
	groups := []string{}
	for _, n := range r.SubexpNames() {
		if n != "" {
			groups = append(groups, n)
		}
	}
	if !slices.Contains(groups, STAGES_DATE_GROUP) {
		return fmt.Errorf("the pattern must have the group %s", STAGES_DATE_GROUP)
	}

	checkFields := func(what string, fields []string) error {
		for _, f := range fields {
			if !slices.Contains(groups, f) {
				return fmt.Errorf("%s: %s is not a group of the pattern", what, f)
			}
		}
		return nil
	}
	if len(s.Stages.GroupBy) == 0 {
		return fmt.Errorf("group_by not defined")
	}
	if err := checkFields("group_by", s.Stages.GroupBy); err != nil {
		return err
	}

	if s.Retention.Keep < 1 {
		return fmt.Errorf("retention keep must be greater than 0")
	}
	if _, err := s.GetMinAge(); err != nil {
		return err
	}
	for idx, rule := range s.Retention.Rules {
		if rule.Keep < 1 {
			return fmt.Errorf("retention rule %d: keep must be greater than 0", idx+1)
		}
		if len(rule.Match) == 0 {
			return fmt.Errorf("retention rule %d: match not defined", idx+1)
		}
		for k := range rule.Match {
			if err := checkFields(fmt.Sprintf("retention rule %d", idx+1), []string{k}); err != nil {
				return err
			}
		}
	}

	if len(s.Targets) == 0 {
		return fmt.Errorf("no targets defined")
	}
	names := []string{}
	for _, t := range s.Targets {
		if t.Name == "" {
			return fmt.Errorf("target without name")
		}
		if slices.Contains(names, t.Name) {
			return fmt.Errorf("target %s defined multiple times", t.Name)
		}
		names = append(names, t.Name)
		switch t.Type {
		case STAGES_TARGET_S3:
		case STAGES_TARGET_DIR:
			if t.Path == "" {
				return fmt.Errorf("target %s without path", t.Name)
			}
		default:
			return fmt.Errorf("target %s with invalid type %s", t.Name, t.Type)
		}
	}

	if s.Catalog != nil {
		if s.Catalog.Targets != nil && s.Catalog.Target != "" {
			return fmt.Errorf("catalog target and targets cannot be used together")
		}
		targets := s.Catalog.GetTargets()
		if len(targets) == 0 {
			return fmt.Errorf("catalog without targets")
		}
		for i, name := range targets {
			if !slices.Contains(names, name) {
				return fmt.Errorf("catalog target %q not defined", name)
			}
			if slices.Contains(targets[:i], name) {
				return fmt.Errorf("catalog target %q listed multiple times", name)
			}
		}
		if s.Catalog.BaseUrl == "" {
			return fmt.Errorf("catalog without base_url")
		}
		for idx, m := range s.Catalog.Exclude {
			for k := range m {
				if err := checkFields(fmt.Sprintf("catalog exclude %d", idx+1), []string{k}); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

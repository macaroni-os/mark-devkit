/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs

const (
	STAGES_TARGET_S3  = "s3"
	STAGES_TARGET_DIR = "dir"

	// The pattern group with the date of the stage (YYYY-MM-DD).
	STAGES_DATE_GROUP  = "date"
	STAGES_DATE_FORMAT = "2006-01-02"

	STAGES_DEFAULT_MIN_AGE = "1h"
)

// StagesSpec describes the stages (for example the stage3 tarballs)
// available on S3 or on local directories: how many versions to keep
// and how to generate the catalog of the website.
type StagesSpec struct {
	Stages    StagesArtefacts `yaml:"stages" json:"stages"`
	Retention StagesRetention `yaml:"retention" json:"retention"`
	Targets   []*StagesTarget `yaml:"targets" json:"targets"`
	Catalog   *StagesCatalog  `yaml:"catalog,omitempty" json:"catalog,omitempty"`

	File string `yaml:"-" json:"-"`
}

type StagesArtefacts struct {
	// Regex with named groups matched with the name of the file. The
	// group date (YYYY-MM-DD) is mandatory.
	Pattern string `yaml:"pattern" json:"pattern"`
	// Groups of the pattern used to identify the versions of the same stage.
	GroupBy []string `yaml:"group_by" json:"group_by"`
	// Suffixes of the files related to the stage (for example .md5).
	Companions []string `yaml:"companions,omitempty" json:"companions,omitempty"`
}

type StagesRetention struct {
	// Number of versions to keep for every group.
	Keep int `yaml:"keep" json:"keep"`
	// The files more recent than this duration are never removed.
	MinAge string `yaml:"min_age,omitempty" json:"min_age,omitempty"`
	// Rules that override keep. The first rule matched wins.
	Rules []*StagesRetentionRule `yaml:"rules,omitempty" json:"rules,omitempty"`
}

type StagesRetentionRule struct {
	Match map[string]string `yaml:"match" json:"match"`
	Keep  int               `yaml:"keep" json:"keep"`
}

type StagesTarget struct {
	Name string `yaml:"name" json:"name"`
	// s3 or dir
	Type string `yaml:"type" json:"type"`
	// S3: bucket (default from flags/env) and prefix of the objects.
	Bucket string `yaml:"bucket,omitempty" json:"bucket,omitempty"`
	Prefix string `yaml:"prefix,omitempty" json:"prefix,omitempty"`
	// dir: path of the directory.
	Path string `yaml:"path,omitempty" json:"path,omitempty"`
	// List the subdirectories. Default true.
	Recursive *bool `yaml:"recursive,omitempty" json:"recursive,omitempty"`
}

type StagesCatalog struct {
	// Names of the targets used to generate the catalog.
	Targets []string `yaml:"targets,omitempty" json:"targets,omitempty"`
	// Legacy single-target option.
	Target string `yaml:"target,omitempty" json:"target,omitempty"`
	// Shared public URL for all targets.
	BaseUrl string `yaml:"base_url" json:"base_url"`
	// Number of versions for every group in each target. Default 1.
	Keep int `yaml:"keep,omitempty" json:"keep,omitempty"`
	// Groups excluded from the catalog.
	Exclude []map[string]string `yaml:"exclude,omitempty" json:"exclude,omitempty"`
	// Default path of the JSON file.
	File string `yaml:"file,omitempty" json:"file,omitempty"`
}

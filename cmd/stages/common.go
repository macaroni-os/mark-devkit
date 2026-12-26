/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdstages

import (
	"fmt"
	"os"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"
	"github.com/macaroni-os/mark-devkit/pkg/stages"

	"github.com/spf13/cobra"
)

func addMinioFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.String("minio-bucket", "",
		"Set minio bucket to use or set env MINIO_BUCKET.")
	flags.String("minio-endpoint", "",
		"Set minio endpoint to use or set env MINIO_URL.")
	flags.String("minio-keyid", "",
		"Set minio Access Key to use or set env MINIO_ID.")
	flags.String("minio-secret", "",
		"Set minio Access Key to use or set env MINIO_SECRET.")
	flags.String("minio-region", "", "Optionally define the minio region.")
}

// getMinioOpts returns the minio options from the flags or
// from the environment variables.
func getMinioOpts(cmd *cobra.Command) map[string]string {
	ans := map[string]string{}
	for flag, env := range map[string]string{
		"minio-bucket":   "MINIO_BUCKET",
		"minio-endpoint": "MINIO_URL",
		"minio-keyid":    "MINIO_ID",
		"minio-secret":   "MINIO_SECRET",
		"minio-region":   "MINIO_REGION",
	} {
		v, _ := cmd.Flags().GetString(flag)
		if v == "" {
			v = os.Getenv(env)
		}
		if v != "" {
			ans[flag] = v
		}
	}
	return ans
}

func loadSpec(cmd *cobra.Command) *specs.StagesSpec {
	log := logger.GetDefaultLogger()
	specfile, _ := cmd.Flags().GetString("specfile")
	if specfile == "" {
		log.Fatal("Missing --specfile option")
	}

	spec := specs.NewStagesSpec()
	if err := spec.LoadFile(specfile); err != nil {
		log.Fatal(fmt.Sprintf("Error on load specfile %s: %s", specfile, err.Error()))
	}
	if err := spec.Validate(); err != nil {
		log.Fatal(fmt.Sprintf("Invalid specfile %s: %s", specfile, err.Error()))
	}
	return spec
}

// analyzeTarget lists the files of the target and recognizes the stages.
func analyzeTarget(cmd *cobra.Command, spec *specs.StagesSpec,
	t *specs.StagesTarget) (stages.Storage, *stages.Analysis, error) {
	log := logger.GetDefaultLogger()

	st, err := stages.NewStorage(t, getMinioOpts(cmd))
	if err != nil {
		return nil, nil, fmt.Errorf("target %s: %s", t.Name, err.Error())
	}

	objects, err := st.List()
	if err != nil {
		return nil, nil, fmt.Errorf("target %s: %s", t.Name, err.Error())
	}
	if len(objects) == 0 {
		log.Warning(fmt.Sprintf("[%s] No files available on %s.", t.Name, st.Description()))
	}

	a, err := stages.Analyze(spec, objects)
	if err != nil {
		return nil, nil, err
	}
	return st, a, nil
}

func formatDate(t time.Time) string {
	return t.Format(specs.STAGES_DATE_FORMAT)
}

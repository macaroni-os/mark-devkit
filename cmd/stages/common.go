/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdstages

import (
	"fmt"
	"time"

	cmdcommon "github.com/macaroni-os/mark-devkit/cmd/common"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"
	"github.com/macaroni-os/mark-devkit/pkg/stages"

	"github.com/spf13/cobra"
)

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

	st, err := stages.NewStorage(t, cmdcommon.GetMinioOpts(cmd))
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

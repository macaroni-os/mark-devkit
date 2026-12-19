/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdego

import (
	"fmt"
	"os"

	"github.com/macaroni-os/mark-devkit/pkg/ego"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/spf13/cobra"
)

// loadEgo loads the ego configuration from the file defined by the
// --ego-config flag, the EGO_CONFIG env variable or the default files.
func loadEgo(cmd *cobra.Command) *ego.Ego {
	log := logger.GetDefaultLogger()

	file, _ := cmd.Flags().GetString("ego-config")
	if file == "" {
		file = os.Getenv("EGO_CONFIG")
	}

	rootPath := os.Getenv("ROOT")
	if rootPath == "" {
		rootPath = "/"
	} else {
		log.Warning(fmt.Sprintf("Using ROOT of %s.", rootPath))
	}

	egoConfig, err := specs.LoadEgoConfig(file, rootPath)
	if err != nil {
		log.Fatal(err.Error())
	}

	log.Debug(fmt.Sprintf("Using ego configuration file %s (%s)",
		egoConfig.File, egoConfig.Format))

	return ego.NewEgo(egoConfig)
}

// loadEgoWithMetadata loads the ego configuration and the
// meta-repo metadata.
func loadEgoWithMetadata(cmd *cobra.Command) (*ego.Ego, *ego.KitsResolution) {
	log := logger.GetDefaultLogger()

	e := loadEgo(cmd)
	if !e.MetadataExists() {
		log.Fatal(fmt.Sprintf(
			"No meta-repo metadata available on %s. Run 'mark-devkit ego sync' first.",
			e.Config.GetMetadataDir()))
	}

	res, err := e.ResolveKits()
	if err != nil {
		log.Fatal(err.Error())
	}
	for _, w := range res.Warnings {
		log.Warning(w)
	}

	return e, res
}

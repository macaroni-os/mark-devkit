/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdstages

import (
	"fmt"

	cmdcommon "github.com/macaroni-os/mark-devkit/cmd/common"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"
	"github.com/macaroni-os/mark-devkit/pkg/stages"

	"github.com/spf13/cobra"
)

func StagesCatalogCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:   "catalog",
		Short: "Generate the JSON catalog of the stages for the website.",
		Long: `Generate the JSON catalog of the stages (stage3.json of macaroni-site)
with the latest versions from the catalog targets.

$> mark-devkit stages catalog --specfile stage3-terragon.yml

$> mark-devkit stages catalog --specfile stage3-terragon.yml --to site/static/meta/stage3.json
`,
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			to, _ := cmd.Flags().GetString("to")
			stdout, _ := cmd.Flags().GetBool("stdout")

			spec := loadSpec(cmd)
			if spec.Catalog == nil {
				log.Fatal("The specfile doesn't define the catalog section.")
			}
			if to == "" {
				to = spec.Catalog.File
			}
			if to == "" && !stdout {
				log.Fatal("Missing destination file: use --to, --stdout or the catalog file option.")
			}

			catalogAnalysis := &stages.Analysis{}
			// Keep each target's groups separate when applying catalog.keep.
			for _, name := range spec.Catalog.GetTargets() {
				t := spec.GetTarget(name)
				_, analysis, err := analyzeTarget(cmd, spec, t)
				if err != nil {
					log.Fatal(err.Error())
				}
				catalogAnalysis.Groups = append(catalogAnalysis.Groups, analysis.Groups...)
			}

			catalog := stages.NewCatalog(spec, catalogAnalysis)
			if stdout {
				data, err := catalog.Json()
				if err != nil {
					log.Fatal(err.Error())
				}
				fmt.Print(string(data))
				return
			}

			written, err := catalog.WriteFile(to)
			if err != nil {
				log.Fatal(err.Error())
			}
			if written {
				log.InfoC(fmt.Sprintf(":check_mark_button:Catalog %s updated with %d stages.",
					to, len(catalog.Stage3)))
			} else {
				log.InfoC(fmt.Sprintf(":check_mark_button:Catalog %s already up to date.", to))
			}
		},
	}

	flags := cmd.Flags()
	flags.String("specfile", "", "The specfile of the stages.")
	flags.String("to", "", "The JSON file to write (default the catalog file option).")
	flags.Bool("stdout", false, "Print the catalog to stdout.")
	cmdcommon.AddMinioFlags(cmd, false)

	return cmd
}

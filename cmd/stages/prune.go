/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdstages

import (
	"fmt"
	"slices"
	"time"

	cmdcommon "github.com/macaroni-os/mark-devkit/cmd/common"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"
	"github.com/macaroni-os/mark-devkit/pkg/stages"

	"github.com/spf13/cobra"
)

func StagesPruneCommand(config *specs.MarkDevkitConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:   "prune",
		Short: "Remove the old versions of the stages.",
		Long: `Remove the old versions of the stages of the targets of the specfile.

With --dry-run the command shows only the files that will be removed.

$> mark-devkit stages prune --specfile stage3-terragon.yml --dry-run

$> mark-devkit stages prune --specfile stage3-terragon.yml --target local
`,
		Run: func(cmd *cobra.Command, args []string) {
			log := logger.GetDefaultLogger()
			targets, _ := cmd.Flags().GetStringArray("target")
			dryRun, _ := cmd.Flags().GetBool("dry-run")
			quiet, _ := cmd.Flags().GetBool("quiet")

			spec := loadSpec(cmd)
			for _, t := range targets {
				if spec.GetTarget(t) == nil {
					log.Fatal(fmt.Sprintf("Target %s not defined in the specfile.", t))
				}
			}

			fails := false
			for _, t := range spec.Targets {
				if len(targets) > 0 && !slices.Contains(targets, t.Name) {
					continue
				}
				if err := pruneTarget(cmd, spec, t, dryRun, quiet); err != nil {
					log.Error(err.Error())
					fails = true
				}
			}
			if fails {
				log.Fatal("Errors on prune the stages.")
			}
		},
	}

	flags := cmd.Flags()
	flags.String("specfile", "", "The specfile of the stages.")
	flags.StringArray("target", []string{},
		"Prune only the target in input (default all targets).")
	flags.Bool("dry-run", false, "Show the files that will be removed without removing them.")
	flags.BoolP("quiet", "q", false, "Show only the files to remove and the summary.")
	cmdcommon.AddMinioFlags(cmd, false)

	return cmd
}

func pruneTarget(cmd *cobra.Command, spec *specs.StagesSpec, t *specs.StagesTarget,
	dryRun, quiet bool) error {
	log := logger.GetDefaultLogger()
	a := log.Aurora

	st, analysis, err := analyzeTarget(cmd, spec, t)
	if err != nil {
		return err
	}

	plan, err := stages.Plan(spec, analysis, time.Now())
	if err != nil {
		return err
	}

	log.InfoC(a.Bold(fmt.Sprintf(":package:[%s] %s", t.Name, st.Description())))

	// The table of the stages is printed on stdout, the messages
	// with the logger.

	toRemove := 0
	size := int64(0)
	for _, gp := range plan {
		lines := []string{}
		for _, item := range gp.Items {
			s := item.Stage
			line := fmt.Sprintf("%s  %-70s %10s", formatDate(s.Date), s.Key,
				stages.FormatSize(s.TotalSize()))
			if item.Remove {
				toRemove++
				size += s.TotalSize()
				lines = append(lines, fmt.Sprintf("    %s %s (%s)", a.Red("✘"), line, item.Reason))
			} else if !quiet {
				reason := ""
				if item.Reason != stages.ReasonKeep {
					reason = fmt.Sprintf(" (%s)", item.Reason)
				}
				lines = append(lines, fmt.Sprintf("    %s %s%s", a.Green("✔"), line, reason))
			}
		}
		if len(lines) == 0 {
			continue
		}
		fmt.Printf("  %s (keep %d)\n", a.Cyan(gp.Group.Key), gp.Keep)
		for _, line := range lines {
			fmt.Println(line)
		}
	}

	if len(analysis.Ignored) > 0 && !quiet {
		fmt.Printf("  %s\n", a.Yellow("Files not recognized (ignored):"))
		for _, o := range analysis.Ignored {
			fmt.Printf("    - %s\n", o.Key)
		}
	}

	if dryRun {
		log.InfoC(fmt.Sprintf(":information:[%s] Dry run: %d stages to remove (%s).",
			t.Name, toRemove, stages.FormatSize(size)))
		return nil
	}

	res := stages.Prune(st, plan)
	for _, e := range res.Errors {
		log.Error(fmt.Sprintf("[%s] %s", t.Name, e.Error()))
	}
	log.InfoC(fmt.Sprintf(":check_mark_button:[%s] Removed %d files (%s).",
		t.Name, len(res.Removed), stages.FormatSize(res.FreedBytes)))
	if len(res.Errors) > 0 {
		return fmt.Errorf("[%s] %d files not removed", t.Name, len(res.Errors))
	}
	return nil
}

/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package metro

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/macaroni-os/mark-devkit/pkg/executor"
	"github.com/macaroni-os/mark-devkit/pkg/helpers"
	"github.com/macaroni-os/mark-devkit/pkg/packer"
	"github.com/macaroni-os/mark-devkit/pkg/sourcer"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/macaroni-os/macaronictl/pkg/utils"
)

type RunOpts struct {
	CleanupRootfs bool
	SkipSource    bool
	SkipPacker    bool
	SkipHooks     bool
	Quiet         bool
	Chroot        *executor.ChrootOpts
}

func (m *Metro) RunJob(job *specs.JobRendered, opts *RunOpts) error {
	var err error

	m.Logger.Info(fmt.Sprintf(
		":rocket:Starting job %s...",
		job.Name))

	m.Logger.Info(fmt.Sprintf(
		":magnifying_glass_tilted_left:Validating specs..."))

	err = job.Validate()
	if err != nil {
		return err
	}

	// Prepare chroot executor
	// NOTE: Done before touching the rootfs to validate the options.
	chrootOpts := executor.ChrootOpts{}
	if opts.Chroot != nil {
		chrootOpts = *opts.Chroot
	}
	chrootOpts.Quiet = opts.Quiet
	cleanupBox, err := chrootOpts.ApplyJobBox(job.ChrootBox)
	if err != nil {
		return err
	}
	defer cleanupBox()
	chrootExecutor, err := executor.NewChrootExecutor(m.Config, &chrootOpts)
	if err != nil {
		return err
	}

	// Prepare rootfs
	rootfsdir := filepath.Join(job.WorkspaceDir, "rootfs")
	m.Logger.Info(fmt.Sprintf(":screwdriver:Preparing rootfs %s...",
		rootfsdir))

	if !utils.Exists(rootfsdir) {
		err = helpers.EnsureDir(rootfsdir, 0, 0, 0700)
		if err != nil {
			return err
		}
	} else if opts.CleanupRootfs {

		m.Logger.Info(fmt.Sprintf(":knife:Cleanup existing rootfs %s...",
			rootfsdir))
		err = os.RemoveAll(rootfsdir)
		if err != nil {
			return err
		}

		err = helpers.EnsureDir(rootfsdir, 0, 0, 0700)
		if err != nil {
			return err
		}

	}
	if opts.CleanupRootfs {
		defer os.RemoveAll(rootfsdir)
	}

	// Ensure that job chroot binds exists
	for _, bind := range job.ChrootBinds {
		if !utils.Exists(bind.Source) {
			err = os.MkdirAll(bind.Source, os.ModePerm)
			if err != nil {
				return err
			}
		}
	}

	// Prepare Host executor
	hostExecutor := executor.NewHostExecutor(m.Config)
	if opts.Quiet {
		hostExecutor.Quiet = true
	}

	// Prepare Stdout, Stderr writer
	stdOutWriter := executor.NewExecutorWriter("stdout", opts.Quiet)
	stdErrWriter := executor.NewExecutorWriter("stderr", opts.Quiet)

	// Prepare env map from job options
	envMap := job.GetOptionsEnvsMap()

	// Add special envs
	envMap["MARKDEVKIT_VERSION"] = specs.MARKDEVKIT_VERSION
	envMap["MARKDEVKIT_WORKSPACE"] = job.WorkspaceDir
	envMap["MARKDEVKIT_ROOTFS"] = rootfsdir
	envMap["MARKDEVKIT_OUTPUTDIR"] = job.Output.Dir
	envMap["MARKDEVKIT_OUTPUTNAME"] = job.Output.Name

	// Create target directory if doesn't exist
	if !utils.Exists(job.Output.Dir) {
		err = os.MkdirAll(job.Output.Dir, os.ModePerm)
		if err != nil {
			return err
		}
	}

	if job.Output.Type == "iso" {
		isoWork := filepath.Join(job.WorkspaceDir, "iso-staging")
		if opts.CleanupRootfs {
			defer os.RemoveAll(isoWork)
		}

		envMap["MARKDEVKIT_ISOWORK"] = isoWork
		envMap["MARKDEVKIT_ISOFILE"] = filepath.Join(
			job.Output.Dir, job.Output.Name,
		)

		// Cleanup previous ISO if it's present.
		err = os.Remove(envMap["MARKDEVKIT_ISOFILE"])
		if os.IsNotExist(err) {
			err = nil
		}
		if err != nil {
			return err
		}

		// Ensure isowork directory presence
		err = os.MkdirAll(isoWork, os.ModePerm)
		if err != nil {
			return err
		}

	}

	// Get TERM and COLORTERM from env
	// TODO: I haven't find a complete workaround to
	//       simulate an interactive shell with colors
	//       without pty
	envMap["TERM"] = os.Getenv("TERM")
	if os.Getenv("COLORTERM") != "" {
		envMap["COLORTERM"] = os.Getenv("COLORTERM")
	}
	if os.Getenv("LS_COLORS") != "" {
		envMap["LS_COLORS"] = os.Getenv("LS_COLORS")
	}

	m.Logger.Info(fmt.Sprintf(
		":wrench:Rootfs ready for hooks!"))

	if !opts.SkipHooks {

		// Run pre sourcer hooks
		preSourcerHooks := job.GetPreSourcesHooks()
		if len(*preSourcerHooks) > 0 {

			for _, hook := range *preSourcerHooks {
				err = m.runHook(job, hook, rootfsdir,
					hostExecutor, chrootExecutor,
					stdOutWriter, stdErrWriter,
					&envMap,
				)
				if err != nil {
					m.runOnFailHooks(job, rootfsdir,
						hostExecutor, stdOutWriter, stdErrWriter,
						&envMap,
					)
					return err
				}
			}
		}
	}

	// Consume source
	sourceHandler := sourcer.NewSourceHandler(m.Config)
	if !opts.SkipSource {
		err = sourceHandler.Produce(&job.Source)
		if err != nil {
			return err
		}
	}

	if !opts.SkipSource {
		err = sourceHandler.Consume(&job.Source, rootfsdir)
		if err != nil {
			m.runOnFailHooks(job, rootfsdir,
				hostExecutor, stdOutWriter, stdErrWriter,
				&envMap,
			)
			return err
		}
	}

	if !opts.SkipHooks {
		// Run pre chroot hooks
		preChrootHooks := job.GetPreChrootHooks()
		if len(*preChrootHooks) > 0 {

			for _, hook := range *preChrootHooks {
				err = m.runHook(job, hook, rootfsdir,
					hostExecutor, chrootExecutor,
					stdOutWriter, stdErrWriter,
					&envMap,
				)
				if err != nil {
					m.runOnFailHooks(job, rootfsdir,
						hostExecutor, stdOutWriter, stdErrWriter,
						&envMap,
					)
					return err
				}
			}

		}

		// Run inner-chroot and/or outer-chroot
		for _, hf := range job.HookFile {
			for _, h := range hf.Hooks {
				if h.Type == specs.HookInnerChroot ||
					h.Type == specs.HookOuterChroot {

					err = m.runHook(job, &h, rootfsdir,
						hostExecutor, chrootExecutor,
						stdOutWriter, stdErrWriter,
						&envMap,
					)
					if err != nil {
						m.runOnFailHooks(job, rootfsdir,
							hostExecutor, stdOutWriter, stdErrWriter,
							&envMap,
						)
						return err
					}
				}
			}
		}

		// Run post chroot hooks
		postChrootHooks := job.GetPostChrootHooks()
		if len(*postChrootHooks) > 0 {
			for _, hook := range *postChrootHooks {
				err = m.runHook(job, hook, rootfsdir,
					hostExecutor, chrootExecutor,
					stdOutWriter, stdErrWriter,
					&envMap,
				)
				if err != nil {
					m.runOnFailHooks(job, rootfsdir,
						hostExecutor, stdOutWriter, stdErrWriter,
						&envMap,
					)
					return err
				}
			}

		}

		if job.Output.Type == "iso" {
			hooks := job.GetCreateISOHooks()
			for _, hook := range *hooks {
				err = m.runHook(job, hook, rootfsdir,
					hostExecutor, chrootExecutor,
					stdOutWriter, stdErrWriter,
					&envMap,
				)
				if err != nil {
					m.runOnFailHooks(job, rootfsdir,
						hostExecutor, stdOutWriter, stdErrWriter,
						&envMap,
					)
					return err
				}
			}
		}

	}

	if !opts.SkipPacker {
		packerHandler := packer.NewPacker(m.Config)
		err = packerHandler.Produce(rootfsdir, &job.Output)
		if err != nil {
			m.runOnFailHooks(job, rootfsdir,
				hostExecutor, stdOutWriter, stdErrWriter,
				&envMap,
			)
			return err
		}

		// Run post output hooks
		postOutputHooks := job.GetPostOutputHooks()
		if len(*postOutputHooks) > 0 {

			for _, hook := range *postOutputHooks {
				err = m.runHook(job, hook, rootfsdir,
					hostExecutor, chrootExecutor,
					stdOutWriter, stdErrWriter,
					&envMap,
				)
				if err != nil {
					m.runOnFailHooks(job, rootfsdir,
						hostExecutor, stdOutWriter, stdErrWriter,
						&envMap,
					)
					return err
				}
			}

		}

	}

	return nil
}

func (m *Metro) runOnFailHooks(job *specs.JobRendered,
	rootfsdir string,
	hostExecutor *executor.HostExecutor,
	stdOutWriter, stdErrWriter *executor.ExecutorWriter,
	envMap *map[string]string) {

	onFailHooks := job.GetOnFailHooks()

	if len(*onFailHooks) > 0 {

		for _, hook := range *onFailHooks {
			m.Logger.Info(
				fmt.Sprintf(":magic_wand:>>> Running hook %s",
					hook.Name))

			for _, command := range hook.Commands {
				res, err := hostExecutor.RunCommandWithOutput(
					command, *envMap,
					stdOutWriter, stdErrWriter,
					hook.Entrypoint,
				)
				if err != nil {
					m.Logger.Warning(
						fmt.Sprintf(":magic_wand:>>> hook %s failed - %s :cross_mark:",
							hook.Name, err.Error()))
					break
				}
				if res > 0 {
					m.Logger.Warning(
						fmt.Sprintf(":magic_wand:>>> hook %s exited with %d - :cross_mark:",
							hook.Name, res))
					break
				}
			}

			m.Logger.Info(
				fmt.Sprintf(":magic_wand:>>> Completed hook %s :check_mark:",
					hook.Name))

		}

	}

}

func (m *Metro) runHook(job *specs.JobRendered, hook *specs.Hook,
	rootfsdir string,
	hostExecutor *executor.HostExecutor,
	chrootExecutor executor.ChrootExecutor,
	stdOutWriter, stdErrWriter *executor.ExecutorWriter,
	envMap *map[string]string) error {

	m.Logger.Info(
		fmt.Sprintf(":magic_wand:>>> Running hook %s",
			hook.Name))

	if hook.Type == specs.HookOuterCreateISO ||
		hook.Type == specs.HookOuterPostChroot ||
		hook.Type == specs.HookOuterPreChroot ||
		hook.Type == specs.HookOuterPreSourcer ||
		hook.Type == specs.HookOuterPostOutput {

		for _, command := range hook.Commands {
			res, err := hostExecutor.RunCommandWithOutput(
				command, *envMap,
				stdOutWriter, stdErrWriter,
				hook.Entrypoint,
			)
			if err != nil {
				return err
			}

			if res > 0 {
				return fmt.Errorf("Hook %s exiting with %d",
					hook.Name, res)
			}
		}

	} else {
		if hook.Type == specs.HookInnerChroot && hook.ChrootDir != "" {
			if !filepath.IsLocal(hook.ChrootDir) {
				return fmt.Errorf("Hook %s requires a workspace-relative chroot_dir", hook.Name)
			}
			rootfsdir = filepath.Join(job.WorkspaceDir, hook.ChrootDir)
		}
		binds := job.GetBindsMap()

		// The binds of the hook win over the binds of the job
		// with the same target.
		if len(hook.Binds) > 0 {
			for _, b := range hook.Binds {
				binds[filepath.Clean(b.Target)] = b.Source
			}
		}

		for _, command := range hook.Commands {

			res, err := chrootExecutor.RunCommandWithOutput(
				command, *envMap,
				stdOutWriter, stdErrWriter,
				hook.Entrypoint,
				rootfsdir,
				binds)
			if err != nil {
				return err
			}

			if res > 0 {
				return fmt.Errorf("Hook %s exiting with %d",
					hook.Name, res)
			}
		}

	}

	m.Logger.Info(
		fmt.Sprintf(":magic_wand:>>> Completed hook %s :check_mark:",
			hook.Name))

	return nil
}

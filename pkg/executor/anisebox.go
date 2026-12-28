/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package executor

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	log "github.com/macaroni-os/mark-devkit/pkg/logger"
	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/macaroni-os/macaronictl/pkg/utils"
)

// AniseBoxExecutor runs the commands with `anise box exec`.
type AniseBoxExecutor struct {
	Config *specs.MarkDevkitConfig
	Logger *log.MarkDevkitLogger

	// Path or name of the anise binary.
	Binary string
	// Box backend: native, buildah
	Backend string
	// Anise configuration file. If empty anise uses its default file.
	BoxConfig string
	Quiet     bool
}

func NewAniseBoxExecutor(c *specs.MarkDevkitConfig, backend, boxConfig string) *AniseBoxExecutor {
	return &AniseBoxExecutor{
		Config:    c,
		Logger:    log.GetDefaultLogger(),
		Binary:    "anise",
		Backend:   backend,
		BoxConfig: boxConfig,
	}
}

// GetArgs returns the arguments of anise.
func (a *AniseBoxExecutor) GetArgs(
	command string, envs map[string]string,
	entrypoint []string,
	rootfsdir string,
	binds map[string]string) ([]string, error) {

	if len(entrypoint) == 0 {
		// Same default of the host executor.
		entrypoint = []string{"/bin/bash", "-c"}
	}

	ans := []string{"box", "exec"}
	if a.BoxConfig != "" {
		ans = append(ans, "--config", a.BoxConfig)
	}
	ans = append(ans,
		"--backend", a.Backend,
		"--rootfs", rootfsdir,
		"--entrypoint", entrypoint[0],
	)

	for _, target := range sortedTargets(binds) {
		source := binds[target]
		if strings.Contains(source, ":") || strings.Contains(target, ":") {
			return nil, fmt.Errorf("Invalid bind %s -> %s: colon not supported",
				source, target)
		}
		source, err := filepath.Abs(source)
		if err != nil {
			return nil, err
		}
		ans = append(ans, "--mount", source+":"+target)
	}

	// The variables of the host aren't passed to the command: anise
	// receives them as arguments, visible to all the users of the host.
	boxEnvs := map[string]string{
		"HOME": "/root",
		"PATH": "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
	}
	for k, v := range envs {
		boxEnvs[k] = v
	}
	keys := []string{}
	for k := range boxEnvs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		ans = append(ans, "--env", k+"="+boxEnvs[k])
	}

	ans = append(ans, "--")
	ans = append(ans, entrypoint[1:]...)

	return append(ans, command), nil
}

// RunCommandWithOutput executes the command and returns its exit code. The
// error is defined only when it isn't possible to execute anise.
//
// NOTE: The anise releases without the propagation of the exit code
// return always 1 when the command fails.
func (a *AniseBoxExecutor) RunCommandWithOutput(
	command string, envs map[string]string,
	outBuffer, errBuffer io.WriteCloser,
	entrypoint []string,
	rootfsdir string,
	binds map[string]string) (int, error) {

	if outBuffer == nil {
		return 1, fmt.Errorf("Invalid outBuffer")
	}
	if errBuffer == nil {
		return 1, fmt.Errorf("Invalid errBuffer")
	}

	args, err := a.GetArgs(command, envs, entrypoint, rootfsdir, binds)
	if err != nil {
		return 1, err
	}

	if !a.Quiet {
		a.Logger.InfoC(
			a.Logger.Aurora.Bold(
				a.Logger.Aurora.BrightCyan(
					fmt.Sprintf(
						":high-speed_train:>>> anise box (%s) executing...\n- rootfs: %s\n- entrypoint: %s\n- command: [%s]",
						a.Backend, rootfsdir, entrypoint, command))))
	}

	boxCommand := exec.Command(utils.TryResolveBinaryAbsPath(a.Binary), args...)
	boxCommand.Stdout = outBuffer
	boxCommand.Stderr = errBuffer
	// The command is already logged here: avoid to print it again.
	boxCommand.Env = append(os.Environ(), "ANISE_LOGGING__LEVEL=warning")

	ans := 0
	err = boxCommand.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			a.Logger.Error("Error on execute anise: " + err.Error())
			return 1, err
		}

		ans = exitErr.ExitCode()
		if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			ans = 128 + int(ws.Signal())
		}
	}

	a.Logger.DebugC(a.Logger.Aurora.Bold(
		a.Logger.Aurora.BrightCyan(
			fmt.Sprintf(":high-speed_train: Exiting [%d]", ans))))

	return ans, nil
}

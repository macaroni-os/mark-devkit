/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/macaroni-os/mark-devkit/pkg/helpers"
)

const (
	egoReposConfPrefix = "ego-"

	reposConfDefault = `[DEFAULT]
main-repo = %s

`
	reposConfKit = `[%s]
location = %s
auto-sync = no
priority = %d
`
)

// RemoveKitReposConf removes the generated Portage entry for a kit.
func (e *Ego) RemoveKitReposConf(name string) error {
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		return fmt.Errorf("invalid kit name %q", name)
	}
	file := filepath.Join(e.Config.GetReposConfPath(), egoReposConfPrefix+name)
	if err := syscall.Unlink(file); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("unable to remove %s: %w", file, err)
	}
	return nil
}

// UpdateReposConf updates the repos.conf files of the enabled
// kits and removes the stale files.
func (e *Ego) UpdateReposConf(res *KitsResolution) error {
	reposConfPath := e.Config.GetReposConfPath()

	e.Logger.InfoC(e.Logger.Aurora.Bold(
		fmt.Sprintf(":pencil:Updating %s...", reposConfPath)))

	if info, err := os.Lstat(reposConfPath); err == nil && info.Mode()&os.ModeSymlink != 0 {
		e.Logger.Info(fmt.Sprintf("Upgrading %s symlink to directory...", reposConfPath))
		if err := os.Remove(reposConfPath); err != nil {
			return err
		}
	}

	err := helpers.EnsureDirWithoutIds(reposConfPath, 0755)
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(reposConfPath)
	if err != nil {
		return err
	}

	existingFiles := make(map[string]bool, 0)
	for _, entry := range entries {
		p := filepath.Join(reposConfPath, entry.Name())
		// Clean up any symlinks.
		if entry.Type()&os.ModeSymlink != 0 {
			if err := os.Remove(p); err != nil {
				return err
			}
			continue
		}
		existingFiles[entry.Name()] = true
	}

	mainRepo := e.Config.GetMainRepo()
	if res.GetKit(mainRepo) == nil || !res.GetKit(mainRepo).Enabled {
		mainRepo = ""
	}

	updatedFiles := make(map[string]bool, 0)
	for _, kit := range res.GetEnabledKits() {
		fname := egoReposConfPrefix + kit.Name
		content := ""
		if kit.Name == mainRepo {
			content = fmt.Sprintf(reposConfDefault, mainRepo)
		}
		content += fmt.Sprintf(reposConfKit, kit.Name,
			e.GetUnprefixedKitDir(kit),
			kit.Priority)

		err = os.WriteFile(filepath.Join(reposConfPath, fname), []byte(content), 0644)
		if err != nil {
			return err
		}
		updatedFiles[fname] = true
	}

	// Clean up stale ego- files.
	for fname := range existingFiles {
		if strings.HasPrefix(fname, egoReposConfPrefix) && !updatedFiles[fname] {
			e.Logger.Debug(fmt.Sprintf("Removing stale repos.conf file %s", fname))
			err := os.Remove(filepath.Join(reposConfPath, fname))
			if err != nil {
				e.Logger.Warning(fmt.Sprintf(
					"Unable to remove stale repos.conf file %s: %s", fname, err.Error()))
			}
		}
	}

	return nil
}

// GetReposConf parses the repos.conf files and returns the
// map of the repositories with their location.
func GetReposConf(reposConfPath string) (map[string]string, []string, error) {
	ans := make(map[string]string, 0)
	order := []string{}

	entries, err := os.ReadDir(reposConfPath)
	if err != nil {
		if os.IsNotExist(err) {
			return ans, order, nil
		}
		return nil, nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(reposConfPath, entry.Name()))
		if err != nil {
			return nil, nil, err
		}

		section := ""
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
				continue
			}
			if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
				section = strings.TrimSpace(line[1 : len(line)-1])
				if section != "DEFAULT" {
					if _, ok := ans[section]; !ok {
						order = append(order, section)
						ans[section] = ""
					}
				}
				continue
			}
			if section == "" || section == "DEFAULT" {
				continue
			}
			kv := strings.SplitN(line, "=", 2)
			if len(kv) == 2 && strings.TrimSpace(kv[0]) == "location" {
				ans[section] = strings.TrimSpace(kv[1])
			}
		}
	}

	return ans, order, nil
}

/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package executor

import (
	"fmt"
	"os"

	specs "github.com/macaroni-os/mark-devkit/pkg/specs"

	"gopkg.in/yaml.v3"
)

// WriteBoxConfig creates a temporary anise configuration file with the
// content of the base file (optional) and the inline options of the box.
// The caller must remove the file.
func WriteBoxConfig(base string, box *specs.ChrootBox) (string, error) {
	config := map[string]interface{}{}
	if base != "" {
		data, err := os.ReadFile(base)
		if err != nil {
			return "", err
		}
		if err = yaml.Unmarshal(data, &config); err != nil {
			return "", fmt.Errorf("Invalid box config %s: %w", base, err)
		}
		if config == nil {
			// Empty file
			config = map[string]interface{}{}
		}
	}

	data, err := yaml.Marshal(&specs.ChrootBox{
		NativeOpts:  box.NativeOpts,
		BuildahOpts: box.BuildahOpts,
	})
	if err != nil {
		return "", err
	}
	inline := map[string]interface{}{}
	if err = yaml.Unmarshal(data, &inline); err != nil {
		return "", err
	}

	section, _ := config["box"].(map[string]interface{})
	if section == nil {
		section = map[string]interface{}{}
	}
	for name, v := range inline {
		opts, _ := section[name].(map[string]interface{})
		if opts == nil {
			opts = map[string]interface{}{}
		}
		if values, ok := v.(map[string]interface{}); ok {
			for key, value := range values {
				opts[key] = value
			}
		}
		section[name] = opts
	}
	config["box"] = section

	data, err = yaml.Marshal(config)
	if err != nil {
		return "", err
	}

	// NOTE: The extension is needed by anise to detect the format.
	f, err := os.CreateTemp("", "mark-devkit-box-*.yaml")
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if errClose := f.Close(); err == nil {
		err = errClose
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}

	return f.Name(), nil
}

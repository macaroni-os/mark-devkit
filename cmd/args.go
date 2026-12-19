/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/

package cmd

import (
	"path/filepath"
	"slices"
)

var (
	egoCmdNames     = []string{"ego", "e"}
	profileCmdNames = []string{"profile", "p", "epro"}
	mixInsCmdNames  = []string{"mix-ins", "mix-in"}
)

// ResolveArgs returns the arguments of the mark-devkit command from
// the name of the executable and its arguments. It permits to use
// mark-devkit through the links:
//
//	ego  -> mark-devkit ego
//	epro -> mark-devkit ego profile
//
// Like the original ego tool, the "--" separator is added after the
// mix-ins command so the mix-ins to remove (-<mix-in>) are not parsed
// as flags.
func ResolveArgs(execName string, args []string) []string {
	ans := []string{}
	switch filepath.Base(execName) {
	case "ego":
		ans = append(ans, "ego")
	case "epro":
		ans = append(ans, "ego", "profile")
	}
	ans = append(ans, args...)

	// Search the sequence: ego [flags] profile mix-ins
	egoFound := false
	for i := 0; i < len(ans)-1; i++ {
		if !egoFound {
			egoFound = slices.Contains(egoCmdNames, ans[i])
			continue
		}
		if !slices.Contains(profileCmdNames, ans[i]) ||
			!slices.Contains(mixInsCmdNames, ans[i+1]) {
			continue
		}

		rest := ans[i+2:]
		if slices.Contains(rest, "--") || slices.Contains(rest, "-h") ||
			slices.Contains(rest, "--help") {
			break
		}
		ans = append(ans[:i+2:i+2], append([]string{"--"}, rest...)...)
		break
	}

	return ans
}

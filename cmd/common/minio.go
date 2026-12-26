/*
	Copyright © 2024-2026 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package cmdcommon

import (
	"os"

	"github.com/spf13/cobra"
)

// The minio options with the environment variable used
// when the flag is not set.
var minioFlagsEnv = map[string]string{
	"minio-bucket":   "MINIO_BUCKET",
	"minio-endpoint": "MINIO_URL",
	"minio-keyid":    "MINIO_ID",
	"minio-secret":   "MINIO_SECRET",
	"minio-region":   "MINIO_REGION",
	"minio-prefix":   "MINIO_PREFIX",
}

// AddMinioFlags adds the flags of the S3/Minio backend. With
// withPrefix it's added also the --minio-prefix flag.
func AddMinioFlags(cmd *cobra.Command, withPrefix bool) {
	flags := cmd.Flags()
	flags.String("minio-bucket", "",
		"Set minio bucket to use or set env MINIO_BUCKET.")
	flags.String("minio-endpoint", "",
		"Set minio endpoint to use or set env MINIO_URL.")
	flags.String("minio-keyid", "",
		"Set minio Access Key to use or set env MINIO_ID.")
	flags.String("minio-secret", "",
		"Set minio Secret Access Key to use or set env MINIO_SECRET.")
	flags.String("minio-region", "",
		"Optionally define the minio region or set env MINIO_REGION.")
	if withPrefix {
		flags.String("minio-prefix", "",
			"Set the prefix path to use or set env MINIO_PREFIX. Note: The path is without initial /.")
	}
}

// GetMinioOpts returns the minio options from the flags or
// from the environment variables. Only the flags defined in
// the command are read.
func GetMinioOpts(cmd *cobra.Command) map[string]string {
	ans := map[string]string{}
	for flag, env := range minioFlagsEnv {
		if cmd.Flags().Lookup(flag) == nil {
			continue
		}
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

/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package helpers

import (
	"context"
	"errors"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// NewMinioClient creates the client of the object storage from the
// options minio-endpoint, minio-bucket, minio-keyid, minio-secret and
// the optional minio-region and minio-ssl. It checks that the bucket exists.
func NewMinioClient(opts map[string]string) (*minio.Client, error) {
	if opts["minio-bucket"] == "" {
		return nil, errors.New("Minio bucket is mandatory")
	}

	if opts["minio-endpoint"] == "" {
		return nil, errors.New("Minio endpoint is mandatory")
	}

	if opts["minio-keyid"] == "" {
		return nil, errors.New("Minio key ID is mandatory")
	}

	if opts["minio-secret"] == "" {
		return nil, errors.New("Minio secret Access key is mandatory")
	}

	mOpts := &minio.Options{
		Creds: credentials.NewStaticV4(
			opts["minio-keyid"],
			opts["minio-secret"],
			"",
		),
		Secure: opts["minio-ssl"] != "false",
	}
	if opts["minio-region"] != "" {
		mOpts.Region = opts["minio-region"]
	}

	client, err := minio.New(opts["minio-endpoint"], mOpts)
	if err != nil {
		return nil, errors.New("Error on create minio client: " + err.Error())
	}

	// Check if the bucket exists
	bucket := opts["minio-bucket"]
	found, err := client.BucketExists(context.Background(), bucket)
	if err != nil {
		return nil, fmt.Errorf("Error on check if the bucket %s: %s", bucket, err.Error())
	}

	if !found {
		return nil, fmt.Errorf("Bucket %s not found", bucket)
	}

	return client, nil
}

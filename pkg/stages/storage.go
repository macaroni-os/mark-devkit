/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package stages

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/helpers"
	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/minio/minio-go/v7"
)

// Object is a file of a target.
type Object struct {
	// Key of the object (S3) or path relative to the directory
	// with "/" as separator.
	Key          string
	Size         int64
	LastModified time.Time
}

func (o *Object) Name() string {
	return path.Base(o.Key)
}

func (o *Object) Dir() string {
	return path.Dir(o.Key)
}

// Storage is the backend of a target.
type Storage interface {
	List() ([]*Object, error)
	Remove(key string) error
	// Description returns the location of the target.
	Description() string
}

// NewStorage creates the storage of the target. The options of
// the S3 targets are the options of helpers.NewMinioClient.
func NewStorage(t *specs.StagesTarget, minioOpts map[string]string) (Storage, error) {
	switch t.Type {
	case specs.STAGES_TARGET_DIR:
		return &DirStorage{Path: t.Path, Recursive: t.IsRecursive()}, nil
	case specs.STAGES_TARGET_S3:
		opts := map[string]string{}
		for k, v := range minioOpts {
			opts[k] = v
		}
		if t.Bucket != "" {
			opts["minio-bucket"] = t.Bucket
		}
		client, err := helpers.NewMinioClient(opts)
		if err != nil {
			return nil, err
		}
		return &S3Storage{
			Client:    client,
			Bucket:    opts["minio-bucket"],
			Prefix:    t.Prefix,
			Recursive: t.IsRecursive(),
		}, nil
	}
	return nil, fmt.Errorf("invalid target type %s", t.Type)
}

// DirStorage manages the stages of a local directory.
type DirStorage struct {
	Path      string
	Recursive bool
}

func (d *DirStorage) Description() string { return d.Path }

func (d *DirStorage) List() ([]*Object, error) {
	ans := []*Object{}
	if _, err := os.Stat(d.Path); os.IsNotExist(err) {
		// A missing directory is like an empty directory.
		return ans, nil
	}

	err := filepath.WalkDir(d.Path, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			if p != d.Path && !d.Recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if !e.Type().IsRegular() {
			return nil
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(d.Path, p)
		if err != nil {
			return err
		}
		ans = append(ans, &Object{
			Key:          filepath.ToSlash(rel),
			Size:         info.Size(),
			LastModified: info.ModTime(),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error on list directory %s: %s", d.Path, err.Error())
	}
	return ans, nil
}

// Remove removes the file and the empty parent directories until
// the directory of the target.
func (d *DirStorage) Remove(key string) error {
	file := filepath.Join(d.Path, filepath.FromSlash(key))
	if err := os.Remove(file); err != nil {
		return err
	}

	root := filepath.Clean(d.Path)
	for dir := filepath.Dir(file); dir != root && strings.HasPrefix(dir, root); dir = filepath.Dir(dir) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			break
		}
		if err := os.Remove(dir); err != nil {
			break
		}
	}
	return nil
}

// S3Storage manages the stages of a bucket.
type S3Storage struct {
	Client    *minio.Client
	Bucket    string
	Prefix    string
	Recursive bool
}

func (s *S3Storage) Description() string {
	return fmt.Sprintf("s3://%s/%s", s.Bucket, s.Prefix)
}

func (s *S3Storage) List() ([]*Object, error) {
	ans := []*Object{}
	listOpts := minio.ListObjectsOptions{
		Recursive: s.Recursive,
		Prefix:    s.Prefix,
	}

	for object := range s.Client.ListObjects(context.Background(), s.Bucket, listOpts) {
		if object.Err != nil {
			return nil, fmt.Errorf("error on retrieve list of objects: %s",
				object.Err.Error())
		}
		// Without recursive the "directories" are returned as prefixes.
		if strings.HasSuffix(object.Key, "/") {
			continue
		}
		ans = append(ans, &Object{
			Key:          object.Key,
			Size:         object.Size,
			LastModified: object.LastModified,
		})
	}
	return ans, nil
}

func (s *S3Storage) Remove(key string) error {
	return s.Client.RemoveObject(context.Background(), s.Bucket, key,
		minio.RemoveObjectOptions{})
}

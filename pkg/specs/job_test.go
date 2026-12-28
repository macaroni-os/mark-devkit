/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package specs_test

import (
	. "github.com/macaroni-os/mark-devkit/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Job binds", func() {
	It("permits the same source on multiple targets", func() {
		j := &JobRendered{Job: &Job{ChrootBinds: []Bind{
			{Source: "/cache", Target: "/a"},
			{Source: "/cache", Target: "/b/"},
		}}}
		Expect(j.GetBindsMap()).To(Equal(map[string]string{
			"/a": "/cache", "/b": "/cache",
		}))
	})
})

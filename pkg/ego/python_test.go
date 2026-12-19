/*
Copyright © 2024-2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package ego_test

import (
	. "github.com/macaroni-os/mark-devkit/pkg/ego"
	"github.com/macaroni-os/mark-devkit/pkg/specs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Default python profile", func() {

	It("Fallback to the default value", func() {
		e := &Ego{Config: specs.NewEgoConfig()}
		Expect(e.GetDefaultPythonProfile()).To(Equal(specs.EGO_DEFAULT_PYTHON_PROFILE))

		e.Meta = newTestMeta()
		Expect(e.GetDefaultPythonProfile()).To(Equal(specs.EGO_DEFAULT_PYTHON_PROFILE))
	})

	It("Use the meta-repo value", func() {
		e := &Ego{Config: specs.NewEgoConfig(), Meta: newTestMeta()}
		e.Meta.KitInfo.DefaultPythonProfile = "python3.12"
		Expect(e.GetDefaultPythonProfile()).To(Equal("python3.12"))
	})

	It("Use the config value", func() {
		e := &Ego{Config: specs.NewEgoConfig(), Meta: newTestMeta()}
		e.Meta.KitInfo.DefaultPythonProfile = "python3.12"
		e.Config.PythonProfile = "python3.11"
		Expect(e.GetDefaultPythonProfile()).To(Equal("python3.11"))
	})
})

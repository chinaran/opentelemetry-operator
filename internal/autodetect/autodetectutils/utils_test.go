// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package autodetectutils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetOperatorNamespace(t *testing.T) {
	existing := filepath.Join(t.TempDir(), "namespace")
	require.NoError(t, os.WriteFile(existing, []byte("from-file"), 0o600))
	missing := filepath.Join(t.TempDir(), "namespace")

	for _, tt := range []struct {
		description string
		envVar      string
		file        string
		expected    string
		shouldError bool
	}{
		{
			description: "env var takes precedence over the file",
			envVar:      "from-env",
			file:        existing,
			expected:    "from-env",
		},
		{
			description: "falls back to the file",
			file:        existing,
			expected:    "from-file",
		},
		{
			description: "neither env var nor file",
			file:        missing,
			shouldError: true,
		},
	} {
		t.Run(tt.description, func(t *testing.T) {
			t.Setenv(NAMESPACE_ENV_VAR, tt.envVar)
			orig := NamespaceFilePath
			NamespaceFilePath = tt.file
			t.Cleanup(func() { NamespaceFilePath = orig })

			namespace, err := GetOperatorNamespace()

			if tt.shouldError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expected, namespace)
		})
	}
}

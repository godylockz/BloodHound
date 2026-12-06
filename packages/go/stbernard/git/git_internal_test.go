// Copyright 2024 Specter Ops, Inc.
//
// Licensed under the Apache License, Version 2.0
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/specterops/bloodhound/packages/go/stbernard/environment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_parseLatestVersion(t *testing.T) {
	latestRelease := *semver.MustParse("v5.5.0")
	latestRC := *semver.MustParse("v5.5.0-rc1")

	t.Run("empty list of versions", func(t *testing.T) {
		_, err := parseLatestVersion([]string{})
		require.ErrorIs(t, err, ErrNoValidSemverFound)
	})

	t.Run("nil list of versions", func(t *testing.T) {
		_, err := parseLatestVersion(nil)
		assert.ErrorIs(t, err, ErrNoValidSemverFound)
	})

	t.Run("list of one invalid version", func(t *testing.T) {
		_, err := parseLatestVersion([]string{"invalid"})
		assert.ErrorIs(t, err, ErrNoValidSemverFound)
	})

	t.Run("list of valid versions with one invalid version", func(t *testing.T) {
		latest, err := parseLatestVersion([]string{"v5.3.0-rc1", "v5.5.0-rc1", "v5.4.0", "invalid"})
		require.Nil(t, err)
		assert.Equal(t, latestRC, latest)
	})

	t.Run("list of valid versions with latest non-RC", func(t *testing.T) {
		latest, err := parseLatestVersion([]string{"v5.3.0-rc1", "v5.5.0", "v5.4.0", "v5.4.0-rc1"})
		require.Nil(t, err)
		assert.Equal(t, latestRelease, latest)
	})
}

func TestParseLatestVersionFromTagsIgnoresUnreachableTags(t *testing.T) {
	var (
		repo = t.TempDir()
		env  = environment.Environment{
			"PATH":              os.Getenv("PATH"),
			"HOME":              repo,
			"GIT_CONFIG_GLOBAL": "/dev/null",
			"GIT_CONFIG_SYSTEM": "/dev/null",
		}
	)
	runGit := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = env.Slice()
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, string(output))
		return string(output)
	}

	runGit("init", "-b", "main")
	runGit("config", "user.name", "Fixture User")
	runGit("config", "user.email", "fixture@example.invalid")
	require.NoError(t, os.WriteFile(filepath.Join(repo, "fixture.txt"), []byte("initial"), 0o600))
	runGit("add", "fixture.txt")
	runGit("commit", "-m", "Initial commit")
	runGit("tag", "v1.0.0")
	runGit("switch", "-c", "future")
	require.NoError(t, os.WriteFile(filepath.Join(repo, "fixture.txt"), []byte("future"), 0o600))
	runGit("add", "fixture.txt")
	runGit("commit", "-m", "Future commit")
	runGit("tag", "v9.9.9")
	runGit("switch", "main")

	version, err := ParseLatestVersionFromTags(repo, env)
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", version.String())
}

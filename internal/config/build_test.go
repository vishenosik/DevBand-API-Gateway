package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/vishenosik/devband-api-gateway/internal/config/tags"
)

func TestGetBuildInfo(t *testing.T) {
	t.Parallel()

	got := GetBuildInfo()
	require.Equal(t, tags.ServiceName, got.ServiceName)
	require.Equal(t, tags.BuildDate, got.BuildDate)
	require.Equal(t, tags.GitBranch, got.GitBranch)
	require.Equal(t, tags.GitCommit, got.GitCommit)
	require.Equal(t, tags.GoVersion, got.GoVersion)
	require.Equal(t, Environment(tags.Env), got.Env)
}

func TestBuildInfoYaml(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	BuildInfoYaml(&buf)

	var got BuildInfo
	require.NoError(t, yaml.Unmarshal(buf.Bytes(), &got))
	require.Equal(t, GetBuildInfo(), got)
}

func TestBuildInfoJson(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	BuildInfoJson(&buf)

	var got BuildInfo
	require.NoError(t, json.Unmarshal(buf.Bytes(), &got))
	require.Equal(t, GetBuildInfo(), got)
}

func TestWriteBuildInfoIgnoresUnknownFormat(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	writeBuildInfo(&buf, 99)
	require.Empty(t, buf.String())
}

func TestWriteBuildInfoWriteError(t *testing.T) {
	t.Parallel()

	want := errors.New("write failed")
	writeBuildInfo(errWriter{err: want}, _json_)
	writeBuildInfo(errWriter{err: want}, _yaml_)
}

func TestFlagsLevelDebug(t *testing.T) {
	orig := flag.CommandLine
	origDebug := FlagDebug
	t.Cleanup(func() {
		flag.CommandLine = orig
		FlagDebug = origDebug
	})

	fs := flag.NewFlagSet("config-test", flag.ContinueOnError)
	flag.CommandLine = fs
	FlagDebug = false

	Flags()
	require.NotNil(t, fs.Lookup("version"))
	require.NotNil(t, fs.Lookup("level-debug"))

	require.NoError(t, fs.Parse([]string{"-level-debug"}))
	require.True(t, FlagDebug)
}

func TestFlagsVersion(t *testing.T) {
	if os.Getenv("CONFIG_TEST_VERSION_FLAG") == "1" {
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
		Flags()
		_ = flag.CommandLine.Parse([]string{"-version"})
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestFlagsVersion$")
	cmd.Env = append(os.Environ(), "CONFIG_TEST_VERSION_FLAG=1")
	out, err := cmd.CombinedOutput()

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	require.Equal(t, 1, exitErr.ExitCode())

	var got BuildInfo
	require.NoError(t, yaml.Unmarshal(out, &got))
	require.Equal(t, GetBuildInfo(), got)
}

type errWriter struct{ err error }

func (w errWriter) Write([]byte) (int, error) {
	return 0, w.err
}

var _ io.Writer = errWriter{}

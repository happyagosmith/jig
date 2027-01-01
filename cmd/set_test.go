package cmd_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/happyagosmith/jig/cmd"
	shell "github.com/mattn/go-shellwords"
	"github.com/stretchr/testify/assert"
)

func TestSet(t *testing.T) {
	tests := []struct {
		name      string
		model     string
		cmd       string
		wantModel string
	}{
		{
			name:      "test setVersions",
			model:     "testdata/model.yaml",
			cmd:       "setVersions %s",
			wantModel: "testdata/model-updated.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			gitsrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				if req.URL.Path == "/api/v4/projects/123/releases/0.0.3" {
					rw.Write([]byte(`{"_links": { "self": "https://jig-test-url/-/releases/0.0.3"}}`))
				} else if req.URL.Path == "/api/v4/projects/123" {
					rw.Write([]byte(`{"web_url": "https://jig-test-url/repo"}`))
				} else {
					http.Error(rw, "Not found", http.StatusNotFound)
				}
			}))
			defer gitsrv.Close()

			modelFile, err := os.CreateTemp("", "model.yaml")
			assert.NoError(t, err)
			defer os.Remove(modelFile.Name())

			f, err := os.ReadFile(tt.model)
			assert.NoError(t, err)

			_, err = modelFile.Write(f)
			assert.NoError(t, err)

			cmdline := fmt.Sprintf(tt.cmd+"  --config testdata/config.yaml --gitURL %s", modelFile.Name(), gitsrv.URL)
			fmt.Println("running: " + cmdline)
			args, _ := shell.Parse(cmdline)
			rootCmd := cmd.NewRootCmd("0.0.1")
			rootCmd.SetArgs(args)
			err = rootCmd.Execute()
			assert.NoError(t, err)

			assertEqualContentFile(t, tt.wantModel, modelFile.Name())
		})
	}
}

func TestSetLatestRelease(t *testing.T) {
	gitsrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/api/v4/projects/123/releases/permalink/latest":
			rw.Write([]byte(`{"tag_name": "0.0.4"}`))
		case "/api/v4/projects/123/releases/0.0.4":
			rw.Write([]byte(`{"_links": { "self": "https://jig-test-url/-/releases/0.0.4"}}`))
		case "/api/v4/projects/123":
			rw.Write([]byte(`{"web_url": "https://jig-test-url/repo"}`))
		default:
			http.Error(rw, "Not found", http.StatusNotFound)
		}
	}))
	defer gitsrv.Close()

	modelFile, err := os.CreateTemp("", "model-latest-*.yaml")
	assert.NoError(t, err)
	defer os.Remove(modelFile.Name())

	initial := "services:\n" +
		"  - label: jig-test\n" +
		"    gitRepoID: \"123\"\n" +
		"    previousVersion: 0.0.1\n" +
		"    version: 0.0.2\n" +
		"    latestRelease: true\n"
	_, err = modelFile.Write([]byte(initial))
	assert.NoError(t, err)
	assert.NoError(t, modelFile.Close())

	rootCmd := cmd.NewRootCmd("0.0.1")
	rootCmd.SetArgs([]string{"setVersions", modelFile.Name(), "--config", "testdata/config.yaml", "--gitURL", gitsrv.URL})
	err = rootCmd.Execute()
	assert.NoError(t, err)

	got, err := os.ReadFile(modelFile.Name())
	assert.NoError(t, err)

	want := "services:\n" +
		"  - label: jig-test\n" +
		"    gitRepoID: \"123\"\n" +
		"    previousVersion: 0.0.2\n" +
		"    version: 0.0.4\n" +
		"    latestRelease: true\n" +
		"    gitRepoURL: https://jig-test-url/repo\n" +
		"    gitReleaseURL: https://jig-test-url/-/releases/0.0.4\n"
	assert.Equal(t, want, string(got))
}

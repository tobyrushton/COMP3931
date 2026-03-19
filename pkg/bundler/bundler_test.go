package bundler

import (
	"archive/zip"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type BundlerTestSuite struct {
	suite.Suite

	dst string
}

func (s *BundlerTestSuite) SetupTest() {
	tmpDir, err := os.MkdirTemp("", "bundle_test")
	assert.NoError(s.T(), err)
	s.dst = tmpDir
	fmt.Printf("Created temp dir: %s\n", s.dst)
}

func (s *BundlerTestSuite) TearDownTest() {
	os.RemoveAll(s.dst)
}

func (s *BundlerTestSuite) TestBundleGoLambda() {
	zipPath, err := Bundle("./test_files/gohandler", s.dst, "go")
	assert.NoError(s.T(), err)
	defer os.Remove(zipPath)

	assertZipContains(s.T(), zipPath, "bootstrap")
}

func (s *BundlerTestSuite) TestBundlePythonLambda() {
	zipPath, err := Bundle("./test_files/pythonhandler", s.dst, "python")
	assert.NoError(s.T(), err)
	defer os.Remove(zipPath)

	assertZipContains(s.T(), zipPath, "handler.py")
}

func (s *BundlerTestSuite) TestBundleNodeLambda() {
	zipPath, err := Bundle("./test_files/nodehandler", s.dst, "node")
	assert.NoError(s.T(), err)
	defer os.Remove(zipPath)

	assertZipContains(s.T(), zipPath, "index.js")
}

func assertZipContains(t *testing.T, zipPath, filename string) {
	t.Helper()

	r, err := zip.OpenReader(zipPath)
	assert.NoError(t, err)
	defer r.Close()

	for _, f := range r.File {
		if f.Name == filename {
			return
		}
	}

	assert.Failf(t, "file %s not found in zip", filename)
}

func TestBundlerTestSuite(t *testing.T) {
	suite.Run(t, new(BundlerTestSuite))
}

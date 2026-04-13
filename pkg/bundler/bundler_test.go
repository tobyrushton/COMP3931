package bundler

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type BundlerTestSuite struct {
	suite.Suite

	dst string
}

func (s *BundlerTestSuite) SetupTest() {
	tmpDir, err := os.MkdirTemp("", "bundle_test")
	assert.NoError(s.T(), err)
	s.dst = tmpDir
}

func (s *BundlerTestSuite) TearDownTest() {
	os.RemoveAll(s.dst)
}

func (s *BundlerTestSuite) TestBundleGoAWS() {
	bundlePath, err := Bundle("./testdata/go/function", s.dst, "go", schema.CloudProviderAWS)
	assert.NoError(s.T(), err)
	defer os.Remove(bundlePath)
}

func (s *BundlerTestSuite) TestBundlePythonLambda() {
	bundlePath, err := Bundle("./testdata/python", s.dst, "python3.14", schema.CloudProviderAWS)
	assert.NoError(s.T(), err)
	defer os.Remove(bundlePath)

	cmd := exec.Command("python3", "-c", "import handler; handler.quote_handler()")
	cmd.Dir = bundlePath

	err = cmd.Run()

	assert.NoError(s.T(), err)
}

func (s *BundlerTestSuite) TestBundleNodeLambda() {
	bundlePath, err := Bundle("./testdata/nodejs", s.dst, "nodejs24.x", schema.CloudProviderAWS)
	assert.NoError(s.T(), err)
	defer os.Remove(bundlePath)

	cmd := exec.Command("node", "-e", "require('./index.js').quote_handler()")
	cmd.Dir = bundlePath

	err = cmd.Run()

	assert.NoError(s.T(), err)
}

func (s *BundlerTestSuite) TestBundleGoGCP() {
	bundlePath, err := Bundle("./testdata/go", s.dst, "go126", schema.CloudProviderGCP)
	assert.NoError(s.T(), err)
	defer os.Remove(bundlePath)

	// build and execute
	binaryPath := filepath.Join(s.dst, "out")

	build := exec.Command("go", "build", "-o", binaryPath, "./function")
	build.Dir = bundlePath

	err = build.Run()
	assert.NoError(s.T(), err)

	cmd := exec.Command(binaryPath)
	cmd.Dir = bundlePath

	err = cmd.Run()
	assert.NoError(s.T(), err)
}

func (s *BundlerTestSuite) TestBundlePythonGCP() {
	bundlePath, err := Bundle("./testdata/python", s.dst, "python313", schema.CloudProviderGCP)
	assert.NoError(s.T(), err)
	defer os.Remove(bundlePath)

	pip := exec.Command(
		"pip",
		"install",
		"-r",
		filepath.Join(bundlePath, "requirements.txt"),
		"--target",
		bundlePath,
	)

	err = pip.Run()
	assert.NoError(s.T(), err)

	cmd := exec.Command("python3", "-c", "import handler; handler.quote_handler()")
	cmd.Dir = bundlePath

	err = cmd.Run()

	assert.NoError(s.T(), err)
}

func (s *BundlerTestSuite) TestBundleNodeGCP() {
	bundlePath, err := Bundle("./testdata/nodejs", s.dst, "nodejs24", schema.CloudProviderGCP)
	assert.NoError(s.T(), err)
	defer os.Remove(bundlePath)

	npm := exec.Command(
		"npm",
		"install",
		"--prefix",
		bundlePath,
		"--production",
	)

	err = npm.Run()
	assert.NoError(s.T(), err)

	cmd := exec.Command("node", "-e", "require('./index.js').quote_handler()")
	cmd.Dir = bundlePath

	err = cmd.Run()

	assert.NoError(s.T(), err)
}

func TestBundlerTestSuite(t *testing.T) {
	suite.Run(t, new(BundlerTestSuite))
}

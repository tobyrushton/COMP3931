package bundler

import (
	"os"
	"os/exec"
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
}

func (s *BundlerTestSuite) TearDownTest() {
	os.RemoveAll(s.dst)
}

func (s *BundlerTestSuite) TestBundleGoAWS() {
	bundlePath, err := Bundle("./testdata/aws/go/function", s.dst, "go")
	assert.NoError(s.T(), err)
	defer os.Remove(bundlePath)
}

func (s *BundlerTestSuite) TestBundlePythonLambda() {
	bundlePath, err := Bundle("./testdata/aws/python", s.dst, "python3.14")
	assert.NoError(s.T(), err)
	defer os.Remove(bundlePath)

	cmd := exec.Command("python3", "-c", "import handler; handler.lambda_handler()")
	cmd.Dir = bundlePath

	err = cmd.Run()

	assert.NoError(s.T(), err)
}

func (s *BundlerTestSuite) TestBundleNodeLambda() {
	bundlePath, err := Bundle("./testdata/aws/nodejs", s.dst, "nodejs24.x")
	assert.NoError(s.T(), err)
	defer os.Remove(bundlePath)

	cmd := exec.Command("node", "-e", "require('./index.js').lambda_handler()")
	cmd.Dir = bundlePath

	err = cmd.Run()

	assert.NoError(s.T(), err)
}

func TestBundlerTestSuite(t *testing.T) {
	suite.Run(t, new(BundlerTestSuite))
}

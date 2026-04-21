package bundler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type bundler func(src, destDir string) (string, error)

type Bundler func(src, dst, runtime string, cloudProvider schema.CloudProvider) (string, error)

func Bundle(src, dst, runtime string, cloudProvider schema.CloudProvider) (string, error) {
	b, err := getBundler(runtime, cloudProvider)
	if err != nil {
		return "", err
	}

	artifactPath, err := b(src, filepath.Join(dst, "handler"))
	if err != nil {
		return "", fmt.Errorf("failed to bundle: %w", err)
	}

	return artifactPath, nil
}

func getBundler(runtime string, provider schema.CloudProvider) (bundler, error) {
	switch provider {
	case schema.CloudProviderAWS:
		switch runtime {
		case "go":
			return awsGoBundler, nil
		case "python3.14", "python3.13", "python3.12", "python3.11", "python3.10":
			return awsPythonBundler, nil
		case "nodejs24.x", "nodejs22.x", "nodejs20.x", "nodesjs18.x":
			return awsNodeBundler, nil
		default:
			return nil, fmt.Errorf("unsupported runtime: %s", runtime)
		}
	case schema.CloudProviderGCP:
		switch runtime {
		case "go126", "go125", "go124", "go123", "go122", "go121", "go120":
			return gcpGoBundler, nil
		case "python314", "python313", "python312", "python311", "python310":
			return gcpPythonBundler, nil
		case "nodejs24", "nodejs22", "nodejs20":
			return gcpNodeBundler, nil
		default:
			return nil, fmt.Errorf("unsupported runtime: %s", runtime)
		}
	default:
		return nil, fmt.Errorf("unsupported cloud provider: %s", provider)
	}
}

func awsGoBundler(src, destDir string) (string, error) {
	binaryPath := filepath.Join(destDir, "bootstrap")
	build := exec.Command("go", "build", "-o", binaryPath, ".")
	build.Env = append(os.Environ(),
		"GOOS=linux",
		"GOARCH=amd64",
		"CGO_ENABLED=0",
	)
	build.Dir = src
	var stderr bytes.Buffer
	build.Stderr = &stderr

	if err := build.Run(); err != nil {
		return "", fmt.Errorf("failed to build Go binary: %w: %s", err, stderr.String())
	}

	return destDir, nil
}

func awsPythonBundler(src, destDir string) (string, error) {
	// install pip dependencies if they exist
	if _, err := os.Stat(filepath.Join(src, "requirements.txt")); err == nil {
		pip := exec.Command(
			"pip",
			"install",
			"-r",
			filepath.Join(src, "requirements.txt"),
			"--target",
			destDir,
		)

		if err := pip.Run(); err != nil {
			return "", fmt.Errorf("failed to install dependencies: %w", err)
		}
	}

	// ensure the destination directory exists
	if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create destination directory: %w", err)
	}

	if err := copy(src+"/.", destDir); err != nil {
		return "", fmt.Errorf("failed to copy source files: %w", err)
	}

	return destDir, nil
}

func awsNodeBundler(src, destDir string) (string, error) {
	// install npm dependencies if they exist
	if _, err := os.Stat(filepath.Join(src, "package.json")); err == nil {
		npm := exec.Command(
			"npm",
			"install",
			"--prefix",
			src,
			"--production",
		)

		if err := npm.Run(); err != nil {
			return "", fmt.Errorf("failed to install dependencies: %w", err)
		}
	}

	// ensure the destination directory exists
	if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create destination directory: %w", err)
	}

	if err := copy(src+"/.", destDir); err != nil {
		return "", fmt.Errorf("failed to copy source files: %w", err)
	}

	return destDir, nil
}

func gcpGoBundler(src, destDir string) (string, error) {
	// first we want to get the go mod file
	var raw struct {
		GoMod string `json:"GOMOD"`
	}

	goEnvCmd := exec.Command("go", "env", "-json")
	goEnvCmd.Dir = src

	goEnv, err := goEnvCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get Go environment: %w: %s", err, string(goEnv))
	}

	if err := json.Unmarshal(goEnv, &raw); err != nil {
		return "", fmt.Errorf("failed to decode Go environment: %w", err)
	}

	// ensure the destination directory exists
	if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create destination directory: %w", err)
	}

	// now that we have the go mod file, time to copy it to the destination directory
	if err := copy(raw.GoMod, destDir); err != nil {
		return "", fmt.Errorf("failed to copy go.mod file: %w", err)
	}
	if err := copy(filepath.Join(filepath.Dir(raw.GoMod), "go.sum"), destDir); err != nil {
		// if go.sum doesn't exist, we can ignore the error
		if !os.IsNotExist(err) {
			return "", fmt.Errorf("failed to copy go.sum file: %w", err)
		}
	}

	// now we can copy the source files
	if err := copy(src+"/.", destDir); err != nil {
		return "", fmt.Errorf("failed to copy source files: %w", err)
	}

	// install dependencies by running `go mod tidy` in the destination directory
	tidyCmd := exec.Command("go", "mod", "tidy")
	tidyCmd.Dir = destDir

	if err := tidyCmd.Run(); err != nil {
		return "", fmt.Errorf("failed to tidy Go modules: %w", err)
	}

	// now we create the vendor directory by running `go mod vendor`
	vendorCmd := exec.Command("go", "mod", "vendor")
	vendorCmd.Dir = destDir

	if err := vendorCmd.Run(); err != nil {
		return "", fmt.Errorf("failed to vendor dependencies: %w", err)
	}

	return destDir, nil
}

func gcpPythonBundler(src, destDir string) (string, error) {
	// check for requirements.txts
	if _, err := os.Stat(filepath.Join(src, "requirements.txt")); err != nil {
		return "", fmt.Errorf("failed to find requirements.txt: %w", err)
	}

	// ensure the destination directory exists
	if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create destination directory: %w", err)
	}

	if err := copy(src+"/.", destDir); err != nil {
		return "", fmt.Errorf("failed to copy source files: %w", err)
	}

	return destDir, nil
}

func gcpNodeBundler(src, destDir string) (string, error) {
	cmd := exec.Command("npm", "root")
	cmd.Dir = src
	npmRoot, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get npm root: %w: %s", err, string(npmRoot))
	}

	// ensure the destination directory exists
	if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create destination directory: %w", err)
	}

	if err := copy(filepath.Join(filepath.Dir(string(npmRoot)), "package.json"), destDir); err != nil {
		return "", fmt.Errorf("failed to copy package.json: %w", err)
	}

	if err := copy(src+"/.", destDir); err != nil {
		return "", fmt.Errorf("failed to copy source files: %w", err)
	}

	return destDir, nil
}

func copy(src, dest string) error {
	cpy := exec.Command("cp", "-r", src, dest)
	cpy.Stdout = os.Stdout
	cpy.Stderr = os.Stderr

	if err := cpy.Run(); err != nil {
		return fmt.Errorf("failed to copy files: %w", err)
	}

	return nil
}

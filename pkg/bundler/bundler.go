package bundler

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type bundler func(src, destDir string) (string, error)

type Bundler func(src, dst, runtime string, cloudProvider schema.CloudProvider) (string, error)

func Bundle(src, dst, runtime string, cloudProvider schema.CloudProvider) (string, error) {
	b, err := getBundler(runtime)
	if err != nil {
		return "", err
	}

	artifactPath, err := b(src, filepath.Join(dst, "handler"))
	if err != nil {
		return "", fmt.Errorf("failed to bundle: %w", err)
	}

	return artifactPath, nil
}

func getBundler(runtime string) (bundler, error) {
	switch runtime {
	case "go":
		return goBundler, nil
	case "python3.14", "python3.13", "python3.12", "python3.11", "python3.10":
		return pythonBundler, nil
	case "nodejs24.x", "nodejs22.x", "nodejs20.x", "nodesjs18.x":
		return nodeBundler, nil
	default:
		return nil, fmt.Errorf("unsupported runtime: %s", runtime)
	}
}

func goBundler(src, destDir string) (string, error) {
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

func pythonBundler(src, destDir string) (string, error) {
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
		pip.Stdout = os.Stdout
		pip.Stderr = os.Stderr

		if err := pip.Run(); err != nil {
			return "", fmt.Errorf("failed to install dependencies: %w", err)
		}
	}

	// ensure the destination directory exists
	if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create destination directory: %w", err)
	}

	cpy := exec.Command("cp", "-r", src+"/.", destDir)
	if err := cpy.Run(); err != nil {
		return "", fmt.Errorf("failed to copy source files: %w", err)
	}

	return destDir, nil
}

func nodeBundler(src, destDir string) (string, error) {
	// install npm dependencies if they exist
	if _, err := os.Stat(filepath.Join(src, "package.json")); err == nil {
		npm := exec.Command(
			"npm",
			"install",
			"--prefix",
			src,
			"--production",
		)
		npm.Stdout = os.Stdout
		npm.Stderr = os.Stderr

		if err := npm.Run(); err != nil {
			return "", fmt.Errorf("failed to install dependencies: %w", err)
		}
	}

	// ensure the destination directory exists
	if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create destination directory: %w", err)
	}

	cpy := exec.Command("cp", "-r", src+"/.", destDir)
	if err := cpy.Run(); err != nil {
		return "", fmt.Errorf("failed to copy source files: %w", err)
	}

	return destDir, nil
}

package bundler

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

type bundler func(src, destDir string) (string, error)

func Bundle(src, dst, runtime string) (string, error) {
	b, err := getBundler(runtime)
	if err != nil {
		return "", err
	}

	artifactPath, err := b(src, dst)
	if err != nil {
		return "", fmt.Errorf("failed to bundle: %w", err)
	}

	zipPath := filepath.Join(dst, "handler.zip")
	if err := zipFile(artifactPath, zipPath); err != nil {
		return "", fmt.Errorf("failed to zip: %w", err)
	}

	return zipPath, nil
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

	return binaryPath, nil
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

	cpy := exec.Command("cp", "-r", src+"/.", destDir)
	if err := cpy.Run(); err != nil {
		return "", fmt.Errorf("failed to copy source files: %w", err)
	}

	return destDir, nil
}

func zipFile(src, dest string) error {
	zipFile, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	writer := zip.NewWriter(zipFile)
	defer writer.Close()

	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	// if directory, walk and add all files
	if info.IsDir() {
		return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(src, path)
			w, err := writer.Create(rel)
			if err != nil {
				return err
			}
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(w, f)
			return err
		})
	}

	// create a single file zip
	w, err := writer.Create("bootstrap")
	if err != nil {
		return err
	}
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}

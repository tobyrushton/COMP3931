package paths

import (
	"errors"
	"os"
	"path/filepath"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../../tests/fakes/IPaths.go . IPaths
type IPaths interface {
	Root() string
	Config() (string, error)
	Pulumi() (string, error)
	Stack(stack string) (string, error)
	RemoveStack(stack string) error
}

type Paths struct {
	root string
}

func New() (*Paths, error) {
	root, err := filepath.Abs(filepath.Dir(os.Args[0]))
	if err != nil {
		return nil, err
	}

	return &Paths{
		root: root,
	}, nil
}

func (p *Paths) Root() string {
	return p.root
}

// checks if workflow.yml exists in the root directory
func (p *Paths) Config() (string, error) {
	_, err := os.Stat(p.root + "/workflow.json")
	if os.IsNotExist(err) {
		return "", err
	}
	return p.root + "/workflow.json", nil
}

// returns the path to the pulumi directory
func (p *Paths) Pulumi() (string, error) {
	path := filepath.Join(p.root, ".workflow", "pulumi")
	err := os.MkdirAll(path, os.ModePerm)
	if err != nil {
		return "", err
	}
	return path, nil
}

// returns the path for the stack directory
// stack name must be a valid directory name and cannot contain any path separators.
func (p *Paths) Stack(stack string) (string, error) {
	if stack == "" || filepath.Base(stack) != stack {
		return "", errors.New("invalid stack name")
	}

	path := filepath.Join(p.root, ".workflow", stack)
	err := os.MkdirAll(path, os.ModePerm)
	if err != nil {
		return "", err
	}
	return path, nil
}

func (p *Paths) RemoveStack(stack string) error {
	if stack == "" || filepath.Base(stack) != stack {
		return errors.New("invalid stack name")
	}

	path := filepath.Join(p.root, ".workflow", stack)
	return os.RemoveAll(path)
}

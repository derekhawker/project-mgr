package repotools

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	app "github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
)

type InstallSpec struct {
	Executable string
	Directory  string
}

type TermSpec struct {
	Label       string
	Executable  string
	Args        []string
	Directory   string
	Checkout    string
	Interactive bool
	Install     *InstallSpec
}

func ResolveToolTarget(root, sourceDirectory string) (string, string, error) {
	canonical, err := managementdb.ValidateRepoRoot(root)
	if err != nil {
		return "", "", err
	}
	target := canonical
	if sourceDirectory != "" {
		if filepath.IsAbs(sourceDirectory) {
			return "", "", errors.New("Invalid repository tool source directory.")
		}
		for _, part := range strings.Split(filepath.ToSlash(sourceDirectory), "/") {
			if part == ".." || part == "." || part == "" {
				return "", "", errors.New("Invalid repository tool source directory.")
			}
		}
		resolved, err := filepath.EvalSymlinks(filepath.Join(canonical, filepath.FromSlash(sourceDirectory)))
		if err != nil || !app.PathWithin(resolved, canonical) || !app.IsDir(resolved) {
			return "", "", errors.New("Tool source directory must be inside the repository.")
		}
		target = resolved
	}
	return canonical, target, nil
}

func LaunchSpec(root, sourceDirectory, kind, name string) (TermSpec, error) {
	_, target, err := ResolveToolTarget(root, sourceDirectory)
	if err != nil {
		return TermSpec{}, err
	}
	var program string
	var args []string
	var label string
	switch kind {
	case "npm_install":
		if !FileExists(filepath.Join(target, "package.json")) || app.IsDir(filepath.Join(target, "node_modules")) {
			return TermSpec{}, errors.New("The selected repository tool is no longer available.")
		}
		program, args, label = "npm", []string{"install"}, "npm install"
	case "npm_script":
		available := false
		for _, script := range PackageScriptsAt(target) {
			if script == name {
				available = true
				break
			}
		}
		if !available {
			return TermSpec{}, errors.New("The selected repository tool is no longer available.")
		}
		program, args, label = "npm", []string{"run", "--", name}, "npm run "+name
	case "make_target":
		available := false
		for _, t := range MakeTargetsAt(target) {
			if t == name {
				available = true
				break
			}
		}
		if !available {
			return TermSpec{}, errors.New("The selected repository tool is no longer available.")
		}
		program, args, label = "make", []string{"--", name}, "make "+name
	case "shell":
		program, label = DefaultShell(), "Terminal"
	default:
		return TermSpec{}, errors.New("Unknown repository tool.")
	}
	executable, err := ResolveExecutable(program)
	if err != nil {
		return TermSpec{}, err
	}
	return TermSpec{Label: label, Executable: executable, Args: args, Directory: target}, nil
}

// DefaultShell returns an absolute shell path for in-app tool terminals.
func DefaultShell() string {
	if shell := os.Getenv("SHELL"); shell != "" && filepath.IsAbs(shell) {
		if info, err := os.Stat(shell); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return shell
		}
	}
	if info, err := os.Stat("/bin/sh"); err == nil && info.Mode().IsRegular() {
		return "/bin/sh"
	}
	return "sh"
}

func FindExecutableOnPath(program string) (string, bool) {
	for _, directory := range filepath.SplitList(os.Getenv("PATH")) {
		if directory == "" {
			continue
		}
		candidate := filepath.Join(directory, program)
		info, err := os.Stat(candidate)
		if err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return candidate, true
		}
	}
	return "", false
}

func ResolveExecutable(program string) (string, error) {
	if strings.ContainsRune(program, filepath.Separator) {
		if info, err := os.Stat(program); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return program, nil
		}
		return "", fmt.Errorf("executable %s was not found", program)
	}
	if path, ok := FindExecutableOnPath(program); ok {
		return path, nil
	}
	return "", fmt.Errorf("%s was not found on PATH", program)
}

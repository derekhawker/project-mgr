package ui

import repotools "github.com/derekhawker/project-mgr/project-manager-go/internal/repotools"

type repoToolEntry = repotools.Entry
type repoToolGroup = repotools.Group
type repoProjectDir = repotools.ProjectDir

type toolInstallSpec = repotools.InstallSpec
type toolTermSpec = repotools.TermSpec

var repoDirSkip = repotools.DirSkip

var parsePackageScripts = repotools.ParsePackageScripts
var parseMakeTargets = repotools.ParseMakeTargets
var packageScriptsAt = repotools.PackageScriptsAt
var makeTargetsAt = repotools.MakeTargetsAt
var discoverProjectDirs = repotools.DiscoverProjectDirs
var discoverRepoTools = repotools.Discover
var fileExists = repotools.FileExists
var resolveRepoToolTarget = repotools.ResolveToolTarget
var repoLaunchSpec = repotools.LaunchSpec
var defaultShell = repotools.DefaultShell
var findExecutableOnPath = repotools.FindExecutableOnPath
var resolveExecutable = repotools.ResolveExecutable

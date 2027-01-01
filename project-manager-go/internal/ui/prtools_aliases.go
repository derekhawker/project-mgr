package ui

import prtools "github.com/derekhawker/project-mgr/project-manager-go/internal/prtools"

type ghRunner = prtools.GHRunner
type gitHubPullRequestCommits = prtools.GitHubPullRequestCommits

type pullRequestToolGroup = prtools.ToolGroup
type pullRequestTreeFile = prtools.ToolTreeFile
type pullRequestWorktreeOwnership = prtools.WorktreeOwnership
type pullRequestWorktreePaths = prtools.WorktreePaths
type pullRequestPackageManager = prtools.PackageManager

const pullRequestToolTreeLimit = prtools.ToolTreeLimit
const pullRequestToolBlobLimit = prtools.ToolBlobLimit

const pullRequestWorktreesDirectoryName = prtools.WorktreesDirectoryName
const pullRequestWorktreeLockName = prtools.WorktreeLockName
const pullRequestWorktreeOwnershipName = prtools.WorktreeOwnershipName
const pullRequestOwnershipFileLimit = prtools.OwnershipFileLimit

var pullRequestLockfiles = prtools.Lockfiles

var validPullRequestCommitID = prtools.ValidCommitID
var fetchGitHubPullRequestCommits = prtools.FetchGitHubPullRequestCommits
var verifyPullRequestCommits = prtools.VerifyPullRequestCommits
var ensurePullRequestCommit = prtools.EnsurePullRequestCommit
var gitInspectionEnv = prtools.GitInspectionEnv
var runGitPRCommand = prtools.RunGitCommand
var runGitPR = prtools.RunGit
var runGitPRInspect = prtools.RunGitInspect
var runGHBounded = prtools.RunGHBounded

var discoverPullRequestTools = prtools.DiscoverTools
var parsePullRequestToolTree = prtools.ParseToolTree
var validPullRequestObjectID = prtools.ValidObjectID
var validPullRequestToolPath = prtools.ValidToolPath
var pullRequestToolPathExcluded = prtools.ToolPathExcluded
var pullRequestToolBlob = prtools.ToolBlob

var validPullRequestRepositoryID = prtools.ValidRepositoryID
var validPullRequestPathComponent = prtools.ValidPathComponent
var canonicalPullRequestAppData = prtools.CanonicalAppData
var resolvePullRequestWorktreePaths = prtools.ResolveWorktreePaths
var ensureSafePullRequestDirectories = prtools.EnsureSafeDirectories
var canonicalPullRequestRepository = prtools.CanonicalRepository
var canonicalPullRequestSourceRoot = prtools.CanonicalSourceRoot
var pullRequestGitCommonDir = prtools.GitCommonDir
var verifyPullRequestToolHead = prtools.VerifyToolHead
var verifyPullRequestSourceOrigin = prtools.VerifySourceOrigin
var ensurePullRequestToolCheckout = prtools.EnsureToolCheckout
var ensurePullRequestWorktree = prtools.EnsureWorktree
var verifyPullRequestWorktree = prtools.VerifyWorktree
var verifyPullRequestCheckoutGitState = prtools.VerifyCheckoutGitState
var pullRequestRegisteredWorktreeRoots = prtools.RegisteredWorktreeRoots
var pullRequestWorktreeRegistered = prtools.WorktreeRegistered
var readPullRequestWorktreeOwnership = prtools.ReadWorktreeOwnership
var writePullRequestWorktreeOwnership = prtools.WriteWorktreeOwnership
var pullRequestLockfileManager = prtools.LockfileManager
var canonicalPullRequestCheckout = prtools.CanonicalCheckout
var detectPullRequestPackageManager = prtools.DetectPackageManager
var pullRequestDependenciesMissing = prtools.DependenciesMissing
var pullRequestInstallState = prtools.InstallState
var pullRequestInstallNeeded = prtools.InstallNeeded
var pullRequestToolLaunchSpec = prtools.ToolLaunchSpec
var verifyPullRequestToolDefinitionClean = prtools.VerifyToolDefinitionClean
var pullRequestToolEntryLabel = prtools.ToolEntryLabel

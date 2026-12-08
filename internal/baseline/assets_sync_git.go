package baseline

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var assetsSyncGitHubRemote = regexp.MustCompile(
	`^(?:https://github\.com/|git@github\.com:|ssh://git@github\.com/)([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+?)(?:\.git)?$`,
)

type assetsSyncSourceGitRunner func(context.Context, ...string) ([]byte, error)

func inspectAssetsSyncCheckout(
	ctx context.Context,
	sourceDir string,
) (assetsSyncCheckout, error) {
	return inspectAssetsSyncCheckoutWithRunner(ctx, sourceDir, runAssetsSyncSourceGit)
}

func inspectAssetsSyncCheckoutWithRunner(
	ctx context.Context,
	sourceDir string,
	gitRunner assetsSyncSourceGitRunner,
) (assetsSyncCheckout, error) {
	resolutionOutput, err := gitRunner(
		ctx,
		"-C", sourceDir,
		"rev-parse", "--show-toplevel", "--verify", "HEAD^{commit}",
	)
	if err != nil {
		return assetsSyncCheckout{}, assetsSyncError(
			AssetsSyncInvalid,
			"skills.setup-snapshot.drift",
			"error",
			filepath.ToSlash(sourceDir),
			"setups",
			fmt.Sprintf("Canonical setup source is not a readable Git checkout: %v.", err),
			"Fix the canonical setup source before synchronizing snapshots.",
			err,
		)
	}
	resolutionLines := strings.Split(strings.TrimSpace(string(resolutionOutput)), "\n")
	if len(resolutionLines) != 2 {
		return assetsSyncCheckout{}, assetsSyncCheckoutError(
			sourceDir,
			fmt.Errorf("git rev-parse returned %d resolution lines, want 2", len(resolutionLines)),
		)
	}
	root, err := filepath.Abs(strings.TrimSpace(resolutionLines[0]))
	if err != nil {
		return assetsSyncCheckout{}, err
	}
	if resolved, resolveErr := filepath.EvalSymlinks(root); resolveErr == nil {
		root = resolved
	}
	revision := strings.TrimSpace(resolutionLines[1])
	if !immutableGitID.MatchString(revision) {
		return assetsSyncCheckout{}, assetsSyncError(
			AssetsSyncInvalid,
			"skills.setup-snapshot.drift",
			"error",
			filepath.ToSlash(sourceDir),
			"setups",
			"Canonical setup source did not resolve to a full immutable commit.",
			"Fix the canonical setup source before synchronizing snapshots.",
			errors.New("source revision is not immutable"),
		)
	}
	status, err := gitRunner(
		ctx,
		"-C", root,
		"status", "--porcelain=v1", "--untracked-files=all",
	)
	if err != nil {
		return assetsSyncCheckout{}, assetsSyncCheckoutError(sourceDir, err)
	}
	if len(status) != 0 {
		return assetsSyncCheckout{}, assetsSyncError(
			AssetsSyncInvalid,
			"skills.setup-snapshot.drift",
			"error",
			filepath.ToSlash(sourceDir),
			"setups",
			"Canonical setup Git checkout contains dirty or untracked source bytes.",
			"Fix the canonical setup source before synchronizing snapshots.",
			errors.New("source checkout is dirty"),
		)
	}
	remote, err := gitRunner(
		ctx,
		"-C", root,
		"remote", "get-url", "origin",
	)
	if err != nil {
		return assetsSyncCheckout{}, assetsSyncCheckoutError(sourceDir, err)
	}
	match := assetsSyncGitHubRemote.FindStringSubmatch(strings.TrimSpace(string(remote)))
	if len(match) != 2 {
		return assetsSyncCheckout{}, assetsSyncError(
			AssetsSyncInvalid,
			"skills.setup-snapshot.drift",
			"error",
			filepath.ToSlash(sourceDir),
			"setups",
			"Canonical setup Git origin is not a portable GitHub repository identity.",
			"Fix the canonical setup source before synchronizing snapshots.",
			errors.New("source origin is not a GitHub repository"),
		)
	}
	return assetsSyncCheckout{
		root:       filepath.Clean(root),
		repository: match[1],
		revision:   revision,
	}, nil
}

func assetsSyncCheckoutError(sourceDir string, err error) error {
	return assetsSyncError(
		AssetsSyncInvalid,
		"skills.setup-snapshot.drift",
		"error",
		filepath.ToSlash(sourceDir),
		"setups",
		fmt.Sprintf("Canonical setup source is not a readable Git checkout: %v.", err),
		"Fix the canonical setup source before synchronizing snapshots.",
		err,
	)
}

func verifyAssetsSyncCommittedFile(
	ctx context.Context,
	checkout assetsSyncCheckout,
	sourcePath string,
) error {
	relative, err := filepath.Rel(checkout.root, sourcePath)
	if err != nil || !safeRelative(filepath.ToSlash(relative)) {
		return errors.New("Canonical setup source file is outside the Git checkout.")
	}
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return fmt.Errorf("Canonical setup source file cannot be read: %w", err)
	}
	var committed []byte
	if checkout.reader != nil {
		committed, err = checkout.reader.batch.Read(checkout.revision + ":" + filepath.ToSlash(relative))
	} else {
		committed, err = runAssetsSyncSourceGit(ctx, "-C", checkout.root, "show", checkout.revision+":"+filepath.ToSlash(relative))
	}

	if err != nil {
		return fmt.Errorf("Canonical setup source file is not committed: %w", err)
	}
	if !bytes.Equal(data, committed) {
		return errors.New("Canonical setup source file bytes do not match the declared commit.")
	}
	return nil
}

func validateAssetsSyncDeclaredSource(
	ctx context.Context,
	raw any,
	checkout assetsSyncCheckout,
	sourcePath string,
) string {
	source, ok := raw.(map[string]any)
	if !ok || len(source) == 0 {
		return "Canonical setup skill has empty external provenance."
	}
	if len(source) != 4 {
		return "Canonical setup skill provenance fields are incomplete or machine-local."
	}
	for _, key := range []string{"type", "repository", "ref", "path"} {
		if _, ok := source[key]; !ok {
			return "Canonical setup skill provenance fields are incomplete or machine-local."
		}
	}
	if source["type"] != "github" {
		return "Canonical setup skill provider must be github."
	}
	if source["repository"] != checkout.repository {
		return "Canonical setup skill repository does not match the Git origin."
	}
	revision, ok := source["ref"].(string)
	if !ok || !immutableGitID.MatchString(revision) {
		return "Canonical setup skill ref must be a full immutable commit."
	}
	var resolved []byte
	var err error
	if checkout.reader != nil {
		resolved, err = checkout.reader.resolve(ctx, revision)
	} else {
		resolved, err = runAssetsSyncSourceGit(ctx, "-C", checkout.root, "rev-parse", "--verify", revision+"^{commit}")
	}

	if err != nil {
		return "Canonical setup skill ref is not available in the Git checkout."
	}
	if strings.TrimSpace(string(resolved)) != revision {
		return "Canonical setup skill ref did not resolve to the declared full commit."
	}
	declaredPath, ok := source["path"].(string)
	if !ok || !safeRelative(declaredPath) {
		return "Canonical setup skill source path is not portable."
	}
	if declaredPath != sourcePath {
		return "Canonical setup skill source path does not match its setup path."
	}
	return ""
}

func assetsSyncFilesystemTreeDigest(root string) (string, error) {
	info, err := os.Lstat(root)
	if err != nil {
		return "", fmt.Errorf("cannot inspect skill tree %s: %w", root, err)
	}
	if !info.IsDir() || info.Mode()&fs.ModeSymlink != 0 {
		return "", fmt.Errorf("skill tree root is not a regular directory: %s", root)
	}
	files := []restoreFile{}
	err = filepath.WalkDir(root, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if current == root {
			return nil
		}
		relative, err := filepath.Rel(root, current)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		info, err := os.Lstat(current)
		if err != nil {
			return fmt.Errorf("cannot inspect skill tree entry %s: %w", relative, err)
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("skill tree entry is a symbolic link: %s", relative)
		}
		if info.IsDir() {
			if entry.Name() == ".git" || entry.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("skill tree entry is not a regular file: %s", relative)
		}
		if fileLinkCount(info) != 1 {
			return fmt.Errorf("skill tree entry is hard linked: %s", relative)
		}
		content, err := os.ReadFile(current)
		if err != nil {
			return fmt.Errorf("cannot read skill tree file %s: %w", relative, err)
		}
		files = append(files, restoreFile{Path: relative, Content: content})
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", fmt.Errorf("skill tree has no regular files: %s", root)
	}
	return portableRestoreDigest(files), nil
}

func assetsSyncCommittedTreeDigest(
	ctx context.Context,
	checkoutRoot, revision, sourcePath string,
) (string, error) {
	return assetsSyncCommittedTreeDigestWithRunner(
		ctx,
		checkoutRoot,
		revision,
		sourcePath,
		execBatchObjectGitRunner{},
	)
}

func assetsSyncCommittedTreeDigestWithRunner(
	ctx context.Context,
	checkoutRoot, revision, sourcePath string,
	gitRunner batchObjectGitRunner,
) (string, error) {
	output, err := gitRunner.Run(
		ctx,
		"-c",
		"core.fsmonitor=false",
		"-C",
		checkoutRoot,
		"ls-tree",
		"-r",
		"-z",
		"--full-tree",
		revision,
		"--",
		sourcePath,
	)
	if err != nil {
		return "", err
	}
	prefix := []byte(sourcePath + "/")
	type treeEntry struct {
		relative string
		object   string
	}
	entries := []treeEntry{}
	for _, raw := range bytes.Split(output, []byte{0}) {
		if len(raw) == 0 {
			continue
		}
		header, rawPath, ok := bytes.Cut(raw, []byte{'\t'})
		parts := bytes.Fields(header)
		if !ok || len(parts) != 3 || !bytes.HasPrefix(rawPath, prefix) {
			return "", fmt.Errorf("Git tree entry escapes source path %s", sourcePath)
		}
		relative := string(rawPath[len(prefix):])
		if assetsSyncIgnoredTreePath(relative) {
			continue
		}
		if !safeRestoreRelative(relative) || path.Clean(relative) != relative {
			return "", fmt.Errorf("Git tree entry has unsafe path %q", relative)
		}
		if string(parts[1]) != "blob" ||
			(string(parts[0]) != "100644" && string(parts[0]) != "100755") {
			return "", fmt.Errorf("Git tree entry is not a regular file: %s", relative)
		}
		entries = append(entries, treeEntry{relative: relative, object: string(parts[2])})
	}
	if len(entries) == 0 {
		return "", fmt.Errorf("Git commit has no regular files under %s", sourcePath)
	}
	reader, err := gitRunner.OpenBatch(
		ctx,
		"-c",
		"core.fsmonitor=false",
		"-C",
		checkoutRoot,
	)
	if err != nil {
		return "", err
	}
	files := make([]restoreFile, 0, len(entries))
	for _, entry := range entries {
		content, err := reader.Read(entry.object)
		if err != nil {
			if closeErr := reader.Close(); closeErr != nil {
				err = errors.Join(err, closeErr)
			}
			return "", err
		}
		files = append(files, restoreFile{Path: entry.relative, Content: content})
	}
	if err := reader.Close(); err != nil {
		return "", err
	}
	return portableRestoreDigest(files), nil
}

func runAssetsSyncSourceGit(ctx context.Context, args ...string) ([]byte, error) {
	gitArgs := append([]string{"-c", "core.fsmonitor=false"}, args...)
	return runRestoreGit(ctx, gitArgs...)
}

func assetsSyncIgnoredTreePath(relative string) bool {
	parts := strings.Split(relative, "/")
	for _, part := range parts[:len(parts)-1] {
		if part == ".git" || part == "node_modules" {
			return true
		}
	}
	return false
}

// assetsSyncGitReader owns the Git processes for one synchronization.
type assetsSyncGitReader struct {
	root      string
	runner    batchObjectGitRunner
	batch     batchObjectContentReader
	trees     map[string][]byte
	revisions map[string][]byte
}

func openAssetsSyncGitReader(ctx context.Context, root string, runner batchObjectGitRunner) (*assetsSyncGitReader, error) {
	batch, err := runner.OpenBatch(ctx, "-c", "core.fsmonitor=false", "-C", root)
	if err != nil {
		return nil, err
	}
	return &assetsSyncGitReader{root: root, runner: runner, batch: batch, trees: map[string][]byte{}, revisions: map[string][]byte{}}, nil
}

func (reader *assetsSyncGitReader) Close() error { return reader.batch.Close() }

func (reader *assetsSyncGitReader) resolve(ctx context.Context, revision string) ([]byte, error) {
	if data, ok := reader.revisions[revision]; ok {
		return data, nil
	}
	data, err := reader.runner.Run(ctx, "-c", "core.fsmonitor=false", "-C", reader.root, "rev-parse", "--verify", revision+"^{commit}")
	if err == nil {
		reader.revisions[revision] = data
	}
	return data, err
}

// Run serves the path-filtered listing expected by the existing digest checks.
func (reader *assetsSyncGitReader) Run(ctx context.Context, args ...string) ([]byte, error) {
	if len(args) < 3 {
		return nil, fmt.Errorf("assets sync git reader: want a listing call ending in <revision> -- <path>, got %d argument(s)", len(args))
	}
	revision, sourcePath := args[len(args)-3], args[len(args)-1]
	tree, ok := reader.trees[revision]
	if !ok {
		var err error
		tree, err = reader.runner.Run(ctx, "-c", "core.fsmonitor=false", "-C", reader.root, "ls-tree", "-r", "-z", "--full-tree", revision)
		if err != nil {
			return nil, err
		}
		reader.trees[revision] = tree
	}
	var output []byte
	for _, entry := range bytes.Split(tree, []byte{0}) {
		_, name, ok := bytes.Cut(entry, []byte{'\t'})
		if ok && (string(name) == sourcePath || bytes.HasPrefix(name, []byte(sourcePath+"/"))) {
			output = append(output, entry...)
			output = append(output, 0)
		}
	}
	return output, nil
}

type assetsSyncBorrowedBatch struct{ batchObjectContentReader }

func (assetsSyncBorrowedBatch) Close() error { return nil }
func (reader *assetsSyncGitReader) OpenBatch(context.Context, ...string) (batchObjectContentReader, error) {
	return assetsSyncBorrowedBatch{reader.batch}, nil
}

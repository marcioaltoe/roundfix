package spec

import (
	"fmt"
	"os"
	"regexp"
)

var archivePullRequestNumber = regexp.MustCompile(`^[1-9][0-9]{0,9}$`)

// RecordArchivePullRequest stores the delivery pull request in an Archive
// Record. Repeating the same number preserves the file byte for byte; a
// different stored number is refused without writing.
func RecordArchivePullRequest(recordPath, number string) (bool, error) {
	if !archivePullRequestNumber.MatchString(number) {
		return false, fmt.Errorf("pull request number must match ^[1-9][0-9]{0,9}$")
	}
	// Never write through a symbolic link: the record must be the file in the
	// archive root, as the Archive Command requires of the paths it writes.
	if info, err := os.Lstat(recordPath); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("Archive Record %s is a symbolic link; refusing to write through it", recordPath)
	}
	content, err := os.ReadFile(recordPath)
	if err != nil {
		return false, fmt.Errorf("read Archive Record: %w", err)
	}
	record, err := ParseArchiveRecord(content)
	if err != nil {
		return false, fmt.Errorf("parse Archive Record: %w", err)
	}
	if record.PullRequest == number {
		return false, nil
	}
	if record.PullRequest != "" {
		return false, fmt.Errorf("Archive Record already records pull request %s; cannot replace it with %s", record.PullRequest, number)
	}
	_, body, err := splitFrontmatter(content)
	if err != nil {
		return false, err
	}
	record.PullRequest = number
	content, err = RenderArchiveRecord(record)
	if err != nil {
		return false, fmt.Errorf("render Archive Record: %w", err)
	}
	frontmatter, _, err := splitFrontmatter(content)
	if err != nil {
		return false, err
	}
	content = append(append([]byte("---\n"), frontmatter...), []byte("\n---\n")...)
	content = append(content, body...)
	if err := os.WriteFile(recordPath, content, 0644); err != nil {
		return false, fmt.Errorf("write Archive Record: %w", err)
	}
	return true, nil
}

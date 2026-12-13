package authoringguard

import "os"

// Directory flock is unavailable on Windows. Snapshot checks still apply.
func lockSettingsRoot(_ *os.Root) (func(), error) { return func() {}, nil }

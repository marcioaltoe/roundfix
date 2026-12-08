package baseline

import (
	"context"
	"testing"
)

func TestTheAssetsSyncGitReaderRefusesAShortListingCall(t *testing.T) {
	reader := &assetsSyncGitReader{trees: map[string][]byte{}, revisions: map[string][]byte{}}
	for _, args := range [][]string{nil, {"HEAD"}, {"HEAD", "--"}} {
		if _, err := reader.Run(context.Background(), args...); err == nil {
			t.Fatalf("Run(%q) returned no error", args)
		}
	}
}

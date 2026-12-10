package startup

import (
	"errors"
	"os"
	"testing"
)

func TestErrIfMissingTreatsAbsentAsNoError(t *testing.T) {
	if err := errIfMissing(os.ErrNotExist); err != nil {
		t.Errorf("missing file should be nil, got %v", err)
	}
	other := errors.New("boom")
	if err := errIfMissing(other); err != other {
		t.Errorf("other errors must pass through, got %v", err)
	}
}

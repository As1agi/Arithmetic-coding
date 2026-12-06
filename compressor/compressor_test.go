package compressor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateInitialSpaceMapReadsUniqueWords(t *testing.T) {
	model := "{\"word\":\"alpha\",\"frequencies\":{}}\n" +
		"{\"word\":\"beta\",\"frequencies\":{}}\n" +
		"{\"word\":\"alpha\",\"frequencies\":{}}\n"
	modelPath := filepath.Join(t.TempDir(), "model.ndjson")
	if err := os.WriteFile(modelPath, []byte(model), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := createInitialSpaceMap(modelPath, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d intervals, want 2", len(got))
	}
	if got["alpha"] != (Interval{Low: 0, High: 0.5}) {
		t.Errorf("alpha interval = %+v, want [0, 0.5)", got["alpha"])
	}
	if got["beta"] != (Interval{Low: 0.5, High: 1}) {
		t.Errorf("beta interval = %+v, want [0.5, 1)", got["beta"])
	}
}

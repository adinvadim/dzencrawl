package article

import (
	"encoding/json"
	"testing"
)

func TestImageInfoReadsTheOriginalButKeepsTheSnapshotShape(t *testing.T) {
	entry := `{"id":"p1","namespace":"zen_doc","groupId":7,"imageName":"pub_a_p1","meta":{"origFormat":"JPEG"},"sizes":{"orig":{"width":1440,"height":1799}}}`
	var info ImageInfo
	if err := json.Unmarshal([]byte(entry), &info); err != nil {
		t.Fatal(err)
	}
	if info.Width != 1440 || info.Height != 1799 || info.Format != "JPEG" {
		t.Fatalf("%+v", info)
	}
	if info.OriginalURL() != "https://avatars.dzeninfra.ru/get-zen_doc/7/pub_a_p1/orig" {
		t.Fatal(info.OriginalURL())
	}
	saved, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"id":"p1","namespace":"zen_doc","groupId":7,"imageName":"pub_a_p1"}`; string(saved) != want {
		t.Fatalf("snapshot entry %s, want %s", saved, want)
	}
}

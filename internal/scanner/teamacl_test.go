package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTeamACLExcluded(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{".csteam/acl.json", "a/.csteam/acl.json.sha256", ".csteam/system/smb.json", "acl.json"} {
		p := filepath.Join(root, filepath.FromSlash(f))
		os.MkdirAll(filepath.Dir(p), 0o700)
		os.WriteFile(p, []byte("x"), 0o600)
	}
	tree, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string]bool{".csteam/acl.json": false, "a/.csteam/acl.json.sha256": false, ".csteam/system/smb.json": true, "acl.json": true} {
		if _, ok := tree[f]; ok != want {
			t.Errorf("%s: in tree %v, want %v", f, ok, want)
		}
	}
}
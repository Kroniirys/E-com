package catalogimport

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestTargetGuards(t *testing.T) {
	good := "postgres://demo:secret@127.0.0.1:55476/catalog_test?sslmode=disable"
	cases := []struct {
		env, dsn, name string
		ok             bool
	}{
		{"test", good, "catalog_test", true},
		{"development", good, "catalog_test", false},
		{"test", good, "catalog", false},
		{"test", good, "different_test", false},
		{"test", "postgres://demo:secret@198.51.100.2:5432/catalog_test", "catalog_test", false},
		{"test", "postgres://demo:secret@localhost:5432/catalog_test", "catalog_test", false},
		{"test", good + "&host=remote", "catalog_test", false},
		{"test", good + "&options=-csearch_path=public", "catalog_test", false},
		{"test", good + "&search_path=public", "catalog_test", false},
		{"test", good + "&sslmode=require", "catalog_test", false},
		{"test", good + "#fragment", "catalog_test", false},
	}
	for _, c := range cases {
		if ok := ValidateTarget(c.env, c.dsn, c.name) == nil; ok != c.ok {
			t.Errorf("target guard mismatch env=%s name=%s", c.env, c.name)
		}
	}
}
func TestSnapshotAndManifestRejections(t *testing.T) {
	m, e := Read("../../../data/catalog/normalized/products.json")
	if e != nil {
		t.Fatal(e)
	}
	if len(m.Products) != 154 || len(m.Categories) != 14 {
		t.Fatal("unexpected curated snapshot")
	}
	data, _ := json.Marshal(m)
	for _, change := range []func(*Manifest){
		func(m *Manifest) { m.Products = append(m.Products, m.Products[0]) },
		func(m *Manifest) { m.Products[0].Category = "missing" },
		func(m *Manifest) { m.Products[0].Stock = -1 },
		func(m *Manifest) { m.Products[0].Images[0].File = "../outside.jpg" },
		func(m *Manifest) { m.Products[0].Images[0].SourceURL = "https://other.test/image.jpg" },
		func(m *Manifest) { m.Products[0].StockOrigin = "real" },
	} {
		var bad Manifest
		_ = json.Unmarshal(data, &bad)
		change(&bad)
		if bad.Validate() == nil {
			t.Fatal("invalid manifest accepted")
		}
	}
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "normalized"), 0700)
	_ = os.Mkdir(filepath.Join(dir, "media"), 0700)
	p := filepath.Join(dir, "normalized/products.json")
	_ = os.WriteFile(p, data, 0600)
	if _, e := Read(p); e == nil {
		t.Fatal("missing media accepted")
	}
	image := m.Products[0].Images[0]
	_ = os.WriteFile(filepath.Join(dir, "media", image.File), []byte("tampered"), 0600)
	if _, e := Read(p); e == nil {
		t.Fatal("tampered media accepted")
	}
	for _, base := range []string{"/relative", "https://user:secret@example.test", "https://example.test/?q=x", "javascript:alert(1)"} {
		if ValidateImageBase(base) == nil {
			t.Fatal("unsafe image base accepted")
		}
	}
}

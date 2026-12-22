package web

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestPickUI(t *testing.T) {
	built := &fstest.MapFile{Data: []byte("built")}
	placeholder := &fstest.MapFile{Data: []byte("placeholder")}

	tests := []struct {
		name string
		all  fstest.MapFS
		want string
	}{
		{
			name: "uses the built UI when it exists",
			all:  fstest.MapFS{"dist/index.html": built, "dist-placeholder/index.html": placeholder},
			want: "built",
		},
		{
			name: "falls back to the placeholder when the UI was not built",
			all:  fstest.MapFS{"dist-placeholder/index.html": placeholder},
			want: "placeholder",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ui, err := pickUI(tc.all)
			if err != nil {
				t.Fatalf("pickUI() error = %v", err)
			}
			got, err := fs.ReadFile(ui, "index.html")
			if err != nil {
				t.Fatalf("read index.html: %v", err)
			}
			if string(got) != tc.want {
				t.Errorf("index.html = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFilesAlwaysHasAnIndexPage(t *testing.T) {
	ui, err := Files()
	if err != nil {
		t.Fatalf("Files() error = %v", err)
	}
	if _, err := fs.Stat(ui, "index.html"); err != nil {
		t.Errorf("index.html is missing from the embedded UI: %v", err)
	}
}

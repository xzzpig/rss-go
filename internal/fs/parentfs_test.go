package fs

import (
	"bytes"
	"io"
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestNewParentFS(t *testing.T) {
	baseFS := fstest.MapFS{
		"file.txt":       &fstest.MapFile{Data: []byte("content")},
		"dir/nested.txt": &fstest.MapFile{Data: []byte("nested content")},
	}

	tests := []struct {
		name       string
		parentPath string
		wantOrigFS bool
	}{
		{"empty path", ".", true},
		{"simple path", "parent", false},
		{"path needs cleaning", "parent/./extra/../", false},
		{"path needs cleaning", "parent/./extra/../../", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NewParentFS(baseFS, tt.parentPath)

			if tt.wantOrigFS {
				if _, ok := result.(fstest.MapFS); !ok {
					t.Errorf("NewParentFS(%q) should return original FS for '.' path", tt.parentPath)
				}
			} else {
				if _, ok := result.(*ParentFS); !ok {
					t.Errorf("NewParentFS(%q) should return *ParentFS", tt.parentPath)
				}
			}
		})
	}
}

func TestParentFS_Open(t *testing.T) {
	baseFS := fstest.MapFS{
		"file.txt":       &fstest.MapFile{Data: []byte("content")},
		"dir/nested.txt": &fstest.MapFile{Data: []byte("nested content")},
	}

	tests := []struct {
		name       string
		parentPath string
		openPath   string
		wantErr    bool
		wantData   string
	}{
		{"open file in parent", "parent", "parent/file.txt", false, "content"},
		{"open nested file in parent", "parent", "parent/dir/nested.txt", false, "nested content"},
		{"open parent path itself", "parent", "parent", false, ""},
		{"open parent path with trailing slash", "parent", "parent/", true, ""},
		{"open outside parent path", "parent", "file.txt", true, ""},
		{"open invalid path", "parent", "../file.txt", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pfs := NewParentFS(baseFS, tt.parentPath)

			file, err := pfs.Open(tt.openPath)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParentFS.Open() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			defer file.Close()

			// If it's a directory, we don't read content
			if tt.openPath == tt.parentPath || tt.openPath+"/" == tt.parentPath+"/" {
				return
			}

			data, err := io.ReadAll(file)
			if err != nil {
				t.Fatalf("Failed to read file: %v", err)
			}

			if string(data) != tt.wantData {
				t.Errorf("File content = %q, want %q", string(data), tt.wantData)
			}
		})
	}
}

func TestParentFS_ReadDir(t *testing.T) {
	baseFS := fstest.MapFS{
		"file.txt":        &fstest.MapFile{Data: []byte("content")},
		"dir/nested.txt":  &fstest.MapFile{Data: []byte("nested content")},
		"dir/another.txt": &fstest.MapFile{Data: []byte("another")},
	}

	tests := []struct {
		name       string
		parentPath string
		readPath   string
		wantErr    bool
		wantCount  int
	}{
		{"read parent root", "parent", "parent", false, 2}, // file.txt and dir/
		{"read parent root with slash", "parent", "parent/", true, 2},
		{"read nested dir", "parent", "parent/dir", false, 2}, // nested.txt and another.txt
		{"read outside parent", "parent", "invalid", true, 0},
		{"read invalid path", "parent", "../invalid", true, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pfs := NewParentFS(baseFS, tt.parentPath).(*ParentFS)

			entries, err := pfs.ReadDir(tt.readPath)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParentFS.ReadDir() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if len(entries) != tt.wantCount {
				t.Errorf("ParentFS.ReadDir() returned %d entries, want %d", len(entries), tt.wantCount)
			}
		})
	}
}

func TestParentFS_ReadFile(t *testing.T) {
	baseFS := fstest.MapFS{
		"file.txt":       &fstest.MapFile{Data: []byte("content")},
		"dir/nested.txt": &fstest.MapFile{Data: []byte("nested content")},
	}

	tests := []struct {
		name       string
		parentPath string
		filePath   string
		wantErr    bool
		wantData   string
	}{
		{"read file in parent", "parent", "parent/file.txt", false, "content"},
		{"read nested file in parent", "parent", "parent/dir/nested.txt", false, "nested content"},
		{"read outside parent path", "parent", "file.txt", true, ""},
		{"read invalid path", "parent", "../file.txt", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pfs := NewParentFS(baseFS, tt.parentPath).(*ParentFS)

			data, err := pfs.ReadFile(tt.filePath)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParentFS.ReadFile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if !bytes.Equal(data, []byte(tt.wantData)) {
				t.Errorf("File content = %q, want %q", string(data), tt.wantData)
			}
		})
	}
}

func TestParentFS_Sub(t *testing.T) {
	baseFS := fstest.MapFS{
		"file.txt":            &fstest.MapFile{Data: []byte("content")},
		"dir/nested.txt":      &fstest.MapFile{Data: []byte("nested content")},
		"dir/subdir/deep.txt": &fstest.MapFile{Data: []byte("deep content")},
	}

	tests := []struct {
		name       string
		parentPath string
		subPath    string
		wantErr    bool
	}{
		{"sub within parent", "parent/dir", "parent/dir/subdir", false},
		{"parent itself", "parent/dir", "parent/dir", false},
		{"higher level dir", "parent/dir/subdir", "parent", false},
		{"unrelated dir", "parent/dir", "other", true},
		{"invalid path", "parent/dir", "../invalid", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pfs := NewParentFS(baseFS, tt.parentPath)

			_, err := fs.Sub(pfs, tt.subPath)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParentFS.Sub() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}
		})
	}
}

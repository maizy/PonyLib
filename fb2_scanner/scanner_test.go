package fb2_scanner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func getMatchedBookTitles(target *ScanTarget) []string {
	scanner := NewFb2Scanner()
	var titles []string
	done := make(chan struct{})
	go func(results <-chan ScannerResult) {
		for res := range results {
			if res.IsSuccess() && res.Metadata != nil {
				titles = append(titles, res.Metadata.Book.Title)
			}
		}
		done <- struct{}{}
	}(scanner.Results)

	scanner.Scan(*target)
	scanner.WaitUntilFinish()
	<-done
	return titles
}

func TestFb2Scanner(t *testing.T) {
	type testData struct {
		expectedBookTitles []string
		target             ScanTarget
	}
	tests := []struct {
		name string
		data testData
	}{
		{
			"plain fb2 file",
			testData{[]string{"Test book 1"}, &FileTarget{Path: "test/data/fs-file/book1.fb2"}},
		},
		{
			"symlink to fb2 file",
			testData{[]string{"Test book 1"}, &FileTarget{Path: "test/data/fs-file/book-symlink.fb2"}},
		},
		{
			"non exist fb2 file",
			testData{nil, &FileTarget{Path: "test/data/fs-file/non-exist-book.fb2"}}},
		{
			"directory with fb2 files, symlinks to fb2 files, bad symlink",
			testData{
				[]string{"Test book 1", "Test book 2", "Test book 4", "Test book 5"},
				&DirectoryTarget{Path: "test/data/fs-dir/dir"},
			},
		},
		{
			"directory tree with fb2 files",
			testData{
				[]string{"Test book 1", "Test book 2", "Test book 3"},
				&DirectoryTarget{Path: "test/data/fs-dir/dir-tree"},
			},
		},
		{
			"directory symlink",
			testData{
				[]string{"Test book 1", "Test book 2", "Test book 3"},
				&DirectoryTarget{Path: "test/data/fs-dir/dir-symlink"},
			},
		},
		{
			"broken dir symlink",
			testData{
				nil,
				&DirectoryTarget{Path: "test/data/fs-dir/broken-dir-symlink"},
			},
		},

		{
			"zip archive with one book",
			testData{[]string{"Test book 1"}, &ZipArchiveTarget{Path: "test/data/zip/book1.zip"}},
		},
		{
			"zip archive with directory tree",
			testData{
				[]string{"Test book 1", "Test book 2", "Test book 3"},
				&ZipArchiveTarget{Path: "test/data/zip/tree.zip"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := assert.New(t)
			a.ElementsMatch(tt.data.expectedBookTitles, getMatchedBookTitles(&tt.data.target))
		})
	}
}

func TestBrokenZipArchive(t *testing.T) {
	a := assert.New(t)
	content, err := os.ReadFile("test/data/zip/tree.zip")
	a.NoError(err)
	brokenZip := filepath.Join(t.TempDir(), "truncated.zip")
	a.NoError(os.WriteFile(brokenZip, content[:300], 0o600))

	ctx := NewScannerContext()
	target := &ZipArchiveTarget{Path: brokenZip}
	var results []ScannerResult
	for res := range target.Scan(ctx) {
		results = append(results, res)
	}

	if a.Len(results, 1) {
		a.False(results[0].IsSuccess())
		a.ErrorContains(*results[0].Error, "unable to open zip archive")
	}
	a.Empty(ctx.openFileSemaphore)
}

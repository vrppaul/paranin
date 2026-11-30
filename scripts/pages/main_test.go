package main

import (
	"os"
	"path/filepath"
	"testing"
)

// repositoryRoot is the folder the fixture folders are named from, relative to this package.
const repositoryRoot = "../.."

func TestAPathNoRequestCanNameIsRefusedBeforeTheFolderIsTouched(test *testing.T) {
	testCases := []struct {
		name string
		path string
	}{
		{name: "a space", path: "/a /b"},
		{name: "no leading slash", path: "blog"},
		{name: "a query", path: "/blog?page=2"},
		{name: "a fragment", path: "/blog#top"},
		{name: "a control character", path: "/a\x7fb"},
		{name: "a bad escape", path: "/%zz"},
	}
	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			folder := test.TempDir()
			if code := run([]string{folder, "/", testCase.path}); code != usageMistaken {
				test.Errorf("run with path %q exited %d, want %d", testCase.path, code, usageMistaken)
			}
			entries, err := os.ReadDir(folder)
			if err != nil {
				test.Fatalf("read the folder: %v", err)
			}
			if len(entries) != 0 {
				test.Errorf("run with path %q wrote %d entries to the folder, want none", testCase.path, len(entries))
			}
		})
	}
}

func TestAPathARequestCanNameIsDrawnIntoTheFolder(test *testing.T) {
	test.Chdir(repositoryRoot)
	folder := test.TempDir()
	if code := run([]string{folder, "/"}); code != succeeded {
		test.Fatalf("run exited %d, want %d", code, succeeded)
	}
	if _, err := os.Stat(filepath.Join(folder, rootFile+fileEnding)); err != nil {
		test.Errorf("the page of %q is not written: %v", "/", err)
	}
}

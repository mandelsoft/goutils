package testutils

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/onsi/gomega/types"

	"github.com/mandelsoft/vfs/pkg/vfs"
)

// Directory describes a directory tree in a file system,
// which can be compared with EqualDirTree.
type Directory interface {
	FileSystem() vfs.FileSystem
	Path() string
}

type directory struct {
	fs   vfs.FileSystem
	path string
}

var _ Directory = (*directory)(nil)

// DirTree describes the directory tree below the given path
// of a file system.
func DirTree(fs vfs.FileSystem, path string) Directory {
	return &directory{fs, path}
}

func (d *directory) FileSystem() vfs.FileSystem {
	return d.fs
}

func (d *directory) Path() string {
	return d.path
}

func (d *directory) String() string {
	return d.path
}

////////////////////////////////////////////////////////////////////////////////

type entryKind string

const (
	kindDir  entryKind = "dir"
	kindFile entryKind = "file"
	kindLink entryKind = "link"
)

type entry struct {
	kind entryKind
	// data is the file content or the link target.
	data []byte
}

// readTree provides the entries of a directory tree by their
// relative paths. Symbolic links are not followed.
func readTree(d Directory) (map[string]*entry, error) {
	fs := d.FileSystem()
	info, err := fs.Stat(d.Path())
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is no directory", d.Path())
	}
	result := map[string]*entry{}
	return result, readDir(fs, d.Path(), "", result)
}

func readDir(fs vfs.FileSystem, path, rel string, result map[string]*entry) error {
	list, err := vfs.ReadDir(fs, path)
	if err != nil {
		return err
	}
	for _, e := range list {
		p := vfs.Join(fs, path, e.Name())
		r := e.Name()
		if rel != "" {
			r = rel + "/" + e.Name()
		}
		info, err := fs.Lstat(p)
		if err != nil {
			return err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := fs.Readlink(p)
			if err != nil {
				return err
			}
			result[r] = &entry{kindLink, []byte(target)}
		case info.IsDir():
			result[r] = &entry{kind: kindDir}
			if err := readDir(fs, p, r, result); err != nil {
				return err
			}
		default:
			data, err := vfs.ReadFile(fs, p)
			if err != nil {
				return err
			}
			result[r] = &entry{kindFile, data}
		}
	}
	return nil
}

////////////////////////////////////////////////////////////////////////////////

// EqualDirTree succeeds, if the actual Directory has the same structure
// and content as the expected one: the same relative paths (including
// empty directories) with the same kind (directory, file or symbolic link),
// byte-equal file content and equal link targets. File modes and times
// are ignored. Both trees may reside in different file systems.
// The failure message lists all differences.
func EqualDirTree(expected Directory) types.GomegaMatcher {
	return &dirTreeMatcher{expected: expected}
}

type dirTreeMatcher struct {
	expected Directory
	diffs    []string
}

func (m *dirTreeMatcher) Match(actual interface{}) (bool, error) {
	a, ok := actual.(Directory)
	if !ok {
		return false, fmt.Errorf("EqualDirTree expects a Directory, but got %T", actual)
	}
	at, err := readTree(a)
	if err != nil {
		return false, fmt.Errorf("actual tree: %w", err)
	}
	et, err := readTree(m.expected)
	if err != nil {
		return false, fmt.Errorf("expected tree: %w", err)
	}
	m.diffs = compareTrees(at, et)
	return len(m.diffs) == 0, nil
}

func (m *dirTreeMatcher) FailureMessage(actual interface{}) string {
	return fmt.Sprintf("Expected directory tree %s to equal %s:\n    %s",
		actual.(Directory).Path(), m.expected.Path(), strings.Join(m.diffs, "\n    "))
}

func (m *dirTreeMatcher) NegatedFailureMessage(actual interface{}) string {
	return fmt.Sprintf("Expected directory tree %s not to equal %s",
		actual.(Directory).Path(), m.expected.Path())
}

// compareTrees provides the differences sorted by path.
func compareTrees(actual, expected map[string]*entry) []string {
	paths := map[string]struct{}{}
	for p := range actual {
		paths[p] = struct{}{}
	}
	for p := range expected {
		paths[p] = struct{}{}
	}
	sorted := make([]string, 0, len(paths))
	for p := range paths {
		sorted = append(sorted, p)
	}
	sort.Strings(sorted)

	var diffs []string
	for _, p := range sorted {
		a, e := actual[p], expected[p]
		switch {
		case a == nil:
			diffs = append(diffs, fmt.Sprintf("missing: %s", p))
		case e == nil:
			diffs = append(diffs, fmt.Sprintf("unexpected: %s", p))
		case a.kind != e.kind:
			diffs = append(diffs, fmt.Sprintf("kind differs: %s (%s instead of %s)", p, a.kind, e.kind))
		case a.kind == kindLink && !bytes.Equal(a.data, e.data):
			diffs = append(diffs, fmt.Sprintf("link target differs: %s (%q instead of %q)", p, a.data, e.data))
		case a.kind == kindFile && !bytes.Equal(a.data, e.data):
			diffs = append(diffs, fmt.Sprintf("content differs: %s (%s)", p, contentDiff(a.data, e.data)))
		}
	}
	return diffs
}

// contentDiff describes the first difference of two file contents.
func contentDiff(actual, expected []byte) string {
	if isBinary(actual) || isBinary(expected) {
		return fmt.Sprintf("binary, %d instead of %d bytes", len(actual), len(expected))
	}
	al := strings.Split(string(actual), "\n")
	el := strings.Split(string(expected), "\n")
	for i := 0; i < len(al) || i < len(el); i++ {
		switch {
		case i >= len(al):
			return fmt.Sprintf("line %d: missing, expected %q", i+1, el[i])
		case i >= len(el):
			return fmt.Sprintf("line %d: unexpected %q", i+1, al[i])
		case al[i] != el[i]:
			return fmt.Sprintf("line %d: %q instead of %q", i+1, al[i], el[i])
		}
	}
	return "equal lines"
}

func isBinary(data []byte) bool {
	return bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data)
}

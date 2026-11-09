package testutils_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/mandelsoft/goutils/testutils"
	"github.com/mandelsoft/vfs/pkg/vfs"
	"github.com/mandelsoft/vfs/pkg/yamlfs"
)

// tree creates a file system described by a yaml document.
func tree(doc string) vfs.FileSystem {
	return Must(yamlfs.New([]byte(doc)))
}

var _ = Describe("directory tree matcher", func() {
	content := `
a: |
  line 1
  line 2
dir:
  b: b
  lnk:
    $type: symlink
    value: ../a
empty: {}
`

	It("matches equal trees in different file systems", func() {
		Expect(DirTree(tree(content), "/")).To(EqualDirTree(DirTree(tree(content), "/")))
	})

	It("matches sub trees", func() {
		fs := tree(`
one:
  dir:
    b: b
two:
  dir:
    b: b
`)
		Expect(DirTree(fs, "/one")).To(EqualDirTree(DirTree(fs, "/two")))
	})

	It("ignores file modes", func() {
		fs := tree(content)
		MustBeSuccessful(fs.Chmod("/a", 0o600))
		Expect(DirTree(fs, "/")).To(EqualDirTree(DirTree(tree(content), "/")))
	})

	It("reports all differences sorted by path", func() {
		actual := DirTree(tree(`
a: |
  line 1
  changed
dir:
  b: {}
  lnk:
    $type: symlink
    value: a
extra: x
`), "/")
		m := EqualDirTree(DirTree(tree(content), "/"))
		Expect(m.Match(actual)).To(BeFalse())
		Expect(m.FailureMessage(actual)).To(Equal(`Expected directory tree / to equal /:
    content differs: a (line 2: "changed" instead of "line 2")
    kind differs: dir/b (dir instead of file)
    link target differs: dir/lnk ("a" instead of "../a")
    missing: empty
    unexpected: extra`))
	})

	It("reports missing and additional lines", func() {
		short := DirTree(tree(`a: "1"`), "/")
		long := DirTree(tree(`a: "1\n2"`), "/")

		m := EqualDirTree(long)
		Expect(m.Match(short)).To(BeFalse())
		Expect(m.FailureMessage(short)).To(ContainSubstring(`content differs: a (line 2: missing, expected "2")`))

		m = EqualDirTree(short)
		Expect(m.Match(long)).To(BeFalse())
		Expect(m.FailureMessage(long)).To(ContainSubstring(`content differs: a (line 2: unexpected "2")`))
	})

	It("reports binary content by size", func() {
		actual := DirTree(tree(`a: !!binary eAA=`), "/")
		m := EqualDirTree(DirTree(tree(`a: !!binary eAB5`), "/"))
		Expect(m.Match(actual)).To(BeFalse())
		Expect(m.FailureMessage(actual)).To(ContainSubstring("content differs: a (binary, 2 instead of 3 bytes)"))
	})

	It("provides the negated failure message", func() {
		Expect(EqualDirTree(DirTree(tree(content), "/dir")).NegatedFailureMessage(DirTree(tree(content), "/"))).To(Equal("Expected directory tree / not to equal /dir"))
	})

	It("rejects other actual values", func() {
		_, err := EqualDirTree(DirTree(tree(content), "/")).Match("/")
		Expect(err).To(MatchError("EqualDirTree expects a Directory, but got string"))
	})

	It("rejects missing directories and files", func() {
		fs := tree(content)
		_, err := EqualDirTree(DirTree(fs, "/")).Match(DirTree(fs, "/missing"))
		Expect(err).To(MatchError(ContainSubstring("actual tree:")))
		_, err = EqualDirTree(DirTree(fs, "/a")).Match(DirTree(fs, "/"))
		Expect(err).To(MatchError(`expected tree: "/a" is no directory`))
	})
})

package models

import "io/fs"

type IndexType int

const (
	ByModifiedTime IndexType = iota
	ByExtension
)

type File struct {
	info      fs.FileInfo
	moved     bool
	deleted   bool
	dest      string
	src       string
	index     int
	indexType IndexType
}

func (f *File) Info() fs.FileInfo {
	return f.info
}
func (f *File) Moved() bool {
	return f.moved
}
func (f *File) Deleted() bool {
	return f.deleted
}
func (f *File) Dest() string {
	return f.dest
}
func (f *File) Src() string {
	return f.src
}
func (f *File) Index() int {
	return f.index
}
func (f *File) IndexType() IndexType {
	return f.indexType
}
func (f *File) SetMoved(moved bool) {
	f.moved = moved
}
func (f *File) SetDeleted(deleted bool) {
	f.deleted = deleted
}
func (f *File) SetDest(dest string) {
	f.dest = dest
}
func (f *File) SetSrc(src string) {
	f.src = src
}
func (f *File) SetIndex(index int) {
	f.index = index
}
func (f *File) SetIndexType(indexType IndexType) {
	f.indexType = indexType
}

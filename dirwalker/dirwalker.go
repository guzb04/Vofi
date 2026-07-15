package dirwalker

import (
	"os"
	"path/filepath"
	"strings"
)

type DirStackItem struct {
	File os.DirEntry
	Path string
}

type ParsedFile struct {
	Name string
	Path string
}

type DirWalker struct {
	DirStack    []DirStackItem
	ParsedFiles []ParsedFile
}

func NewDirWalker(size int, path string) *DirWalker {

	stack := make([]DirStackItem, 0, size)
	parsedFiles := make([]ParsedFile, 0, size)

	for i := range stack {
		stack[i].Path = path
	}
	w := DirWalker{
		stack,
		parsedFiles,
	}
	return &w
}

func (dw *DirWalker) Walk() {
	for len(dw.DirStack) > 0 {
		f := dw.DirStack[len(dw.DirStack)-1]
		dw.DirStack = dw.DirStack[:len(dw.DirStack)-1]

		if f.File.IsDir() {
			files, err := os.ReadDir(f.Path)
			if err != nil {
				print(err)
			} else {
				for i := range files {
					stackItem := DirStackItem{
						files[i],
						f.Path + "\\" + files[i].Name(),
					}
					dw.DirStack = append(dw.DirStack, stackItem)
				}
			}
		} else {
			nameNoExtension := strings.TrimSuffix(f.File.Name(), filepath.Ext(f.File.Name()))
			newFile := ParsedFile{
				Path: f.Path + "\\" + f.File.Name(),
				Name: nameNoExtension,
			}
			dw.ParsedFiles = append(dw.ParsedFiles, newFile)
		}
	}
}

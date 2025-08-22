package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func dirTree(vivod *bytes.Buffer, puth string, CurrFile bool) error {
	return treeRecursive(vivod, puth, "", CurrFile)
}

func treeRecursive(out *bytes.Buffer, path string, prefix string, printFiles bool) error {
	Files, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	var Folders, FilesOnly []os.DirEntry

	for _, file := range Files {
		if file.IsDir() {
			Folders = append(Folders, file)
		} else {
			if printFiles {
				FilesOnly = append(FilesOnly, file)
			}
		}
	}

	/*
		sort.Slice(papki, func(i, j int) bool {
			return papki[i].Name() < papki[j].Name()
		})

		sort.Slice(filesOnly, func(i, j int) bool {
			return filesOnly[i].Name() < filesOnly[j].Name()
		})
	*/

	allFiles := append(Folders, FilesOnly...)
	numFiles := len(allFiles)

	sort.Slice(allFiles, func(i, j int) bool {
		return allFiles[i].Name() < allFiles[j].Name()
	})

	for i, file := range allFiles {

		last := i == numFiles-1
		conn := "├───"
		prefixAdd := "│\t"

		if last {
			conn = "└───"
			prefixAdd = "\t"
		}

		if file.IsDir() {
			fmt.Fprintf(out, "%s%s%s\n", prefix, conn, file.Name())
		} else {
			info, _ := file.Info()
			size := info.Size()
			sizeStr := ""
			if size == 0 {
				sizeStr = " (empty)"
			} else {
				sizeStr = fmt.Sprintf(" (%db)", size)
			}
			fmt.Fprintf(out, "%s%s%s%s\n", prefix, conn, file.Name(), sizeStr)
		}

		if file.IsDir() {
			newPath := filepath.Join(path, file.Name())
			newPrefix := prefix + prefixAdd
			err := treeRecursive(out, newPath, newPrefix, printFiles)

			if err != nil {
				return err
			}
		}

	}
	return nil
}

func main() {

	out := &bytes.Buffer{}
	path := "."
	printFiles := false

	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	if len(os.Args) > 2 && os.Args[2] == "-f" {
		printFiles = true
	}

	err := dirTree(out, path, printFiles)

	if err != nil {
		panic(err.Error())
	}
	fmt.Print(out.String())
}

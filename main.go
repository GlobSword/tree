package HW1

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func dirTree(vivod *os.File, puth string, fayli bool) error {
	return treeRecursive(vivod, puth, "", fayli)
}

func treeRecursive(out *os.File, path string, prefix string, printFiles bool) error {
	filik, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	var papki, filesOnly []os.DirEntry

	for _, file := range filik {
		if file.IsDir() {
			papki = append(papki, file)
		} else {
			if printFiles {
				filesOnly = append(filesOnly, file)
			}
		}
	}

	sort.Slice(papki, func(i, j int) bool {
		return papki[i].Name() < papki[j].Name()
	})

	sort.Slice(filesOnly, func(i, j int) bool {
		return filesOnly[i].Name() < filesOnly[j].Name()
	})

	allFiles := append(papki, filesOnly...)
	numFiles := len(allFiles)

	for i, file := range allFiles {

		last := i == numFiles-1
		conn := "├───"
		prefixAdd := "│   "

		if last {
			conn = "└───"
			prefixAdd = "    "
		}

		fmt.Fprintf(out, "%s%s%s\n", prefix, conn, file.Name())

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

	out := os.Stdout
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

}

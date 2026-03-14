package filewatcher

import (
	"errors"
	"os"
	"sync"
)

func GetFilesMap(dir []byte, files [][]byte)(map[string][]byte, error){
	result := make(map[string][]byte)
	names := make([]string, len(files))
	errch  := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(len(files))
	for i, file  := range files {
		go func (f []byte, index int) {
			var err error
			files[index], err = os.ReadFile(string(dir) + string(f))
			if err != nil {
				errch <- err
			}
			names[index] = string(f)
			wg.Done()
		}(file, i)
	}
	wg.Wait()
	select {
		case err := <- errch: {
			return nil, err
		}
		default:
	}
	for i := range files {
		result[names[i]] = files[i]
	}
	return result, nil
}

func GetFilesInTarget(dir string)([]string, error){
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{}, err
	}
	files := filterFiles(entries)
	if len(files) == 0 {
		return []string{}, errors.New("no files in directory")
	}
	return files, nil
}

func filterFiles(entries []os.DirEntry) []string {
	var files []string
	for _, file := range entries {
		if !file.IsDir(){
			files = append(files, file.Name())
		}
	}
	return files
}
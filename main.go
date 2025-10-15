package main

import (
	"fmt"
	"kondo/app/internal/bins"
	"kondo/app/internal/config"
	"log"
	"os"
	"path/filepath"
	"strconv"
)

func createBuckets(key int) {
	// Placeholder for bucket creation logic
	fmt.Printf("Creating bucket for index: %d\n", key)
	err := os.Mkdir(config.KONDO_PATH+"/"+strconv.Itoa(key), 0755) // create directory if not exists
	if err != nil && !os.IsExist(err) {
		log.Fatal(err)
	}
}

func main() {
	//buckets := make(map[int][]string)
	// buckets := make(map[int]bool)
	bins.CreateMainBucket()
	//1. Walkthrough the directory
	//2. Get the file name and extension and last accessed
	//3. if file is not a directory
	//3a. calculate week index
	//3b. find or craete week index bucket
	//3c. place file into it's appropiate week index

	// Using filepath.WalkDir - processes files one by one - this INCLUIDES SUB DIRECTORIES!!!
	err := filepath.WalkDir(config.DOWNLOADS_PATH, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip the root directory itself
		if path == config.DOWNLOADS_PATH {
			return nil
		}

		// Get the built-in FileInfo
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil // skip directories
		}

		file := bins.File{
			info: info,
			src:  path,
		}
		fmt.Printf("Processing file: %s\n", file.info.Name())
		//MoveByWeekIndex(file, path)
		//MoveByFileExtension(info, buckets, path)
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}
}

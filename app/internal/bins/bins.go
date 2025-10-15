package bins

import (
	"fmt"
	"io/fs"
	"kondo/app/internal/config"
	"kondo/app/internal/models"
	"log"
	"os"
	"path/filepath"
	"strconv"
)

var (
	bins = make(map[int][]models.File) // map to track created bins
)

func GetBins() map[int][]models.File {
	return bins
}

func SetBins(index int, file models.File) {
	bins[index] = append(bins[index], file)
}

func DoesBinExist(index int) bool {
	_, exists := bins[index]
	return exists
}

func CreateMainBin() {
	err := os.Mkdir(config.KONDO_PATH, 0755) // create main directory if not exists
	if err != nil && !os.IsExist(err) {
		log.Fatal(err)
	}
}

func CreateBins(key int) {
	// Placeholder for bucket creation logic
	fmt.Printf("Creating bucket for index: %d\n", key)
	err := os.Mkdir(config.KONDO_PATH+"/"+strconv.Itoa(key), 0755) // create directory if not exists
	if err != nil && !os.IsExist(err) {
		log.Fatal(err)
	}
}

func PrintFileInfo(info fs.FileInfo, path string) {
	fmt.Println("Processing:", info.Name())
	fmt.Println("Size:", info.Size())
	fmt.Println("Is Directory:", info.IsDir())
	fmt.Println("Extension:", filepath.Ext(info.Name()))
	fmt.Println("Modified:", info.ModTime())
	fmt.Println("Filepath:", path)
	fmt.Println("-----")
}

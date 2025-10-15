package extensions

import (
	"fmt"
	"kondo/app/internal/bins"
	"kondo/app/internal/config"
	"kondo/app/internal/models"
	"os"
	"path/filepath"
	"strconv"
)

var (
	extToInt   = make(map[string]int) // extension to int mapping
	nextExtInt = 1                    // next available int for new extension
)

// func calcFileExtensionIndex(file fs.FileInfo) int {
// 	ext := filepath.Ext(file.Name())
// 	if ext == "" {
// 		ext = "_noext" // handle files with no extension
// 	}
// 	if val, ok := extToInt[ext]; ok {
// 		return val
// 	}
// 	extToInt[ext] = nextExtInt
// 	nextExtInt++
// 	return extToInt[ext]
// }

func calcFileExtensionIndex(file models.File) int {
	ext := filepath.Ext(file.info.Name())
	if ext == "" {
		ext = "_noext" // handle files with no extension
	}
	if val, ok := extToInt[ext]; ok {
		return val
	}
	extToInt[ext] = nextExtInt
	nextExtInt++
	return extToInt[ext]
}

func MoveByFileExtension(file models.File, path string) {
	extIndex := calcFileExtensionIndex(file)
	if !bins.DoesBinExist(extIndex) {
		bins.CreateBins(extIndex)
		bins.SetBins(extIndex, file)
	}
	fileName := filepath.Base(file.info.Name())
	fmt.Println("Moving file to:", config.KONDO_PATH+"/"+strconv.Itoa(extIndex)+"/"+fileName)
	os.Rename(path, config.KONDO_PATH+"/"+strconv.Itoa(extIndex)+"/"+fileName) // move file to its week index bucket
}

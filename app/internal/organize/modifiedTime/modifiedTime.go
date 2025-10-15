package modifiedtime

import (
	"fmt"
	"io/fs"
	"kondo/app/internal/bins"
	"kondo/app/internal/config"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

var (
	EPOCH = time.Date(1970, 1, 5, 0, 0, 0, 0, time.UTC) // First Monday of 1970
)

func calcWeekIndexByModTime(file fs.FileInfo) int {
	t := file.ModTime().In(time.UTC)
	offset := (int(t.Weekday()) - int(time.Monday) + 7) % 7
	weekStart := time.Date(t.Year(), t.Month(), t.Day()-offset, 0, 0, 0, 0, time.UTC)
	const oneWeek = 7 * 24 * time.Hour // Duration of one week
	return int(weekStart.Sub(EPOCH) / oneWeek)
}

func MoveByWeekIndex(info fs.FileInfo, folder map[int]bool, path string) {
	weekIndex := calcWeekIndexByModTime(info)
	if !folder[weekIndex] {
		bins.CreateBins(weekIndex)
		folder[weekIndex] = true
	}
	fileName := filepath.Base(info.Name())
	fmt.Println("Moving file to:", config.KONDO_PATH+"/"+strconv.Itoa(weekIndex)+"/"+fileName)
	os.Rename(path, config.KONDO_PATH+"/"+strconv.Itoa(weekIndex)+"/"+fileName) // move file to its week index bucket

}

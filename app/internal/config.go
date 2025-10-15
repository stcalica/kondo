package config

import "time"

const (
	DESKTOP_PATH   = "/Users/kyle/Desktop"
	DOWNLOADS_PATH = "/Users/kyle/Desktop/kondo-WEEKS" //"/Users/kyle/Downloads"
	KONDO_PATH     = DESKTOP_PATH + "/kondo"
	EPOCH          = time.Date(1970, 1, 5, 0, 0, 0, 0, time.UTC) // First Monday of 1970
)

package utils

import (
	"fmt"
	"os"
)

// SyncDirectories to check basic directories is exist. if they are not exist,it will be create.
func SyncDirectories(directories []string) {

	for _, v := range directories {
		isExistDir(v)
	}
}

func isExistDir(dirPath string) {
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		if err := os.MkdirAll(dirPath, 0750); err != nil {
			fmt.Println("Error in create directory:", err)
		}
	}
}

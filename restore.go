package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	backupDir = `D2Backup`
)

type RestorePoint struct {
	Name  string
	Date  time.Time
	files []*os.File
}

func (rs *RestorePoint) Restore() {
	path, _ := SavedDirectory()
	TransferFiles(path, rs.files)
}

func RestorePoints() []RestorePoint {
	points := make([]RestorePoint, 0)
	path, backups := BackupDirectory()
	for _, p := range backups {
		if !p.IsDir() {
			continue
		}
		n := p.Name()
		subPath := filepath.Join(path, n)
		i, err := p.Info()
		if err != nil {
			err = fmt.Errorf("cannot get directory info of %q: %w", subPath, err)
			panic(err)
		}
		d := i.ModTime()
		files := make([]*os.File, 0)
		saves, err := os.ReadDir(subPath)
		if err != nil {
			err = fmt.Errorf("cannot read %s backup directory: %w", n, err)
			panic(err)
		}
		for _, file := range saves {
			filePath := filepath.Join(subPath, file.Name())
			f, openErr := os.Open(filePath)
			if openErr != nil {
				err = fmt.Errorf("cannot open file %q: %w", filePath, err)
				panic(err)
			}
			files = append(files, f)
		}
		point := RestorePoint{
			Name:  n,
			Date:  d,
			files: files,
		}
		points = append(points, point)
	}
	return points
}

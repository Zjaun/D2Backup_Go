package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	//subpath = `Saved Games\Diablo II`
	ext = `.d2s`
)

type Profile struct {
	Name string
}

func (p *Profile) Files() []*os.File {
	dir, saves := SavedDirectory()
	files := make([]*os.File, 0)
	for _, e := range saves {
		if e.IsDir() || !strings.HasPrefix(e.Name(), p.Name) {
			continue
		}
		n := filepath.Join(dir, e.Name())
		f, err := os.Open(n)
		if err != nil {
			err = fmt.Errorf("error opening file %s: %w", e.Name(), err)
			panic(err)
		}
		files = append(files, f)
	}
	return files
}

func (p *Profile) Backup(overwrite bool) {
	backupPath, dir := BackupDirectory()
	var destPath string
	if overwrite {
		// get the only directory whose name is the profile name
		for _, subDir := range dir {
			i, err := subDir.Info()
			if err != nil {
				err = fmt.Errorf("failed to get info of directory %q: %w", subDir.Name(), err)
				panic(err)
			}
			if i.IsDir() && subDir.Name() == p.Name {
				destPath = filepath.Join(backupPath, subDir.Name())
				break
			}
		}
		if destPath == "" {
			// attempt to overwrite but no existing folder
			destPath = filepath.Join(backupPath, p.Name)
			if err := os.MkdirAll(destPath, 0755); err != nil {
				err = fmt.Errorf("failed to create backup directory %q: %w", destPath, err)
				panic(err)
			}
		}
	} else {
		if len(dir) == 0 {
			// no files or directories under the backup directory
			// create a new directory for profile
			destPath = filepath.Join(backupPath, p.Name)
			if err := os.MkdirAll(destPath, 0755); err != nil {
				err = fmt.Errorf("failed to create backup directory %q: %w", destPath, err)
				panic(err)
			}
		} else {
			// count directories whose name starts with the profile name
			dirs := 0
			for _, subDir := range dir {
				i, err := subDir.Info()
				if err != nil {
					err = fmt.Errorf("failed to get info of directory %q: %w", subDir.Name(), err)
					panic(err)
				}
				if i.IsDir() && strings.HasPrefix(subDir.Name(), p.Name) {
					dirs++
				}
			}
			if dirs == 0 {
				// no directories under the backup directory that starts with the profile name
				// create a new directory
				destPath = filepath.Join(backupPath, p.Name)
				if err := os.MkdirAll(destPath, 0755); err != nil {
					err = fmt.Errorf("failed to create backup directory %q: %w", destPath, err)
					panic(err)
				}
			} else {
				// create a new directory whose name is the profile name appended by the number of restore points present
				destPath = filepath.Join(backupPath, fmt.Sprintf("%s - %d", p.Name, dirs))
				if err := os.MkdirAll(destPath, 0755); err != nil {
					err = fmt.Errorf("failed to create backup directory %q: %w", destPath, err)
					panic(err)
				}
			}
		}
	}
	// transfer all files to the determined destination
	TransferFiles(destPath, p.Files())
}

func LoadProfiles() []Profile {
	profiles := make([]Profile, 0)
	_, saves := SavedDirectory()
	for _, d := range saves {
		n := d.Name()
		if !strings.HasSuffix(n, ext) {
			continue
		}
		n = strings.Split(d.Name(), ".")[0]
		profile := Profile{
			Name: n,
		}
		if slices.Contains(profiles, profile) {
			continue
		}
		profiles = append(profiles, profile)
	}
	return profiles
}

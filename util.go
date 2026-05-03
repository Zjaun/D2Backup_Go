package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

var (
	previous   []string
	terminated = true
)

func ClearBuffer() {
	previous = previous[:0]
}

func Reset() {
	cmd := exec.Command("cmd", "/c", "cls")
	cmd.Stdout = os.Stdout
	cmd.Run()
	for _, line := range previous {
		fmt.Println(line)
	}
}

func Sentinel(prompt string, keys []string) string {
	var in string
	for {
		fmt.Print(prompt)
		fmt.Scanln(&in)
		in = strings.ToLower(in)
		if keys == nil || len(keys) == 0 || slices.Contains(keys, in) {
			break
		}
		fmt.Printf("Your input is not valid. Please pick one of the following: %v\n", keys)
		fmt.Println("Press enter to continue...")
		fmt.Scanln(&in)
		Reset()
	}
	return in
}

func Println(message string) {
	if !terminated {
		lastIndex := len(previous) - 1
		last := previous[lastIndex]
		previous[lastIndex] = fmt.Sprintf("%s%s", last, message)
	} else {
		previous = append(previous, message)
	}
	fmt.Println(message)
	terminated = true
}

func Print(message string) {
	if terminated {
		previous = append(previous, message)
	} else {
		lastIndex := len(previous) - 1
		last := previous[lastIndex]
		previous[lastIndex] = fmt.Sprintf("%s%s", last, message)
	}
	fmt.Print(message)
	terminated = false
}

func SavedDirectory() (string, []os.DirEntry) {
	p, err := os.UserHomeDir()
	if err != nil {
		err = fmt.Errorf("cannot get home directory: %w", err)
		panic(err)
	}
	p = filepath.Join(p, subpath)
	i, err := os.Stat(p)
	if err != nil {
		err = fmt.Errorf("cannot get Diablo II saves directory: %w", err)
		panic(err)
	} else if !i.IsDir() {
		err = fmt.Errorf("path to Diablo II saves exists but is not a directory: %q", p)
		panic(err)
	}
	saves, err := os.ReadDir(p)
	if err != nil {
		err = fmt.Errorf("cannot read Diablo II saves directory: %w", err)
		panic(err)
	}
	return p, saves
}

func BackupDirectory() (string, []os.DirEntry) {
	b, err := os.UserCacheDir()
	if err != nil {
		err = fmt.Errorf("cannot get cache dir directory: %w", err)
		panic(err)
	}
	b = filepath.Join(b, backupDir)
	i, err := os.Stat(b)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if mkErr := os.MkdirAll(b, 0755); mkErr != nil {
				mkErr = fmt.Errorf("failed to create backup directory %w", mkErr)
				panic(mkErr)
			}
		} else {
			err = fmt.Errorf("cannot get Diablo II backup directory: %w", err)
			panic(err)
		}
	} else if !i.IsDir() {
		err = fmt.Errorf("path to Diablo II backup directory exists but is not a directory: %q", b)
		panic(err)
	}
	saves, err := os.ReadDir(b)
	if err != nil {
		err = fmt.Errorf("cannot read Diablo II backup directory: %w", err)
		panic(err)
	}
	return b, saves
}

func TransferFiles(dstPath string, files []*os.File) {
	for _, file := range files {
		dst := filepath.Join(dstPath, filepath.Base(file.Name()))
		dstFile, err := os.Create(dst)
		if err != nil {
			err = fmt.Errorf("failed to create file %q: %w", file.Name(), err)
			panic(err)
		}
		_, err = io.Copy(dstFile, file)
		if err != nil {
			err = fmt.Errorf("failed to copy file %q: %w", file.Name(), err)
			panic(err)
		}
		err = dstFile.Sync()
		if err != nil {
			err = fmt.Errorf("failed to copy file %q: %w", file.Name(), err)
			panic(err)
		}
		err = file.Close()
		if err != nil {
			err = fmt.Errorf("failed to close file %q: %w", file.Name(), err)
			panic(err)
		}
		err = dstFile.Close()
		if err != nil {
			err = fmt.Errorf("failed to close file %q: %w", file.Name(), err)
			panic(err)
		}
	}
}

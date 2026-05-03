package main

import (
	"fmt"
	"os"
	"strconv"
)

func Menu() {
	ClearBuffer()
	Reset()
	Println("Diablo II/Diablo II Remastered Backup Utility\n")
	Println("Options:")
	Println("[1] Backup")
	Println("[2] Restore")
	Println("[3] Exit\n")
	choices := []string{"1", "2", "3"}
	in := Sentinel("Choose an option: ", choices)
	if in == "3" {
		os.Exit(0)
	}
	if in == "1" {
		Backup()
	} else {
		Restore()
	}
}

func Backup() {
	profiles := LoadProfiles()
	if len(profiles) == 0 {
		fmt.Println("No profiles found")
		Sentinel("Press any key to continue...", nil)
		Menu()
		return
	}
	for {
		profiles = LoadProfiles()
		ClearBuffer()
		Reset()
		Println("Backup a Profile\n")
		Println("Options:")
		choices := make([]string, 0, len(profiles))
		for i, p := range profiles {
			num := i + 1
			m := fmt.Sprintf("[%d] %s", num, p.Name)
			choices = append(choices, strconv.Itoa(num))
			Println(m)
		}
		r := fmt.Sprintf("[%d] Return to main menu\n", len(choices)+1)
		Println(r)
		choices = append(choices, strconv.Itoa(len(choices)+1))
		prompt := "Choose an option: "
		in := Sentinel(prompt, choices)
		if in == choices[len(choices)-1] {
			Menu()
			return
		}
		i, _ := strconv.Atoi(in)
		prof := profiles[i-1]
		_, dir := BackupDirectory()
		// before deciding when to overwrite, check if a directory with the same profile name exists
		previous = append(previous, fmt.Sprintf("%s%s", prompt, in))
		overwrite := false
		for _, subDir := range dir {
			info, err := subDir.Info()
			if err != nil {
				err = fmt.Errorf("failed to get info of directory %q: %w", subDir.Name(), err)
				panic(err)
			}
			if info.IsDir() && subDir.Name() == prof.Name {
				overwrite = true
				break
			}
		}
		if overwrite {
			in = Sentinel("Do you want to overwrite the existing backup files? [Y/N]: ", []string{"y", "n"})
			prof.Backup(in == "y")
		} else {
			prof.Backup(false)
		}
		fmt.Printf("Successfully backed up the save files of %s.\n", prof.Name)
		Sentinel("Press any key to continue...", nil)
	}
}

func Restore() {
	points := RestorePoints()
	if len(points) == 0 {
		fmt.Println("No Backups / Restore Points found.")
		Sentinel("Press any key to continue...", nil)
		Menu()
		return
	}
	for {
		points = RestorePoints()
		ClearBuffer()
		Reset()
		Println("Restore a Name\n")
		Println("Options:\n")
		t := NewTable()
		idCol := make([]string, 0)
		nameCol := make([]string, 0)
		dateCol := make([]string, 0)
		choices := make([]string, 0)
		idCol = append(idCol, "ID", "")
		nameCol = append(nameCol, "Name", "")
		dateCol = append(dateCol, "Backup Date", "")
		for i, p := range points {
			id := strconv.Itoa(i + 1)
			idCol = append(idCol, id)
			choices = append(choices, id)
			nameCol = append(nameCol, p.Name)
			dateCol = append(dateCol, p.Date.Format("Jan 1 2006 3:04:05 PM"))
		}
		t.AddColumn(idCol)
		t.AddColumn(nameCol)
		t.AddColumn(dateCol)
		t.DisplayTable()
		ret := fmt.Sprintf("\n[%d] Return to main menu\n", len(choices)+1)
		Println(ret)
		choices = append(choices, strconv.Itoa(len(choices)+1))
		prompt := "Choose an ID: "
		in := Sentinel(prompt, choices)
		if in == choices[len(choices)-1] {
			Menu()
		} else {
			i, _ := strconv.Atoi(in)
			point := points[i-1] // 1-based indexing
			point.Restore()
			fmt.Printf("Successfully restored the save files of %s restore point.\n", point.Name)
			Sentinel("Press any key to continue...", nil)
		}
	}
}

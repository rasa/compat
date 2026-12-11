// SPDX-FileCopyrightText: Copyright © 2025 Ross Smith II <ross@smithii.com>
// SPDX-License-Identifier: MIT

// demo is a sample application that runs functions provided by this library.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/rasa/compat"
)

const (
	mode = os.FileMode(0o654) // Something other than the default.
	name = "hello.txt"
)

func main() {
	writeFile()

	fi, err := compat.Stat(name)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(fi.String())

	samePartition()
	samePartitionl()
	samePartitions()
	sameFile()
	sameFilel()
	sameFiles()
	writeFile()

	// _ = os.Remove(name)
}

func samePartition() {
	writeFile()

	fi1, err := compat.Stat(name)
	if err != nil {
		log.Fatal(err)
	}

	fi2, err := compat.Stat(name)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("SamePartition(): %v\n", compat.SamePartition(fi1, fi2))
}

func samePartitionl() {
	if !compat.SupportsLinks() {
		return
	}

	writeFile()

	link := "link" + filepath.Ext(name)

	err := compat.Link(name, link)
	if err != nil {
		log.Fatal(err) //nolint:gocritic
	}

	defer os.Remove(link)

	fi1, err := compat.Lstat(link)
	if err != nil {
		log.Fatal(err) //nolint:gocritic
	}

	fi2, err := compat.Lstat(link)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("SamePartition() (link): %v\n", compat.SamePartition(fi1, fi2))
}

func samePartitions() {
	writeFile()

	same, _ := compat.SamePartitions(name, name)
	fmt.Printf("SamePartitions(): %v\n", same)
}

func sameFile() {
	writeFile()

	fi1, err := compat.Stat(name)
	if err != nil {
		log.Fatal(err)
	}

	fi2, err := compat.Stat(name)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("SameFile(): %v\n", compat.SameFile(fi1, fi2))
}

func sameFilel() {
	if !compat.SupportsLinks() {
		return
	}

	writeFile()
	link := "link" + filepath.Ext(name)

	err := compat.Link(name, link)
	if err != nil {
		log.Fatal(err)
	}

	defer os.Remove(link)

	fi1, err := compat.Lstat(link)
	if err != nil {
		log.Fatal(err) //nolint:gocritic
	}

	fi2, err := compat.Lstat(link)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("SameFile() (link): %v\n", compat.SameFile(fi1, fi2))
}

func sameFiles() {
	exe, _ := os.Executable()

	same, _ := compat.SameFiles(exe, exe)
	fmt.Printf("SameFiles(): %v\n", same)
}

func writeFile() {
	err := compat.WriteFile(name, []byte("Hello World"), mode)
	if err != nil {
		log.Fatal(err)
	}
}

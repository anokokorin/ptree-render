package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Process is one record from the Linux proc filesystem.
type Process struct {
	PID  int
	PPID int
	Name string
}

// ReadProcesses scans procRoot for numeric PID directories and returns the
// records it can parse. Unreadable or malformed entries are skipped.
func ReadProcesses(procRoot string) ([]Process, error) {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", procRoot, err)
	}
	procs := make([]Process, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		proc, ok, err := readProcess(filepath.Join(procRoot, entry.Name(), "stat"))
		if err != nil || !ok {
			continue
		}
		procs = append(procs, proc)
	}
	return procs, nil
}

func readProcess(path string) (Process, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return Process{}, false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return Process{}, false, scanner.Err()
	}
	return parseStatLine(scanner.Text())
}

// parseStatLine parses the fields needed from /proc/<pid>/stat. The comm field
// is enclosed in parentheses and may itself contain spaces or parentheses.
func parseStatLine(line string) (Process, bool, error) {
	open := strings.IndexByte(line, '(')
	close := strings.LastIndexByte(line, ')')
	if open < 0 || close <= open {
		return Process{}, false, fmt.Errorf("malformed stat line")
	}

	pid, err := strconv.Atoi(strings.TrimSpace(line[:open]))
	if err != nil {
		return Process{}, false, err
	}
	name := line[open+1 : close]
	fields := strings.Fields(line[close+1:])
	if len(fields) < 2 {
		return Process{}, false, fmt.Errorf("missing parent pid")
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil {
		return Process{}, false, err
	}
	return Process{PID: pid, PPID: ppid, Name: name}, true, nil
}

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func sampleProcesses() []Process {
	return []Process{
		{PID: 1, PPID: 0, Name: "init"},
		{PID: 20, PPID: 1, Name: "worker"},
		{PID: 10, PPID: 1, Name: "node"},
		{PID: 11, PPID: 10, Name: "child"},
	}
}

func TestBuildTreeOrdersChildrenByPID(t *testing.T) {
	root, err := BuildTree(sampleProcesses(), 1)
	if err != nil {
		t.Fatalf("BuildTree: %v", err)
	}
	if len(root.Children) != 2 {
		t.Fatalf("children = %d, want 2", len(root.Children))
	}
	if root.Children[0].PID != 10 || root.Children[1].PID != 20 {
		t.Fatalf("children order = %d,%d", root.Children[0].PID, root.Children[1].PID)
	}
	if len(root.Children[0].Children) != 1 || root.Children[0].Children[0].PID != 11 {
		t.Fatalf("grandchild missing")
	}
}

func TestRenderLinesDepthLimit(t *testing.T) {
	root, err := BuildTree(sampleProcesses(), 1)
	if err != nil {
		t.Fatalf("BuildTree: %v", err)
	}
	got := RenderLines(root, "", 1)
	want := []string{"1 init", "  10 node", "  20 worker"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RenderLines = %#v, want %#v", got, want)
	}
}

func TestRenderLinesFilterKeepsAncestors(t *testing.T) {
	root, err := BuildTree(sampleProcesses(), 1)
	if err != nil {
		t.Fatalf("BuildTree: %v", err)
	}
	got := RenderLines(root, "CHILD", 3)
	want := []string{"1 init", "  10 node", "    11 child"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RenderLines = %#v, want %#v", got, want)
	}
}

func TestRenderLinesNoMatch(t *testing.T) {
	root, err := BuildTree(sampleProcesses(), 1)
	if err != nil {
		t.Fatalf("BuildTree: %v", err)
	}
	if got := RenderLines(root, "sqlite", 3); len(got) != 0 {
		t.Fatalf("RenderLines = %#v, want empty", got)
	}
}

func TestParseStatLineWithSpaces(t *testing.T) {
	line := "42 (sqlite backup) S 7 42 42 0 -1 4194304"
	proc, ok, err := parseStatLine(line)
	if err != nil || !ok {
		t.Fatalf("parseStatLine: ok=%v err=%v", ok, err)
	}
	if proc.PID != 42 || proc.PPID != 7 || proc.Name != "sqlite backup" {
		t.Fatalf("process = %#v", proc)
	}
}

func TestReadProcessesScansStatFiles(t *testing.T) {
	root := t.TempDir()
	writeStat := func(pid, content string) {
		dir := filepath.Join(root, pid)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeStat("10", "10 (alpha) S 1 10 10 0 -1")
	writeStat("11", "11 (beta) S 10 11 11 0 -1")
	if err := os.Mkdir(filepath.Join(root, "self"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := ReadProcesses(root)
	if err != nil {
		t.Fatalf("ReadProcesses: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("processes = %d, want 2", len(got))
	}
}

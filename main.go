package main

// modules
import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var ignoredDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	".cache":       true,
	".venv":        true,
	"bin":          true,
	".vscode":      true,
	"build":        true,
	"target":       true,
}

type FoundLine struct {
	Line       string
	Path       string
	LineNumber int
}

func highlightKeyword(line string, keyword string) string {
	highlight := "\033[31m"
	reset := "\033[0m"

	parts := strings.Split(line, keyword)

	var b strings.Builder
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		b.WriteString(highlight)
		b.WriteString(keyword)
		b.WriteString(reset)
		b.WriteString(p)
	}

	return b.String()
}

func (f FoundLine) String() string {
	return fmt.Sprintf("%s:%d: %s", f.Path, f.LineNumber, f.Line)
}

func main() {
	keyword := os.Args[1]
	var relativePath string

	if len(os.Args) > 2 {
		relativePath = os.Args[2]
	} else {
		relativePath = "./"
	}

	// create channels
	jobs := make(chan string, 100)
	results := make(chan FoundLine, 100)

	var wg sync.WaitGroup

	// create workers
	for range runtime.NumCPU() {
		wg.Add(1)
		go worker(jobs, results, keyword, &wg)
	}

	// cleanup results channel after all workers finish
	go func() {
		wg.Wait()
		close(results)
	}()

	err := filepath.WalkDir(relativePath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && ignoredDirs[d.Name()] {
			return filepath.SkipDir
		}

		if d.IsDir() {
			return nil
		}

		// send path to jobs channel for workers to scan
		jobs <- path

		return nil
	})

	close(jobs)

	if err != nil {
		fmt.Println("error traversing directory")
	}

	for r := range results {
		fmt.Println(r)
	}
}

func worker(jobs <-chan string, results chan<- FoundLine, keyword string, wg *sync.WaitGroup) {
	defer wg.Done()

	for path := range jobs {
		foundLines := scanFile(path, keyword)

		for _, line := range foundLines {
			line.Line = highlightKeyword(line.Line, keyword)
			results <- line
		}
	}
}

func scanFile(path string, keyword string) []FoundLine {
	file, err := os.Open(path)
	if err != nil {
		return []FoundLine{}
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	lineNumber := 0
	var results []FoundLine

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		if strings.Contains(line, keyword) {
			var foundLine FoundLine
			foundLine.Line = line
			foundLine.Path = path
			foundLine.LineNumber = lineNumber
			results = append(results, foundLine)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("scan error: ", err)
	}

	return results
}

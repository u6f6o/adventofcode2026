package aoc

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	Year      = 2026
	inputDir  = "inputs"
	userAgent = "github.com/u6f6o/adventofcode2026"
)

// Input returns the puzzle input for the given day. It is downloaded once using the
// AOC_SESSION cookie (environment or .env) and cached under inputs/ afterwards.
func Input(day int) (string, error) {
	path := filepath.Join(inputDir, fmt.Sprintf("day%02d.txt", day))
	if b, err := os.ReadFile(path); err == nil {
		return strings.TrimRight(string(b), "\n"), nil
	}

	b, err := download(day)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(inputDir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\n"), nil
}

func download(day int) ([]byte, error) {
	session, err := sessionCookie()
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", Year, day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.AddCookie(&http.Cookie{Name: "session", Value: session})

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: %s: %s", url, resp.Status, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func sessionCookie() (string, error) {
	if s := os.Getenv("AOC_SESSION"); s != "" {
		return s, nil
	}
	f, err := os.Open(".env")
	if err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if v, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "AOC_SESSION="); ok {
				return strings.Trim(v, `"'`), nil
			}
		}
	}
	return "", errors.New("AOC_SESSION not set: put the session cookie of adventofcode.com into .env as AOC_SESSION=...")
}

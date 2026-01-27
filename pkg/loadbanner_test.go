package pkg

import (
    "os"
    "strings"
    "testing"
)

func TestLoadBanner(t *testing.T) {
    // Create a dummy banner file with enough lines for ASCII 32-126
    // Each character needs 9 lines. (126 - 32 + 1) * 9 = 855 lines.
    content := strings.Repeat("line\n", 855)
    tmpFile := "test_banner.txt"

    err := os.WriteFile(tmpFile, []byte(content), 0644)
    if err != nil {
        t.Fatalf("Could not create temp file: %v", err)
    }
    
    // Ensure the file is deleted after the test finishes
    defer os.Remove(tmpFile)

    //Run the function
    bannerMap := LoadBanner(tmpFile)

    //Assertions
    if bannerMap == nil {
        t.Fatal("Expected bannerMap to be non-nil, but got nil")
    }

    // Check if a specific character (e.g., Space ' ') exists
    lines, exists := bannerMap[' ']
    if !exists {
        t.Errorf("Expected rune 32 (space) to exist in map")
    }

    // Check if it captured exactly 8 lines of art
    if len(lines) != 8 {
        t.Errorf("Expected 8 lines for character, got %d", len(lines))
    }
}

func TestLoadBanner_FileNotFound(t *testing.T) {
    // Test how the function handles a missing file
    bannerMap := LoadBanner("non_existent_file.txt")

    if bannerMap != nil {
        t.Errorf("Expected nil return for non-existent file, got %v", bannerMap)
    }
}
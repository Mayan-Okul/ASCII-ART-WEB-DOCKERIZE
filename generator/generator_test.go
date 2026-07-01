package generator

import (
	"os"
	"strings"
	"testing"
)

// TestMain moves the working directory up to the project root before running
// any tests, since Generate() reads banner files using a path relative to
// the repo root (banners/<name>.txt), not relative to this package folder.
func TestMain(m *testing.M) {
	if err := os.Chdir(".."); err != nil {
		panic("failed to chdir to project root: " + err.Error())
	}
	os.Exit(m.Run())
}

func TestGenerate_EmptyInput(t *testing.T) {
	result, err := Generate("", "standard")
	if err != nil {
		t.Fatalf("expected no error for empty input, got: %v", err)
	}
	if !strings.Contains(result, "forgot to type") {
		t.Errorf("expected friendly empty-input message, got: %q", result)
	}
}

func TestGenerate_EmptyInput_IgnoresInvalidBanner(t *testing.T) {
	// Empty input should short-circuit before the banner is even loaded,
	// so an invalid banner name should NOT cause an error here.
	result, err := Generate("", "does-not-exist")
	if err != nil {
		t.Fatalf("expected no error, empty input should short-circuit before banner lookup, got: %v", err)
	}
	if result == "" {
		t.Errorf("expected a friendly message, got empty string")
	}
}

func TestGenerate_ValidBanners(t *testing.T) {
	banners := []string{"standard", "shadow", "thinkertoy"}

	for _, banner := range banners {
		t.Run(banner, func(t *testing.T) {
			result, err := Generate("hi", banner)
			if err != nil {
				t.Fatalf("Generate(%q, %q) returned unexpected error: %v", "hi", banner, err)
			}
			if strings.TrimSpace(result) == "" {
				t.Errorf("Generate(%q, %q) returned empty output", "hi", banner)
			}
		})
	}
}

func TestGenerate_InvalidBannerName(t *testing.T) {
	result, err := Generate("hello", "not-a-real-banner")
	if err == nil {
		t.Fatalf("expected an error for a non-existent banner file, got nil")
	}
	if result != "" {
		t.Errorf("expected empty result on error, got: %q", result)
	}
}

func TestGenerate_MultilineInput(t *testing.T) {
	// Two lines separated by \r\n, as the frontend textarea sends them.
	input := "hi\r\nbye"
	result, err := Generate(input, "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Each line of input produces 8 rows of ASCII art output.
	// Two input lines -> expect at least 16 newline-terminated rows.
	lineCount := strings.Count(result, "\n")
	if lineCount < 16 {
		t.Errorf("expected at least 16 output lines for 2 input lines, got %d", lineCount)
	}
}

func TestGenerate_BlankLineWithinInput(t *testing.T) {
	// A blank line between two lines of text should produce a single
	// newline in the output rather than crashing or being skipped silently.
	input := "hi\r\n\r\nbye"
	result, err := Generate(input, "standard")
	if err != nil {
		t.Fatalf("unexpected error on input with blank line: %v", err)
	}
	if strings.TrimSpace(result) == "" {
		t.Errorf("expected non-empty result for input with blank line")
	}
}

func TestGenerate_SingleCharacter(t *testing.T) {
	result, err := Generate("A", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// A single character across 8 rows should yield exactly 8 lines.
	lineCount := strings.Count(result, "\n")
	if lineCount != 8 {
		t.Errorf("expected exactly 8 lines for a single character, got %d", lineCount)
	}
}
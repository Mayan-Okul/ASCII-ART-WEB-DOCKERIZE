package generator

import (
	"os"
	"strings"
)

func Generate(input, bannerName string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "Oops buddie you forgot to type bwoyy! 🤦", nil
	}

	bannerPath := "banners/" + bannerName + ".txt"
	banner, err := loadBanner(bannerPath)
	if err != nil {
		return "", err
	}

	lines := strings.Split(input, "\r\n")
	result := ""

	for _, line := range lines {
		if line == "" {
			result += "\n"
			continue
		}

		for row := 0; row < 8; row++ {
			for _, ch := range line {
				charIndex := int(ch-32) * 9
				result += banner[charIndex+row+1]
			}
			result += "\n"
		}
	}

	return result, nil
}

func loadBanner(filename string) ([]string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	cleaned := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := strings.Split(cleaned, "\n")
	return lines, nil
}
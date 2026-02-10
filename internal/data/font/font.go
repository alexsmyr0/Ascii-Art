package font

import (
	"ascii-art/internal/util"
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

var (
	cache *Cache
	once  sync.Once
	//go:embed standard.txt
	defaultFontData []byte
	// Additional fonts to load.
	fontNames = []string{"thinkertoy", "shadow"}
)

var fontURLs = map[string]string{
	"thinkertoy": "https://raw.githubusercontent.com/01-edu/public/master/subjects/ascii-art/thinkertoy.txt",
	"shadow":     "https://raw.githubusercontent.com/01-edu/public/master/subjects/ascii-art/shadow.txt",
}

// Cache holds font data mapped by font name along with reverse lookup mappings.
type Cache struct {
	fontData    map[string]map[rune][]string
	reverseData map[string]map[string]rune
}

func LoadFonts() *Cache {
	once.Do(func() {
		cache = &Cache{
			fontData:    make(map[string]map[rune][]string),
			reverseData: make(map[string]map[string]rune),
		}

		// Process the embedded font as the "standard" font.
		data, err := processRawFont(defaultFontData)
		if err != nil {
			util.AssertError(fmt.Errorf("failed to process embedded font: %w", err))
			return
		}
		cache.fontData["standard"] = data

		// Load additional fonts.
		for _, fontName := range fontNames {
			data, err := loadFontData(fontName)
			if err != nil {
				log.Printf("failed to load font data for %s: %v", fontName, err)
				// Skip adding this font.
				continue
			}
			cache.fontData[fontName] = data
		}

		// Build reverse mapping for all fonts.
		// For each font, join each letter's ASCII art into a single string key.
		for fontName, font := range cache.fontData {
			reverse := make(map[string]rune)
			for r, art := range font {
				key := strings.Join(art, "\n")
				reverse[key] = r
			}
			cache.reverseData[fontName] = reverse
		}
	})
	return cache
}

// mapColor returns the proper start/end color strings based on the app mode.
func mapColor(color string) (string, string) {
	cfg, _ := util.LoadConfig()
	if cfg.AppMode == util.ModeRemote {
		switch color {
		case "red":
			return "<pre style=\"display: inline; color: red;\">", "</pre>"
		case "green":
			return "<pre style=\"display: inline; color: green;\">", "</pre>"
		case "blue":
			return "<pre style=\"display: inline; color: blue;\">", "</pre>"
		case "yellow":
			return "<pre style=\"display: inline; color: yellow;\">", "</pre>"
		case "orange":
			return "<pre style=\"display: inline; color: orange;\">", "</pre>"
		default:
			return "", ""
		}
	} else if cfg.AppMode == util.ModeLocal {
		switch color {
		case "red":
			return "\x1b[31m", "\x1b[0m"
		case "green":
			return "\x1b[32m", "\x1b[0m"
		case "blue":
			return "\x1b[34m", "\x1b[0m"
		case "yellow":
			return "\x1b[93m", "\x1b[0m"
		case "orange":
			return "\x1b[38;5;208m", "\x1b[0m"
		case "purple":
			return "\x1b[35m", "\x1b[0m"
		case "white":
			return "\x1b[97m", "\x1b[0m"
		case "black":
			return "\x1b[30m", "\x1b[0m"
		default:
			return "", ""
		}
	}
	return "", ""
}

// GetLetter returns the ASCII art for a given letter and applies a color if specified.
func (c *Cache) GetLetter(fontName string, ch rune, color string) ([]string, error) {
	font, exists := c.fontData[fontName]
	if !exists {
		return nil, fmt.Errorf("font '%s' not found", fontName)
	}
	letter, ok := font[ch]
	if !ok {
		return nil, fmt.Errorf("letter '%c' not found in font '%s'", ch, fontName)
	}
	letterCopy := make([]string, len(letter))
	copy(letterCopy, letter)
	if color != "" {
		startColor, endColor := mapColor(color)
		for i := range letter {
			letterCopy[i] = startColor + letter[i] + endColor
		}
	}
	return letterCopy, nil
}

// loadFontData tries to load font data from a local file. If that fails, it fetches from remote.
func loadFontData(fontName string) (map[rune][]string, error) {
	data, err := os.ReadFile(fontName)
	if err != nil {
		// Attempt remote fetch if local file is missing.
		if url, ok := fontURLs[fontName]; ok {
			util.LogString("Local file for font '%s' not found. Fetching from remote URL: %s", fontName, url)
			data, err = fetchFontFromURL(url)
			if err != nil {
				return nil, fmt.Errorf("error fetching font data for %s from remote: %w", fontName, err)
			}
		} else {
			return nil, fmt.Errorf("error reading font data %s: %w", fontName, err)
		}
	}
	return processRawFont(data)
}

// fetchFontFromURL retrieves the font data from the given URL.
func fetchFontFromURL(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received error response: %d", resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// processRawFont splits the raw font data into lines, trims any trailing empty line,
// Constructs a map of runes <-> ASCII art representation.
func processRawFont(data []byte) (map[rune][]string, error) {

	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	// Split data into lines.
	lines := bytes.Split(data, []byte{'\n'})
	// Remove trailing empty line, if any.
	if len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	const charHeight = 9
	if len(lines)%charHeight != 0 {
		return nil, fmt.Errorf("font data malformed: total lines %d is not a multiple of %d", len(lines), charHeight)
	}
	numChars := len(lines) / charHeight
	fontMap := make(map[rune][]string)
	for i := 0; i < numChars; i++ {
		startIdx := i * charHeight
		charLines := make([]string, charHeight)
		for j := 0; j < charHeight; j++ {
			charLines[j] = string(lines[startIdx+j])
		}
		// Map the character based on its position (starting at ' ').
		char := rune(' ' + i)
		fontMap[char] = charLines
	}
	return fontMap, nil
}

package render

import (
	"ascii-art/internal/data/font"
	"ascii-art/internal/data/model"
	"ascii-art/internal/repository"
	"ascii-art/internal/util"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	startMarker = "%start%"
	endMarker   = "%end%"
)

type Display interface {
	Render(storage repository.Storage)
}

type TeletypeDisplay struct {
	out   io.Writer
	width int
	space string
}

func NewTeletypeDisplay(space string, width uint, out io.Writer) *TeletypeDisplay {
	return &TeletypeDisplay{
		out:   out,
		width: int(width),
		space: space,
	}
}

func (d *TeletypeDisplay) Render(storage repository.Storage) {
	if rev, err := storage.GetEntry(model.Reverse); err == nil && rev != nil {
		d.reverse(rev.Value.(string))
		return
	}

	if output, err := storage.GetEntry(model.Output); err == nil {
		if fileName, ok := output.Value.(string); ok {
			file, err := os.Create(fileName)
			if err != nil {
				util.AssertError(err)
			}
			d.out = file
		}
	}

	colorVal := ""
	colorTarget := ""
	if colorEntry, err := storage.GetEntry(model.Color); err == nil && colorEntry != nil {
		if t, ok := colorEntry.Value.([2]string); ok {
			colorVal = t[0]
			colorTarget = t[1]
		}
	}

	fontName := "standard"
	if fontEntry, err := storage.GetEntry(model.Font); err == nil && fontEntry != nil {
		fontName = fontEntry.Value.(string)
	}

	var text string
	if textEntry, err := storage.GetEntry(model.Text); err == nil && textEntry != nil {
		text = textEntry.Value.(string)
	} else if colorTarget != "" {
		text = colorTarget
	} else {
		util.AssertError(fmt.Errorf("no text provided"))
		return
	}

	alignSetting := "LEFT"
	if alignEntry, err := storage.GetEntry(model.Align); err == nil && alignEntry != nil {
		alignSetting = alignEntry.Value.(string)
	}

	lines := strings.Split(text, "\\n")
	art := d.processLines(lines, fontName, colorVal, colorTarget)
	art = d.processSpacing(art, alignSetting)
	d.printArt(art)
}

// processLines converts each text line into its 9-line ASCII representation.
func (d *TeletypeDisplay) processLines(lines []string, fontName, colorVal, colorTarget string) [][]string {
	const charHeight = 8
	var art [][]string
	for _, line := range lines {
		if line == "" {
			art = append(art, []string{""})
			continue
		}
		var subend int
		substart := util.GetIndexOfExistingSubstring(line, colorTarget)
		if substart != -1 {
			subend = substart + len(colorTarget) - 1
		} else {
			subend = -1
		}
		asciiRows := make([]string, charHeight)
		for i, ch := range line {
			col := ""
			if colorTarget == "" || i >= substart && i <= subend {
				col = colorVal
			}
			letterArt, err := font.LoadFonts().GetLetter(fontName, ch, col)
			if err != nil {
				util.AssertError(fmt.Errorf("error rendering '%c': %w", ch, err))
				continue
			}
			for j := 0; j < charHeight; j++ {
				if i == 0 {
					asciiRows[j] += startMarker + letterArt[j+1]
				} else {
					asciiRows[j] += letterArt[j+1]
				}

				if i == len(line)-1 {
					asciiRows[j] += endMarker
				}
			}
		}
		art = append(art, asciiRows)
	}
	return art
}

// processSpacing applies alignment settings. In remote mode, we ignore per‑line length
// and simply do a naive offset for center or right. In local mode, we do exact offsets.
func (d *TeletypeDisplay) processSpacing(art [][]string, align string) [][]string {
	cfg, _ := util.LoadConfig()
	if cfg.AppMode == util.ModeRemote {
		// For web mode, we do not calculate line length; just use a fixed offset.
		for i, rows := range art {
			for j, row := range rows {
				clean := strings.ReplaceAll(row, startMarker, "")
				clean = strings.ReplaceAll(clean, endMarker, "")
				offset := 0
				switch strings.ToLower(align) {
				case "center":
					offset = d.width / 2
				case "right":
					offset = d.width
				}
				if offset < 0 {
					offset = 0
				}
				pad := d.GetSpacesN(offset)
				art[i][j] = pad + clean
			}
		}
	} else {
		// For terminal mode, we do a more precise alignment.
		for i := range art {
			maxLen := 0
			for _, row := range art[i] {
				rowNoMarkers := strings.ReplaceAll(row, startMarker, "")
				rowNoMarkers = strings.ReplaceAll(rowNoMarkers, endMarker, "")
				if len(rowNoMarkers) > maxLen {
					maxLen = len(rowNoMarkers)
				}
			}
			offset := 0
			switch strings.ToLower(align) {
			case "center":
				offset = (d.width - maxLen) / 2
			case "right":
				offset = d.width - maxLen
			}
			sp := d.GetSpacesN(offset)
			for j := range art[i] {
				art[i][j] = strings.ReplaceAll(art[i][j], startMarker, sp)
				art[i][j] = strings.ReplaceAll(art[i][j], endMarker, sp)
			}
		}
	}
	return art
}

// GetSpacesN returns a string of count spaces.
func (d *TeletypeDisplay) GetSpacesN(count int) string {
	if count < 0 {
		count = 0
	}
	return strings.Repeat(d.space, count)
}

// printArt writes the ASCII lines to the output
func (d *TeletypeDisplay) printArt(art [][]string) {
	for _, asciiRows := range art {
		for _, row := range asciiRows {
			_, _ = fmt.Fprintln(d.out, row)
		}
	}
}

func (d *TeletypeDisplay) reverse(file string) {
	_, _ = fmt.Fprintln(d.out)
}

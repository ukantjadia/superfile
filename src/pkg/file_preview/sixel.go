package filepreview

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Sixel support (ukantjadia fork).
//
// superfile upstream can only draw images with the Kitty graphics protocol or
// with ANSI half blocks. Terminals like foot support sixel instead, which gives
// real pixel output just like lf's chafa previewer.
//
// The sixel data cannot be put inside the normal view string, because the
// cell based renderer would print the escape payload as text. So it is emitted
// out of band through tea.Raw(), positioned with an absolute cursor move, and
// the view keeps a blank block of the same size so nothing paints over it.

const (
	sixelEncodeTimeout = 10 * time.Second

	// Keep one row of slack so a rounding error can never bleed into the
	// footer (metadata / clipboard / process bar).
	sixelBottomSafetyRows = 1

	// chafa work factor: 1 is fastest, 9 is best quality. 3 keeps large
	// photos responsive while still looking clean at preview size.
	sixelWorkFactor = "3"

	// The preview panel's content area starts one row below the top border.
	sixelContentTopOffset = 1
	// ...and one column right of the left border.
	sixelContentLeftOffset = 1
)

var (
	sixelCapOnce sync.Once
	sixelCapable bool
	chafaPath    string
)

// sixelMode reports the user's explicit choice, if any.
// SPF_IMAGE_PROTOCOL=sixel|kitty|ansi|auto
func sixelMode() string {
	return strings.ToLower(strings.TrimSpace(os.Getenv("SPF_IMAGE_PROTOCOL")))
}

// IsSixelCapable reports whether sixel output should be used.
func (p *ImagePreviewer) IsSixelCapable() bool {
	switch sixelMode() {
	case "ansi", "kitty":
		return false
	}

	sixelCapOnce.Do(func() {
		path, err := exec.LookPath("chafa")
		if err != nil {
			return
		}
		chafaPath = path

		if sixelMode() == "sixel" {
			sixelCapable = true
			return
		}

		// Auto detection: terminals known to handle sixel well.
		term := strings.ToLower(os.Getenv("TERM"))
		termProgram := strings.ToLower(os.Getenv("TERM_PROGRAM"))
		for _, known := range []string{"foot", "xterm", "mlterm", "contour", "wezterm", "mintty"} {
			if strings.Contains(term, known) || strings.Contains(termProgram, known) {
				sixelCapable = true
				return
			}
		}
	})

	return sixelCapable
}

// renderWithSixel converts the file to sixel with chafa and wraps it in the
// escape sequences that place it over the preview panel.
//
// Returns (blankBlock, rawTransmit, error).
func (p *ImagePreviewer) renderWithSixel(path string, maxWidth, maxHeight, sideAreaWidth int) (string, string, error) {
	if maxWidth <= 0 || maxHeight <= 0 {
		return "", "", fmt.Errorf("dimensions must be positive (maxWidth=%d, maxHeight=%d)", maxWidth, maxHeight)
	}

	blockWidth, blockHeight := maxWidth, maxHeight
	if maxHeight > sixelBottomSafetyRows+1 {
		maxHeight -= sixelBottomSafetyRows
	}
	if chafaPath == "" {
		return "", "", fmt.Errorf("chafa not found")
	}

	ctx, cancel := context.WithTimeout(context.Background(), sixelEncodeTimeout)
	defer cancel()

	// chafa converts cells to pixels with its font ratio. If that ratio does
	// not match the real terminal cell, the picture spills past the panel and
	// paints over the footer. Feed it the measured cell size instead.
	cell := p.terminalCap.GetTerminalCellSize()
	fontRatio := fmt.Sprintf("%d/%d", cell.PixelsPerColumn, cell.PixelsPerRow)

	// --animate off keeps multi frame images to a single frame.
	// --polite off avoids terminal capability queries, which tmux can swallow.
	// --optimize 9 shrinks the sixel payload, which matters for big photos.
	cmd := exec.CommandContext(ctx, chafaPath,
		"-f", "sixels",
		"-s", fmt.Sprintf("%dx%d", maxWidth, maxHeight),
		"--font-ratio", fontRatio,
		"--animate", "off",
		"--polite", "off",
		"--passthrough", "none",
		"--optimize", "9",
		// Dithering triples the payload size, and the terminal has to parse
		// every byte. At preview size the difference is barely visible.
		"--dither", "none",
		"-w", sixelWorkFactor,
		"--",
		path,
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", "", fmt.Errorf("chafa failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	if stdout.Len() == 0 {
		return "", "", fmt.Errorf("chafa produced no sixel output")
	}

	payload := stdout.String()

	// chafa ends with a newline, which would scroll the screen.
	payload = strings.TrimRight(payload, "\r\n")

	// chafa toggles the cursor around its output; superfile owns the cursor.
	payload = strings.ReplaceAll(payload, "\x1b[?25l", "")
	payload = strings.ReplaceAll(payload, "\x1b[?25h", "")

	row := 1 + sixelContentTopOffset
	col := 1 + sideAreaWidth + sixelContentLeftOffset

	// Save cursor, wipe the old picture, jump to the panel, draw, restore cursor.
	raw := "\x1b7" + sixelClearRegion(row, col, blockWidth, blockHeight) +
		fmt.Sprintf("\x1b[%d;%dH", row, col) + payload + "\x1b8"

	if os.Getenv("TMUX") != "" && os.Getenv("SPF_SIXEL_TMUX_PASSTHROUGH") == "1" {
		raw = tmuxPassthrough(raw)
	}

	return sixelBlankBlock(blockWidth, blockHeight), raw, nil
}

// sixelClearRegion blanks the preview area so a smaller new image does not
// leave pixels of the previous one behind.
func sixelClearRegion(row, col, width, height int) string {
	var b strings.Builder
	blank := strings.Repeat(" ", width)
	for i := range height {
		b.WriteString(fmt.Sprintf("\x1b[%d;%dH", row+i, col))
		b.WriteString(blank)
	}
	return b.String()
}

// sixelBlankBlock returns an empty area of the requested size so the cell
// renderer reserves the space without painting over the sixel pixels.
func sixelBlankBlock(width, height int) string {
	line := strings.Repeat(" ", width)
	lines := make([]string, 0, height)
	for range height {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// tmuxPassthrough wraps a sequence so tmux forwards it to the real terminal.
// Only needed when tmux lacks native sixel support.
func tmuxPassthrough(seq string) string {
	return "\x1bPtmux;" + strings.ReplaceAll(seq, "\x1b", "\x1b\x1b") + "\x1b\\"
}

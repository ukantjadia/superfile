package preview

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

func (m *Model) GetContent() string {
	return m.content
}

func (m *Model) GetContentWidth() int {
	return m.contentWidth
}

func (m *Model) GetContentHeight() int {
	return m.contentHeight
}

func (m *Model) GetLocation() string {
	return m.location
}

func (m *Model) SetOpen(open bool) {
	m.open = open
}

func (m *Model) SetLocation(location string) {
	m.location = location
}

func (m *Model) SetLoading() {
	m.loading = true
	m.loadingLabel = ""
}

// SetLoadingFor marks the panel as loading and records what is being rendered,
// so the user sees which file (and how big) is holding things up.
func (m *Model) SetLoadingFor(path string) {
	m.loading = true
	m.loadingLabel = filepath.Base(path)
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		m.loadingLabel += " (" + humanSize(info.Size()) + ")"
	}
}

// GetLoadingLabel returns the description of the in flight preview, if known.
func (m *Model) GetLoadingLabel() string {
	return m.loadingLabel
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// All content change happen via this only, to ensure the sync between
// content and width x height, and the loading variable reset
func (m *Model) setContent(content string, width int, height int, location string) {
	m.content = content
	m.contentWidth = width
	m.contentHeight = height
	m.location = location
	m.loading = false
	m.loadingLabel = ""
}

func (m *Model) SetEmptyWithDimensions(width int, height int) {
	m.setContent(m.RenderTextWithDimension("", height, width), width, height, "")
}

func (m *Model) IsLoading() bool {
	return m.loading
}

// UsesSixel reports whether images are drawn with the sixel protocol, which
// needs its graphics written after the frame instead of before it.
func (m *Model) UsesSixel() bool {
	return m.imagePreviewer != nil && m.imagePreviewer.IsSixelCapable()
}

func (m *Model) ToggleOpen() {
	m.open = !m.open
}

func (m *Model) CleanUp() {
	if m.thumbnailGenerator != nil {
		err := m.thumbnailGenerator.CleanUp()
		if err != nil {
			slog.Error("Error While cleaning up TempDirectory", "error", err)
		}
	}
}

func (m *Model) IsOpen() bool {
	return m.open
}

func (m *Model) Open() {
	m.open = true
}

func (m *Model) Close() {
	m.open = false
}

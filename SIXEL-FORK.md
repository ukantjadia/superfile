# Sixel image preview fork

This fork adds sixel image rendering to superfile so previews look the same as
lf's chafa previews on terminals such as foot.

## What changed

- `src/pkg/file_preview/sixel.go` (new): sixel capability detection, chafa
  based encoding, absolute cursor placement, region clearing.
- `src/pkg/file_preview/image_preview.go`: new `RendererSixel`, tried before
  Kitty, falling back to Kitty and then ANSI half blocks.
- `src/internal/common/predefined_variable.go`: `.avif` added to previewable
  image extensions.

Upstream behaviour is unchanged when sixel is unavailable.

## Requirements

- `chafa` in `PATH`
- a terminal that understands sixel (foot, xterm, contour, mlterm, WezTerm)

## Environment variables

- `SPF_IMAGE_PROTOCOL=sixel|kitty|ansi|auto` force a renderer (default `auto`)
- `SPF_SIXEL_TMUX_PASSTHROUGH=1` wrap output in tmux passthrough when tmux has
  no native sixel support

## Build

    go build -o ~/.local/bin/spf-sixel .

## Staying current with upstream

    git fetch upstream
    git rebase upstream/main

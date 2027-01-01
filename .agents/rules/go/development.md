---
paths:
  - "project-manager-go/internal/ui/**/*.go"
  - "project-manager-go/main.go"
  - "project-manager-go/Makefile"
  - "project-manager-go/scripts/**"
  - "project-manager-go/third_party/go-gui/**/*.go"
---

# Go preview loop

- During interactive UI iteration, build and show the preview promptly so the
  user can assess usability. Add or run automated tests only when needed for the
  change's behavior or risk; when needed, run focused checks after the user
  validates the task and before completion approval.
- Use the documented `make dev` loop for repeated edits. It restarts its own
  preview after successful builds; it is not state-preserving hot reload.
  Multiple preview instances may run concurrently; stop only the previews you
  started.
- Inspect UI with the F12 inspector or a headless `TestRender` layout tree
  before reaching for screenshots; reserve screenshots for visual/native
  appearance checks. See `docs/go-gui-testing-debugging.md` for headless,
  clipboard-emulation, and AT-SPI limits.

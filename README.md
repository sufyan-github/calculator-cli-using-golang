# Create and enter project
mkdir calculator-cli
cd calculator-cli

# Initialize module
go mod init github.com/yourusername/calculator-cli
# → go: creating new go.mod: module github.com/yourusername/calculator-cli
# → go: to add module requirements and sums:
# →     go mod tidy

# Create folder structure
mkdir -p cmd/calculator
mkdir -p internal/calculator internal/input internal/ui internal/logger
mkdir -p configs

# Create and write main.go (using your editor)
# ... write the file as shown above ...

# Run the program
go run cmd/calculator/main.go
# ╔═══════════════════════════════╗
# ║     Go Calculator CLI v1.0   ║
# ╚═══════════════════════════════╝
#
# Application initialized.
# Menu system coming in Phase 3...

# Build a binary
go build -o calculator cmd/calculator/main.go

# Run the binary
./calculator
# (same output as above)

# Verify file sizes
ls -lh
# go.mod   (tiny — just 2 lines)
# calculator  (1–2 MB binary)
# cmd/
# internal/
# configs/


START
  │
  ▼
┌─────────────────────────────┐
│  Print menu                 │
│  Read user input            │
│  Process input              │
│  Print result               │
│  Go back to top  ◄──────────┘
└─────────────────────────────┘
  │
  ▼ (only when user picks Exit)
END
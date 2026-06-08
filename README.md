# disk-cleaner - Disk Space Cleaner

A lightweight disk space analysis and cleaning tool with a GUI. Scan drives to find large files, temporary data, and reclaim disk space.

## Features
- Scan any drive or directory for space usage
- Visualize disk usage by file type and size
- Identify large files, temp files, and duplicates
- One-click safe cleanup suggestions
- Cross-platform GUI

## Tech Stack
- Go
- GUI framework (native)

## Project Structure
`
disk-cleaner/
  main.go           # Entry point
  internal/
    ui/             # GUI components
    scanner/        # Disk scanning engine
  go.mod            # Go module definition
`

## Quick Start
`ash
go run main.go
# Or run the pre-built binary:
./disk-cleaner.exe
`

## Usage
1. Launch the app
2. Select drive or folder to scan
3. Review scan results (sorted by size)
4. Select items to clean
5. Confirm and execute cleanup

## License
MIT

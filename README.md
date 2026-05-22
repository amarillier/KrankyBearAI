# KrankyBear AI Detector

A comprehensive cross-platform application built with Go and the Fyne GUI library that searches for traces of AI coding assistants, productivity tools, and agents on your system.

## Features

- **Cross-Platform Support**: Works on macOS, Windows, and Linux
  - **Linux**: Works on all desktop environments (GNOME, KDE, XFCE, Cinnamon, MATE, etc.) with X11 or Wayland
  - **macOS**: macOS 10.13 (High Sierra) or later
  - **Windows**: Windows 10 or later

## AI Detection Capabilities

### Coding Assistants & IDE Extensions
- **GitHub Copilot** - AI pair programmer
- **Cursor AI** - AI-powered code editor
- **Tabnine** - AI code completion
- **Codeium** - Free AI coding assistant
- **Amazon CodeWhisperer** - AWS AI code generator
- **JetBrains AI Assistant** - IntelliJ, PyCharm, WebStorm plugins
- **Sourcegraph Cody** - AI coding assistant with codebase context
- **Supermaven** - Fast AI code completion
- **Continue** - Open-source AI assistant
- **Replit Ghostwriter** - AI pair programmer for Replit
- **Windsurf AI** - AI-powered code editor
- **Anthropic Claude** - AI assistant (desktop/CLI)
- **ChatGPT** - OpenAI's ChatGPT (desktop applications)

### Microsoft 365 Copilot
- **Office Applications** - Word, Excel, PowerPoint, Outlook with Copilot
- **Microsoft Teams** - Teams Premium with Copilot features
- **Configuration Detection** - Identifies M365 Copilot licensing and config
- **Registry Analysis** (Windows) - Checks for Copilot installation keys
- **Process Monitoring** - Detects running Office apps with Copilot

### Built-in Browser AI
- **Google Gemini** - Built into Chrome (AI sidebar, "Help me write", etc.)
- **Microsoft Copilot** - Built into Edge browser (sidebar AI assistant)
- **Brave Leo** - Brave browser's built-in AI assistant
- **Opera Aria** - Opera browser's integrated AI
- **Browser Preferences** - Analyzes config files for AI feature enablement
- **Running Instances** - Detects active browser processes with AI

### Detection Methods

1. **IDE Extensions Scanning**
   - VS Code extensions directory
   - Cursor extensions
   - JetBrains plugins (IntelliJ, PyCharm, WebStorm, etc.)
   - Extension marketplace identifiers

2. **Running Process Detection**
   - Active AI agent processes
   - Background services and daemons
   - Office applications with AI features
   - Process command-line analysis

3. **Configuration Directory Analysis**
   - User home directory configs
   - AppData/Roaming folders (Windows)
   - Library/Application Support (macOS)
   - Hidden dot-files and directories (Unix/Linux)

4. **Windows Registry Inspection** (Windows only)
   - Installed software detection
   - M365 Copilot licensing keys
   - Office Copilot configuration
   - AI tool installation records

5. **Browser Extensions**
   - Chrome extensions
   - Edge extensions
   - Manifest file analysis
   - Extension ID verification

6. **Command-Line Tools**
   - PATH-based tool detection
   - CLI utilities (gh, copilot, cursor, etc.)
   - Development tools with AI features

7. **Built-in Browser AI Features**
   - Chrome with Gemini AI
   - Edge with Copilot
   - Brave with Leo AI
   - Opera with Aria AI
   - Browser preferences and config analysis
   - Active browser process detection

## Output Formats

- **Formatted Display** (default) - Beautiful terminal output with detection summary
- **CSV Export** - Use `--csv` flag for comma-separated values
- **Custom Delimiter** - Use `--delimiter` to specify tab, pipe, or other separators

## Usage

```bash
# Run with default formatted output
./ai-detector

# Export to CSV
./ai-detector --csv

# Use tab-delimited output
./ai-detector --delimiter=$'\t'

# Pipe-delimited output
./ai-detector --delimiter="|"
```

# GUI Options & Known Issues

### 1. **Fyne GUI** (Primary - Requires OpenGL)
- Modern interface
- Custom icons support
- Auto-close with timeout
- Full feature set

### 2. **WebView GUI** (Optional Fallback - HTML/CSS/JavaScript)
- Used when OpenGL is not available (if compiled with `-tags webview`)
- Web based gradient UI with animations
- Auto-close with countdown timer
- Works in VMs and Remote Desktop
- **Requires**: Build with `-tags webview` flag
- **Runtime**: WebView2 on Windows, WebKit on macOS/Linux


## Detection Confidence Levels

- **High Confidence**: Direct matches with known AI tool identifiers, running processes, or explicit configuration files
- **Medium Confidence**: Partial matches, presence of related applications, or indirect indicators
- **Low Confidence**: Possible indicators that may require manual verification

## Privacy & Security

This tool performs **local-only** detection:
- No data is sent to external servers
- No network connections are made
- Only reads local file system and process information
- Does not access file contents (only names and metadata)
- Safe to run in secure environments

## Dependencies

- [Fyne](https://fyne.io/) v2.6.3 - Cross-platform GUI toolkit
- [gopsutil](https://github.com/shirou/gopsutil) v3 - Process and system utilities
- Go standard library

## License

This project is provided as-is, free for personal, educational and commercial use, under GNU GPL-3.0

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## Author

Allan Marillier

## Acknowledgments

- Built with [Fyne](https://fyne.io/) - An easy-to-use GUI toolkit for Go
- Inspired by the need for simple, cross-platform notification systems

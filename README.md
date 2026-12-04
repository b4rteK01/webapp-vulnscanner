
# Web Application Vulnerability Scanner

A local desktop application and CLI tool for assessing the security of web applications.

The project is developed in Go, with Fyne planned for the desktop interface.

## Project Status

Early development.

The current implementation contains an initial Go CLI entry point. Scanning functionality is not implemented yet.

## Planned Architecture

- **Go** – scanning engine and CLI
- **Fyne** – native desktop GUI
- **Node.js + Express** – separate test application for security scenarios

The CLI and desktop application will use the same application logic.

## Development Environment

Primary development platform:

- Windows 11 x64
- Go
- Visual Studio Code
- MSYS2 + MinGW-w64 GCC

## Running the CLI

```powershell
go run ./cmd/cli
```

## Building

```powershell
go build -o scanner.exe ./cmd/cli
```

## Project Goals

- Perform controlled security assessments of web applications.
- Produce evidence-based findings.
- Apply safe scanning limits and scope restrictions.
- Provide CLI and native desktop interfaces.
- Export understandable security reports.

## License

Not yet specified.

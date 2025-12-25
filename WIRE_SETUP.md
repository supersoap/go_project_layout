# Wire Installation and Usage Guide

## Installing Wire Binary

To run the `wire` command directly (instead of `go run github.com/google/wire/cmd/wire`), you need to install the wire binary:

```bash
go install github.com/google/wire/cmd/wire@latest
```

After installation, the wire binary will be located at `$GOPATH/bin/wire.exe` (Windows) or `$GOPATH/bin/wire` (Linux/Mac).

## Checking PATH

Ensure `$GOPATH/bin` is in your PATH:

**Windows PowerShell:**
```powershell
# Check GOPATH
$env:GOPATH

# Check if wire is in PATH
wire --help
```

If `wire` is not recognized, add it to PATH:

**Windows (PowerShell):**
```powershell
# Add to PATH for current session
$env:PATH += ";$env:GOPATH\bin"

# Add to PATH permanently (run as Administrator)
[Environment]::SetEnvironmentVariable("Path", $env:Path + ";$env:GOPATH\bin", "User")
```

**Linux/Mac:**
```bash
# Add to ~/.bashrc or ~/.zshrc
export PATH=$PATH:$(go env GOPATH)/bin
```

## How to Use Wire

### Method 1: Run from cmd/app directory (Recommended)

```bash
cd cmd/app
wire
```

### Method 2: Using go generate

In the `cmd/app` directory, run:

```bash
cd cmd/app
go generate
```

This command will automatically run `wire` based on the `//go:generate` directive in `wire.go`.

### Method 3: Run from root directory

```bash
# From project root directory
wire ./cmd/app
```

**Note:** This method may encounter errors on Windows PowerShell due to path handling. It's recommended to use Method 1 or Method 2.

## Verify Installation

After installation, verify:

```bash
wire --help
```

If you see output like the following, it's successful:

```
Usage: wire.exe <flags> <subcommand> <subcommand args>

Subcommands:
	check            print any Wire errors found
	commands         list all command names
	diff             output a diff between existing wire_gen.go files and what gen would generate
	flags            describe all known top-level flags
	gen              generate the wire_gen.go file for each package
	help             describe subcommands and their syntax
	show             describe all top-level provider sets
```

## Troubleshooting

### Error: "wire: command not found"

**Cause:** Wire is not installed or not in PATH.

**Solution:**
1. Reinstall: `go install github.com/google/wire/cmd/wire@latest`
2. Check location: `$GOPATH/bin/wire.exe` (Windows) or `$GOPATH/bin/wire` (Linux/Mac)
3. Add to PATH if needed

### Error: "no provider found for type X"

**Cause:** Missing provider in `wire.Build()`.

**Solution:** Add provider function to `wire.Build()` in `wire.go`.

### Error when running from root directory on Windows

**Cause:** PowerShell handles relative paths differently.

**Solution:** Always run `wire` from within the `cmd/app` directory:

```bash
cd cmd/app
wire
```

## Quick Reference

```bash
# Install wire
go install github.com/google/wire/cmd/wire@latest

# Generate code (from cmd/app)
cd cmd/app
wire

# Or use go generate
go generate

# Check if wire is installed
wire --help
```

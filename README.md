# Concurrent URL Checker

**Concurrent URL Checker** is a high-performance CLI utility written in Go for bulk website availability checking. It leverages concurrency (goroutines & channels) to deliver results as fast as possible.

## Input File (websites.txt)

By default the tool reads `websites.txt` from the current directory (use `-file` to pick another one).

**Format Rules:**
1. **One URL per line**.
2. **Protocol is optional**: If you write `google.com`, the tool automatically adds `https://`.
3. **Empty lines are ignored**.

**Example `websites.txt` content:**
```text
https://google.com
github.com
https://stackoverflow.com
http://example.com
```

## Usage Examples

### 1. Standard Run
Simply run the tool in the directory where `websites.txt` is located:

```bash
# Run directly with Go
go run .

# Or run the compiled binary
./url-checker
```

### 2. Customizing the List
Open `websites.txt` in any text editor, paste your list of 100+ domains, save, and run the tool again. No recompilation needed!

### 3. Handling Errors
If a site is down or times out (default 5s), it will be marked as `ERR` in the table with a specific error message (e.g., "context deadline exceeded").

## Installation & Build

### Prerequisites
- [Go](https://go.dev/dl/) installed (version 1.18 or higher).

### Installation Steps

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd URL-Checker
   ```

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

3. **Build the binary**:
   
   **Windows**:
   ```powershell
   go build -o url-checker.exe
   ```

   **Linux/macOS**:
   ```bash
   go build -o url-checker
   ```

## Project Structure

- **`main.go`**: Entry point. Initializes the application, starts workers, and orchestrates the process.
- **`checker.go`**: Contains HTTP client logic and worker functions.
- **`ui.go`**: Handles pretty printing (tables, colors).
- **`utils.go`**: Helper functions (file reading).
- **`types.go`**: Shared data structures (`CheckResult`).
- **`websites.txt`**: Input file containing the list of URLs.

## Configuration

Settings are passed as command-line flags, no recompilation needed:

| Flag | Default | Description |
|------|---------|-------------|
| `-file` | `websites.txt` | Path to the file with URLs. |
| `-workers` | `10` | Number of concurrent workers. Increase for larger lists (e.g., 50-100). |
| `-timeout` | `5s` | Request timeout per website (Go duration: `500ms`, `10s`, `1m`). |

```bash
go run . -file sites.txt -workers 50 -timeout 3s
```

**How checks work:** each site is requested with `HEAD` (no page download) and a browser-like `User-Agent`. If the server answers `403`, `405` or `501`, the check is retried with `GET`. `Duration` is the time until response headers arrive, not the download time. All workers share one HTTP client and its keep-alive connection pool.

**Ctrl+C:** stops the run and still prints the table of sites checked so far. Press Ctrl+C a second time to quit immediately.

## Output Example

```text
 Starting Concurrent URL Checker...
Checking 20 websites using 10 workers...

Checking sites... 100% [==============================]  [5s:0s]

┌───────────────────────┬──────────┬──────────┬──────────────────────────┐
│ URL                   │ STATUS   │ DURATION │ ERROR                    │
├───────────────────────┼──────────┼──────────┼──────────────────────────┤
│ https://github.com    │ OK (200) │    189ms │                          │
│ https://google.com    │ OK (200) │    205ms │                          │
│ https://bad-site.com  │ ERR      │       5s │ context deadline exc...  │
└───────────────────────┴──────────┴──────────┴──────────────────────────┘

 Done in 5.67s
```

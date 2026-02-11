# Concurrent URL Checker

**Concurrent URL Checker** is a high-performance CLI utility written in Go for bulk website availability checking. It leverages concurrency (goroutines & channels) to deliver results as fast as possible.

## Input File (websites.txt)

The tool relies on a file named `websites.txt` located in the same directory as the executable.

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

You can tweak the constants in the code (`main.go` and `checker.go`) to adjust performance:
- `numWorkers = 10`: Number of concurrent worker threads. Increase this for larger lists (e.g., 50-100).
- `timeout = 5 * time.Second`: Request timeout per website.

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

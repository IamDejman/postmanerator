# Building Postmanerator with PDF Support

## Prerequisites

1. **Install Go**: 
   - Visit https://golang.org/dl/ and download Go for macOS
   - Or use Homebrew: `brew install go`
   - Verify installation: `go version`

2. **Install Dependencies**:
   ```bash
   cd /Users/ayodejieluwande/Downloads/postmanerator
   go mod download
   go mod tidy
   ```

3. **Build the Project**:
   ```bash
   go build -o postmanerator
   ```

4. **Convert Your Collection to PDF**:
   ```bash
   ./postmanerator -output=./UnionDirect_APIs.pdf -format=pdf -collection="./UnionDirect APIs.postman_collection.json"
   ```

## Note on PDF Generation

PDF generation uses headless Chrome via `chromedp`. The first time you run it, chromedp will automatically download a compatible Chrome binary (this may take a few minutes and requires internet connection).

## Alternative: Quick Test with HTML First

If you want to test without building, you can generate HTML first:
```bash
./postmanerator -output=./UnionDirect_APIs.html -collection="./UnionDirect APIs.postman_collection.json"
```

Then convert the HTML to PDF using any HTML-to-PDF tool.


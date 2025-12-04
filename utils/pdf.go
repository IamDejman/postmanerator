package utils

import (
	"context"
	"fmt"
	"io/ioutil"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/cdproto/page"
)

// PDFConverter handles HTML to PDF conversion
type PDFConverter struct{}

// ConvertHTMLToPDF converts an HTML file to PDF
func (c *PDFConverter) ConvertHTMLToPDF(htmlPath, pdfPath string) error {
	// Get absolute path
	absPath, err := filepath.Abs(htmlPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %v", err)
	}

	// Convert to file:// URL (use forward slashes for cross-platform compatibility)
	fileURL := "file://" + filepath.ToSlash(absPath)

	// Create context with options
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.DisableGPU,
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// Set timeout
	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	// Convert HTML to PDF with optimized settings
	var pdfBuf []byte
	err = chromedp.Run(ctx,
		chromedp.Navigate(fileURL),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		chromedp.Sleep(2*time.Second), // Give time for styles and resources to load
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			// Use optimized PDF settings for smaller file size and more content per page
			pdfBuf, _, err = page.PrintToPDF().
				WithPrintBackground(true).
				WithPaperWidth(8.5).
				WithPaperHeight(11).
				WithMarginTop(0.5).
				WithMarginBottom(0.5).
				WithMarginLeft(0.5).
				WithMarginRight(0.5).
				WithScale(0.95).
				Do(ctx)
			return err
		}),
	)

	if err != nil {
		return fmt.Errorf("failed to convert HTML to PDF: %v", err)
	}

	// Ensure output directory exists
	if err := os.MkdirAll(filepath.Dir(pdfPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	// Write PDF to file
	if err := ioutil.WriteFile(pdfPath, pdfBuf, 0644); err != nil {
		return fmt.Errorf("failed to write PDF file: %v", err)
	}

	return nil
}

// ConvertHTMLToPDFFromContent converts HTML content directly to PDF
func (c *PDFConverter) ConvertHTMLToPDFFromContent(htmlContent []byte, pdfPath string) error {
	// Create a temporary HTML file
	tmpDir := os.TempDir()
	tmpFile := filepath.Join(tmpDir, fmt.Sprintf("postmanerator_%d.html", time.Now().UnixNano()))
	defer os.Remove(tmpFile)

	if err := ioutil.WriteFile(tmpFile, htmlContent, 0644); err != nil {
		return fmt.Errorf("failed to create temporary HTML file: %v", err)
	}

	return c.ConvertHTMLToPDF(tmpFile, pdfPath)
}

// ConvertHTMLToPDFFromString converts HTML string to PDF using data URL
func (c *PDFConverter) ConvertHTMLToPDFFromString(htmlContent string, pdfPath string) error {
	// Create context with options
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.DisableGPU,
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// Set timeout
	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	// Encode HTML content for data URL
	encodedContent := url.QueryEscape(htmlContent)
	dataURL := "data:text/html;charset=utf-8," + encodedContent

	// Convert HTML to PDF
	var pdfBuf []byte
	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURL),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		chromedp.Sleep(2*time.Second), // Give time for styles to load
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			pdfBuf, _, err = page.PrintToPDF().WithPrintBackground(true).Do(ctx)
			return err
		}),
	)

	if err != nil {
		return fmt.Errorf("failed to convert HTML to PDF: %v", err)
	}

	// Write PDF to file
	if err := ioutil.WriteFile(pdfPath, pdfBuf, 0644); err != nil {
		return fmt.Errorf("failed to write PDF file: %v", err)
	}

	return nil
}


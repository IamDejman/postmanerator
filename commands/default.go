package commands

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/aubm/postmanerator/configuration"
	"github.com/aubm/postmanerator/postman"
	"github.com/aubm/postmanerator/themes"
	"github.com/aubm/postmanerator/utils"
	"github.com/fatih/color"
	"github.com/howeyc/fsnotify"
)

type Default struct {
	Config *configuration.Configuration `inject:""`
	Themes interface {
		Open(themeName string) (*themes.Theme, error)
		Download(themeName string) error
	} `inject:""`
	CollectionBuilder interface {
		FromFile(file string, options postman.BuilderOptions) (postman.Collection, error)
	} `inject:""`
	EnvironmentBuilder interface {
		FromFile(file string) (postman.Environment, error)
	} `inject:""`
	Renderer interface {
		Render(w io.Writer, theme *themes.Theme, collection postman.Collection) error
	} `inject:""`
	PDFConverter *utils.PDFConverter `inject:""`
}

func (c *Default) Is(name string) bool {
	return name == CmdDefault
}

func (c *Default) Do() error {
	if err := c.validateUserInput(); err != nil {
		return err
	}

	postmanEnvironment, err := c.getPostmanEnvironment()
	if err != nil {
		return err
	}

	postmanCollection, err := c.getPostmanCollection(postmanEnvironment)
	if err != nil {
		return err
	}

	theme, err := c.getTheme()
	if err != nil {
		return err
	}

	// If split by modules is enabled and format is PDF, generate separate PDFs for each top-level folder
	if c.Config.SplitByModules && strings.ToLower(c.Config.OutputFormat) == "pdf" {
		return c.generateModulePDFs(theme, postmanCollection)
	}

	writeOutput := func() {
		c.writeOutput(theme, postmanCollection)
	}

	writeOutput()

	if c.Config.Watch {
		return c.watchThemeFilesChanges(theme, writeOutput)
	}

	return nil
}

func (c *Default) validateUserInput() error {
	if c.Config.CollectionFile == "" {
		return errors.New("You must provide a collection using the -collection flag")
	}
	return nil
}

func (c *Default) getPostmanEnvironment() (environment postman.Environment, err error) {
	if c.Config.EnvironmentFile == "" {
		return
	}

	environment, err = c.EnvironmentBuilder.FromFile(c.Config.EnvironmentFile)
	if err != nil {
		err = fmt.Errorf("Failed to parse environment file: %v", err)
	}

	return
}

func (c *Default) getPostmanCollection(environment postman.Environment) (postman.Collection, error) {
	options := postman.BuilderOptions{
		IgnoredRequestHeaders:  c.Config.IgnoredRequestHeaders.Values,
		IgnoredResponseHeaders: c.Config.IgnoredResponseHeaders.Values,
		EnvironmentVariables:   environment,
	}
	postmanCollection, err := c.CollectionBuilder.FromFile(c.Config.CollectionFile, options)
	if err != nil {
		return postman.Collection{}, fmt.Errorf("Failed to parse collection file: %v", err)
	}

	return postmanCollection, nil
}

func (c *Default) getTheme() (*themes.Theme, error) {
	usedTheme := c.Config.UsedTheme

	theme, err := c.Themes.Open(usedTheme)
	if err == nil {
		return theme, nil
	}

	if err != themes.ErrThemeNotFound {
		return nil, fmt.Errorf("Failed to open the theme: %v", err)
	}

	fmt.Fprintln(c.Config.Out, color.BlueString("Theme '%v' not found, trying to download it...", usedTheme))
	if err := c.Themes.Download(usedTheme); err != nil {
		return nil, err
	}

	return c.Themes.Open(usedTheme)
}

func (c *Default) writeOutput(theme *themes.Theme, collection postman.Collection) {
	format := strings.ToLower(c.Config.OutputFormat)
	if format == "" {
		format = "html"
	}

	// If PDF format, we need to generate HTML first then convert
	if format == "pdf" {
		c.writePDFOutput(theme, collection)
		return
	}

	// Default HTML output
	outputFile, err := c.createOutputWriter()
	if err != nil {
		fmt.Fprintln(c.Config.Out, color.RedString(err.Error()))
		return
	}
	defer outputFile.Close()

	fmt.Fprint(c.Config.Out, "Generating output... ")
	if err := c.Renderer.Render(outputFile, theme, collection); err != nil {
		fmt.Fprintln(c.Config.Out, color.RedString("FAIL. %v", err))
		return
	}
	fmt.Fprintln(c.Config.Out, color.GreenString("SUCCESS."))
}

func (c *Default) writePDFOutput(theme *themes.Theme, collection postman.Collection) {
	if c.Config.OutputFile == "" {
		fmt.Fprintln(c.Config.Out, color.RedString("Output file is required for PDF format"))
		return
	}

	// Ensure output file has .pdf extension
	pdfPath := c.Config.OutputFile
	if !strings.HasSuffix(strings.ToLower(pdfPath), ".pdf") {
		pdfPath = pdfPath + ".pdf"
	}

	// Generate HTML to a buffer first
	var htmlBuf bytes.Buffer
	fmt.Fprint(c.Config.Out, "Generating HTML... ")
	if err := c.Renderer.Render(&htmlBuf, theme, collection); err != nil {
		fmt.Fprintln(c.Config.Out, color.RedString("FAIL. %v", err))
		return
	}
	fmt.Fprintln(c.Config.Out, color.GreenString("SUCCESS."))

	// Create temporary HTML file for PDF conversion
	tmpDir := os.TempDir()
	tmpHTMLFile := filepath.Join(tmpDir, fmt.Sprintf("postmanerator_%d.html", os.Getpid()))
	defer os.Remove(tmpHTMLFile)

	if err := ioutil.WriteFile(tmpHTMLFile, htmlBuf.Bytes(), 0644); err != nil {
		fmt.Fprintln(c.Config.Out, color.RedString("Failed to create temporary HTML file: %v", err))
		return
	}

	// Convert HTML to PDF
	fmt.Fprint(c.Config.Out, "Converting to PDF... ")
	if err := c.PDFConverter.ConvertHTMLToPDF(tmpHTMLFile, pdfPath); err != nil {
		fmt.Fprintln(c.Config.Out, color.RedString("FAIL. %v", err))
		return
	}
	fmt.Fprintln(c.Config.Out, color.GreenString("SUCCESS."))
	fmt.Fprintf(c.Config.Out, "PDF saved to: %s\n", pdfPath)
}

func (c *Default) createOutputWriter() (io.WriteCloser, error) {
	if c.Config.OutputFile == "" {
		return nopCloser{c.Config.Out}, nil
	}

	out, err := os.Create(c.Config.OutputFile)
	if err != nil {
		return nil, fmt.Errorf("Failed to create output file: %v", err)
	}
	return out, nil
}

func (c *Default) watchThemeFilesChanges(theme *themes.Theme, action func()) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("Failed to create file watcher: %v", err)
	}
	defer watcher.Close()

	go c.executeActionForEachWatcherEvent(watcher, action)

	if err := watcher.Watch(theme.Path); err != nil {
		return fmt.Errorf("Failed to watch theme directory: %v", err)
	}

	c.sleep()

	return nil
}

func (c *Default) executeActionForEachWatcherEvent(watcher *fsnotify.Watcher, action func()) {
	for {
		select {
		case ev := <-watcher.Event:
			if !ev.IsAttrib() {
				action()
			}
		case err := <-watcher.Error:
			fmt.Fprintln(c.Config.Out, color.RedString("FAIL. %v", err))
		}
	}
}

func (c *Default) sleep() {
	select {}
}

func (c *Default) generateModulePDFs(theme *themes.Theme, fullCollection postman.Collection) error {
	if len(fullCollection.Folders) == 0 {
		return fmt.Errorf("No folders found in collection to split")
	}

	outputDir := filepath.Dir(c.Config.OutputFile)
	if outputDir == "." || outputDir == "" {
		outputDir = "."
	} else {
		// Create output directory if it doesn't exist
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("Failed to create output directory: %v", err)
		}
	}

	fmt.Fprintf(c.Config.Out, "Generating PDFs for %d modules...\n", len(fullCollection.Folders))

	for _, folder := range fullCollection.Folders {
		// Create a collection with only this folder
		moduleCollection := postman.Collection{
			Name:        fmt.Sprintf("%s - %s", fullCollection.Name, folder.Name),
			Description: fullCollection.Description,
			Requests:    folder.Requests,
			Folders:     folder.Folders,
			Structures:  fullCollection.Structures, // Include all structures
		}

		// Generate PDF filename based on folder name
		folderName := strings.ToLower(strings.ReplaceAll(folder.Name, " ", "_"))
		folderName = strings.ReplaceAll(folderName, "/", "_")
		pdfPath := filepath.Join(outputDir, fmt.Sprintf("%s.pdf", folderName))
		
		// Ensure output directory exists
		if err := os.MkdirAll(filepath.Dir(pdfPath), 0755); err != nil {
			fmt.Fprintln(c.Config.Out, color.RedString("  Failed to create output directory: %v", err))
			continue
		}

		fmt.Fprintf(c.Config.Out, "\nGenerating PDF for module: %s\n", folder.Name)

		// Generate HTML to a buffer
		var htmlBuf bytes.Buffer
		fmt.Fprint(c.Config.Out, "  Generating HTML... ")
		if err := c.Renderer.Render(&htmlBuf, theme, moduleCollection); err != nil {
			fmt.Fprintln(c.Config.Out, color.RedString("FAIL. %v", err))
			continue
		}
		fmt.Fprintln(c.Config.Out, color.GreenString("SUCCESS."))

		// Create temporary HTML file
		tmpDir := os.TempDir()
		tmpHTMLFile := filepath.Join(tmpDir, fmt.Sprintf("postmanerator_%s_%d.html", folderName, os.Getpid()))
		defer os.Remove(tmpHTMLFile)

		if err := ioutil.WriteFile(tmpHTMLFile, htmlBuf.Bytes(), 0644); err != nil {
			fmt.Fprintln(c.Config.Out, color.RedString("  Failed to create temporary HTML file: %v", err))
			continue
		}

		// Convert HTML to PDF
		fmt.Fprint(c.Config.Out, "  Converting to PDF... ")
		if err := c.PDFConverter.ConvertHTMLToPDF(tmpHTMLFile, pdfPath); err != nil {
			fmt.Fprintln(c.Config.Out, color.RedString("FAIL. %v", err))
			continue
		}
		fmt.Fprintln(c.Config.Out, color.GreenString("SUCCESS."))
		fmt.Fprintf(c.Config.Out, "  PDF saved to: %s\n", pdfPath)
	}

	fmt.Fprintf(c.Config.Out, "\nAll module PDFs generated successfully!\n")
	return nil
}

type nopCloser struct {
	io.Writer
}

func (nopCloser) Close() error { return nil }

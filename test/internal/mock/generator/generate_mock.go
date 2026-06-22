package generator

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"text/template"

	"golang.org/x/tools/imports"
)

//go:embed mock.tmpl
var templateStr string
var tmpl *template.Template
var nonAlpha = regexp.MustCompile(`[^\w]`)

func init() {
	t, err := template.New("mock").Parse(templateStr)
	if err != nil {
		panic(fmt.Sprintf("could not load mock template: %v", err))
	}
	tmpl = t
}

func GenerateMocks(config GenerateMockConfig) error {
	sourcePackage, err := getPackage(config.SourceFilename)
	if err != nil {
		return fmt.Errorf("failed to get package for source file %s: %v", config.SourceFilename, err)
	}

	destinationPackage, err := getDestinationPackage(config.DestinationFilename)
	if err != nil {
		return fmt.Errorf("failed to get package for destination file %s: %v", config.DestinationFilename, err)
	}

	file, err := ParseFile(config.SourceFilename)
	if err != nil {
		return fmt.Errorf("failed to parse file %s: %v", config.SourceFilename, err)
	}

	if destinationPackage.Path != sourcePackage.Path {
		file.Imports = append(file.Imports, fmt.Sprintf("%s \"%s\"", sourcePackage.Alias, sourcePackage.Path))
		for _, itf := range file.ExportedInterfaces {
			itf.Type.Name = fmt.Sprintf("%s.%s", sourcePackage.Alias, itf.Name)
		}
	}

	templateData := TemplateData{
		PackageName: destinationPackage.Alias,
		Interfaces:  file.ExportedInterfaces,
		Imports:     file.Imports,
	}

	var buf bytes.Buffer
	tmpl.Execute(&buf, templateData)
	result := buf.Bytes()

	formatted, err := imports.Process(config.DestinationFilename, result, &imports.Options{
		Comments:   true,
		TabIndent:  true,
		FormatOnly: false,
	})
	if err != nil {
		return fmt.Errorf("failed to format imports for destination file %s: %v", config.DestinationFilename, err)
	}

	err = os.WriteFile(config.DestinationFilename, formatted, 0o644)
	if err != nil {
		return fmt.Errorf("failed to write to destination file %s: %v", config.DestinationFilename, err)
	}

	return nil
}

func getDestinationPackage(filename string) (*Package, error) {
	dir := filepath.Dir(filename)
	err := os.MkdirAll(dir, 0o755)
	if err != nil {
		return nil, fmt.Errorf("failed to create destination directory %s: %v", dir, err)
	}

	isEmpty, err := isDirEmpty(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to check if dir %s is empty: %v", dir, err)
	}

	if isEmpty {
		dirname := filepath.Base(dir)
		packageName := nonAlpha.ReplaceAllString(dirname, "")
		fileContent := "package " + packageName
		err := os.WriteFile(filename, []byte(fileContent), 0o644)
		if err != nil {
			return nil, fmt.Errorf("failed to create file: %v", err)
		}
		defer os.Remove(filename)
	}

	pkg, err := getPackage(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to get package: %v", err)
	}

	return pkg, nil
}

func isDirEmpty(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, fmt.Errorf("failed to open file: %v", err)
	}
	defer f.Close()

	_, err = f.Readdirnames(1)
	if err == nil {
		return false, nil
	}
	if err == io.EOF {
		return true, nil
	}
	return false, fmt.Errorf("failed to read directory: %v", err)
}

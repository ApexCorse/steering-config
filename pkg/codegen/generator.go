package codegen

import (
	"bytes"
	"embed"
	"fmt"
	"text/template"
)

//go:embed templates/*.tmpl
var templateFiles embed.FS

// GeneratorData holds all data needed for code generation
type GeneratorData struct {
	SensorCount  int
	ModuleCount  int
	SectionCount int
	Sections     []SectionInfo
	Modules      []ModuleInfo
	Sensors      []SensorInfo
}

// SectionInfo holds metadata for a section
type SectionInfo struct {
	Index       int
	Name        string
	ModuleStart int
	ModuleCount int
}

// ModuleInfo holds metadata for a module
type ModuleInfo struct {
	Index       int
	Name        string
	SectionIdx  int
	SensorStart int
	SensorCount int
}

// SensorInfo holds metadata for a sensor
type SensorInfo struct {
	Index     int
	Name      string
	GlobalIdx int
	StartBit  int
	BitLength int
	Factor    float64
	Offset    float64
}

// Generate creates the header and source files from the templates
func Generate(data GeneratorData) (header string, source string, err error) {
	// Load header template
	headerTmplContent, err := templateFiles.ReadFile("templates/header.tmpl")
	if err != nil {
		return "", "", fmt.Errorf("failed to read header template: %w", err)
	}

	// Load source template
	sourceTmplContent, err := templateFiles.ReadFile("templates/source.tmpl")
	if err != nil {
		return "", "", fmt.Errorf("failed to read source template: %w", err)
	}

	// Parse header template
	headerTmpl, err := template.New("header").Parse(string(headerTmplContent))
	if err != nil {
		return "", "", fmt.Errorf("failed to parse header template: %w", err)
	}

	// Parse source template
	sourceTmpl, err := template.New("source").Parse(string(sourceTmplContent))
	if err != nil {
		return "", "", fmt.Errorf("failed to parse source template: %w", err)
	}

	// Execute header template
	var headerBuf bytes.Buffer
	if err := headerTmpl.Execute(&headerBuf, data); err != nil {
		return "", "", fmt.Errorf("failed to execute header template: %w", err)
	}

	// Execute source template
	var sourceBuf bytes.Buffer
	if err := sourceTmpl.Execute(&sourceBuf, data); err != nil {
		return "", "", fmt.Errorf("failed to execute source template: %w", err)
	}

	return headerBuf.String(), sourceBuf.String(), nil
}

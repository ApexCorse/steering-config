package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ApexCorse/steering-config/pkg/codegen"
	"github.com/ApexCorse/steering-config/pkg/hierarchy"
	"github.com/ApexCorse/steering-config/pkg/parser"
)

func main() {
	var (
		dbcFile = flag.String("f", "", "Path to the DBC file (required)")
		outDir  = flag.String("o", ".", "Output directory for generated files")
	)
	flag.Parse()

	if *dbcFile == "" {
		fmt.Fprintf(os.Stderr, "Error: DBC file path is required\n")
		fmt.Fprintf(os.Stderr, "Usage: %s -f <dbc_file> [-o <output_dir>]\n", os.Args[0])
		os.Exit(1)
	}

	// Parse the DBC file
	fmt.Printf("Parsing DBC file: %s\n", *dbcFile)
	parseResult, err := parser.ParseFile(*dbcFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing DBC file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d sensors with MQTT topics\n", len(parseResult.Sensors))

	// Build the hierarchy
	fmt.Println("Building hierarchy...")
	builder := hierarchy.NewBuilder(parseResult.Sensors)
	data, err := builder.Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error building hierarchy: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Hierarchy: %d sections, %d modules, %d sensors\n",
		data.SectionCount, data.ModuleCount, data.SensorCount)

	// Generate code
	fmt.Println("Generating C code...")
	header, source, err := codegen.Generate(*data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating code: %v\n", err)
		os.Exit(1)
	}

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(*outDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	// Write header file
	headerPath := filepath.Join(*outDir, "sensor_storage.h")
	if err := os.WriteFile(headerPath, []byte(header), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing header file: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Generated: %s\n", headerPath)

	// Write source file
	sourcePath := filepath.Join(*outDir, "sensor_storage.c")
	if err := os.WriteFile(sourcePath, []byte(source), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing source file: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Generated: %s\n", sourcePath)

	fmt.Println("Done!")
}

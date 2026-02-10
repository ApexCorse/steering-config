# STM32 CAN Sensor Storage System

## Project Overview

This project is a code generator that creates C structures and variables for managing sensor data from a CAN network on an STM32F469 microcontroller. The system efficiently stores sensor values in RAM while keeping all metadata (hierarchy, names, lookup tables) in Flash memory.

## Architecture Summary

### Hierarchy
```
Section -> Module -> Sensor
```

- **Section**: Top-level organizational unit (e.g., "Powertrain", "Chassis")
- **Module**: A component within a section (e.g., "Engine", "Battery")
- **Sensor**: Individual measurement value (e.g., "RPM", "Voltage")

The hierarchy is extracted from MQTT topic patterns in the DBC file: `<Section>/<Module>/<Sensor>`

### Memory Layout

#### Flash (Metadata)
All metadata is stored as `const` data in Flash memory, consuming zero RAM:

```c
// Section metadata
typedef struct {
    uint16_t module_start;      // Start index in module table
    uint16_t module_count;      // Number of modules in this section
    const char* name;           // Pointer to null-terminated name in Flash
} section_meta_t;

// Module metadata
typedef struct {
    uint16_t section_idx;       // Parent section index
    uint16_t sensor_start;      // Start index in sensor table
    uint16_t sensor_count;      // Number of sensors in this module
    const char* name;           // Pointer to null-terminated name in Flash
} module_meta_t;

// Sensor metadata
typedef struct {
    uint16_t global_idx;        // Direct index into RAM values array
    uint8_t start_bit;          // Bit position in CAN frame
    uint8_t bit_length;         // Bit length in CAN frame
    float factor;               // Scaling factor
    float offset;               // Scaling offset
    const char* name;           // Pointer to null-terminated name in Flash
} sensor_meta_t;
```

#### RAM (Values only)
Only the sensor values are stored in RAM, indexed by global sensor ID:

```c
float g_sensor_values[SENSOR_COUNT];  // Global array, zero-initialized
```

For 10 sensors (as in test.dbc), RAM usage is approximately 40 bytes.

## Repository Structure

```
.
├── AGENTS.md              # This file - project documentation
├── .gitignore             # Git ignore file
├── go.mod                 # Go module definition
├── go.sum                 # Go dependencies checksum
├── test.dbc               # Sample DBC file for testing
├── cmd/
│   └── generator/
│       └── main.go        # CLI entry point
└── pkg/
    ├── codegen/
    │   ├── generator.go   # C code generation logic
    │   └── templates/
    │       ├── header.tmpl  # C header template
    │       └── source.tmpl  # C source template
    ├── hierarchy/
    │   └── builder.go     # Hierarchy building and indexing
    └── parser/
        └── parser.go      # DBC parsing using vera package
```

## Implementation Details

### Code Generator Workflow

1. **Parse DBC**: Use vera package to parse the DBC file
   - Extract messages and signals
   - Read MQTT topics from `TP_` instructions
   - Parse topic pattern to extract Section/Module/Sensor names

2. **Build Hierarchy**: Construct the Section→Module→Sensor tree
   - Assign global indices to each sensor (0 to N-1)
   - Group sensors by module and section
   - Maintain deterministic ordering (alphabetically sorted)

3. **Generate Code**: Output C header and source files
   - Header: Type definitions, extern declarations, count constants
   - Source: Constant lookup tables in Flash, global values array in RAM

### Data Structures (pkg/codegen/generator.go)

```go
// GeneratorData holds all data needed for code generation
type GeneratorData struct {
    SensorCount  int
    ModuleCount  int
    SectionCount int
    Sections     []SectionInfo
    Modules      []ModuleInfo
    Sensors      []SensorInfo
}

type SectionInfo struct {
    Index       int
    Name        string
    ModuleStart int
    ModuleCount int
}

type ModuleInfo struct {
    Index       int
    Name        string
    SectionIdx  int
    SensorStart int
    SensorCount int
}

type SensorInfo struct {
    Index     int
    Name      string
    GlobalIdx int
    StartBit  int
    BitLength int
    Factor    float64
    Offset    float64
}
```

### Generated C Code Structure

#### Header File (sensor_storage.h)
```c
#ifndef SENSOR_STORAGE_H
#define SENSOR_STORAGE_H

#include <stdint.h>
#include <stdbool.h>

// Type definitions
typedef struct {
    uint16_t module_start;
    uint16_t module_count;
    const char* name;
} section_meta_t;

typedef struct {
    uint16_t section_idx;
    uint16_t sensor_start;
    uint16_t sensor_count;
    const char* name;
} module_meta_t;

typedef struct {
    uint16_t global_idx;
    uint8_t start_bit;
    uint8_t bit_length;
    float factor;
    float offset;
    const char* name;
} sensor_meta_t;

// Count constants (generated based on DBC content)
#define SENSOR_COUNT <N>
#define MODULE_COUNT <M>
#define SECTION_COUNT <S>

// Extern declarations for Flash metadata arrays
extern const section_meta_t g_sections[SECTION_COUNT];
extern const module_meta_t g_modules[MODULE_COUNT];
extern const sensor_meta_t g_sensors[SENSOR_COUNT];

// RAM - Sensor values array
extern float g_sensor_values[SENSOR_COUNT];

// Inline accessor functions
static inline float sensor_get_value(uint16_t idx) {
    return (idx < SENSOR_COUNT) ? g_sensor_values[idx] : 0.0f;
}

static inline void sensor_set_value(uint16_t idx, float value) {
    if (idx < SENSOR_COUNT) {
        g_sensor_values[idx] = value;
    }
}

// Lookup functions - return index or -1 if not found
int section_find_by_name(const char* name);
int module_find_by_name(int section_idx, const char* name);
int sensor_find_by_name(int module_idx, const char* name);

// Convenience: set value by full topic "Section/Module/Sensor"
bool sensor_set_value_by_topic(const char* topic, float value);

#endif
```

#### Source File (sensor_storage.c)
```c
#include "sensor_storage.h"
#include <string.h>
#include <stdbool.h>

// RAM - Sensor values (zero-initialized)
float g_sensor_values[SENSOR_COUNT] = {0};

// Section name strings (Flash)
const char g_section_name_0[] = "Chassis";
const char g_section_name_1[] = "Powertrain";

// Module name strings (Flash)
const char g_module_name_0[] = "Engine";
const char g_module_name_1[] = "Battery";
const char g_module_name_2[] = "Tires";

// Sensor name strings (Flash)
const char g_sensor_name_0[] = "RPM";
const char g_sensor_name_1[] = "Temperature";
// ... etc

// Flash - Section metadata array
const section_meta_t g_sections[SECTION_COUNT] = {
    { 2, 1, g_section_name_0 },  // Chassis: modules 2-2
    { 0, 2, g_section_name_1 },  // Powertrain: modules 0-1
};

// Flash - Module metadata array
const module_meta_t g_modules[MODULE_COUNT] = {
    { 1, 0, 3, g_module_name_0 },   // Engine: section 1, sensors 0-2
    { 1, 3, 3, g_module_name_1 },   // Battery: section 1, sensors 3-5
    { 0, 6, 4, g_module_name_2 },   // Tires: section 0, sensors 6-9
};

// Flash - Sensor metadata array
const sensor_meta_t g_sensors[SENSOR_COUNT] = {
    { 0, 0, 16, 0.100000f, 0.000000f, g_sensor_name_0 },   // RPM
    { 1, 16, 8, 1.000000f, -40.000000f, g_sensor_name_1 }, // Temperature
    // ... etc
};

// Lookup implementations
int section_find_by_name(const char* name) { /* linear search */ }
int module_find_by_name(int section_idx, const char* name) { /* section-scoped search */ }
int sensor_find_by_name(int module_idx, const char* name) { /* module-scoped search */ }
bool sensor_set_value_by_topic(const char* topic, float value) { /* parse and set */ }
```

### Usage in Application Code

```c
#include "sensor_storage.h"

// Example: Access sensor value by global index
void read_engine_rpm(void) {
    float rpm = sensor_get_value(0);  // Direct O(1) access
    printf("Engine RPM: %.1f\n", rpm);
}

// Example: Set sensor value using lookup functions
void set_sensor_by_hierarchy(void) {
    int sec_idx = section_find_by_name("Powertrain");
    if (sec_idx < 0) return;
    
    int mod_idx = module_find_by_name(sec_idx, "Engine");
    if (mod_idx < 0) return;
    
    int sensor_idx = sensor_find_by_name(mod_idx, "RPM");
    if (sensor_idx < 0) return;
    
    sensor_set_value(sensor_idx, 3500.0f);
}

// Example: Set value by full topic string
void update_from_can_frame(void) {
    // After parsing CAN frame, update sensor value
    sensor_set_value_by_topic("Powertrain/Engine/Temperature", 85.5f);
}

// Example: List all modules in a section
void list_section_modules(const char* section_name) {
    int sec_idx = section_find_by_name(section_name);
    if (sec_idx < 0) return;
    
    int start = g_sections[sec_idx].module_start;
    int count = g_sections[sec_idx].module_count;
    
    for (int m = start; m < start + count; m++) {
        printf("  Module: %s\n", g_modules[m].name);
    }
}

// Example: List all sensors and values in a module
void list_module_sensors(const char* module_name) {
    // Iterate through all modules (could optimize with reverse lookup)
    for (int m = 0; m < MODULE_COUNT; m++) {
        if (strcmp(g_modules[m].name, module_name) == 0) {
            int start = g_modules[m].sensor_start;
            int count = g_modules[m].sensor_count;
            
            for (int s = start; s < start + count; s++) {
                printf("  %s: %.2f\n", g_sensors[s].name, sensor_get_value(s));
            }
            break;
        }
    }
}
```

## Build Instructions

### Prerequisites
- Go 1.25.5 or later
- Vera package (automatically fetched by Go modules)

### Building the Generator
```bash
cd cmd/generator
go build -o sensor-storage-gen
```

Or from repository root:
```bash
go build -o sensor-storage-gen ./cmd/generator
```

### Running the Generator
```bash
./sensor-storage-gen -f network.dbc -o ./output
```

Options:
- `-f <path>`: Path to the DBC file (required)
- `-o <dir>`: Output directory for generated files (default: current directory)

This creates:
- `output/sensor_storage.h` - Header file
- `output/sensor_storage.c` - Source file with lookup tables

### Integration with STM32 Project
1. Copy generated files to your STM32 project
2. Include `sensor_storage.h` in your CAN processing task
3. Link `sensor_storage.c` with your application
4. Update sensor values after CAN frame decoding

### Testing
A sample DBC file is provided at `test.dbc` with 10 sensors across 2 sections (Powertrain, Chassis) and 3 modules (Engine, Battery, Tires).

```bash
# Generate code from test DBC
./sensor-storage-gen -f test.dbc -o test_output

# Inspect generated files
ls test_output/
```

## Design Decisions

1. **Flash vs RAM**: Metadata in Flash saves precious RAM. Names and metadata arrays are const-qualified and stored in Flash.

2. **Compile-time sizing**: All arrays have fixed sizes known at compile time. This enables static analysis and ensures no heap allocation.

3. **Global indices**: Each sensor has a unique 0-based index. This provides O(1) access to values and simplifies cross-referencing.

4. **Deterministic ordering**: Sections, modules, and sensors are sorted alphabetically for consistent, reproducible output.

5. **No initialization function**: The values array is zero-initialized by the C runtime. No setup code needed.

6. **RTOS-agnostic**: No RTOS dependencies in generated code. User handles synchronization in their application tasks.

7. **Topic-based lookup**: The `sensor_set_value_by_topic()` function enables convenient updates using the original MQTT topic format.

8. **Linear search for names**: With typically <10 sections and <50 modules, linear search is simpler than hash tables and sufficiently fast.

## Future Extensions

- Add sensor validity tracking (timestamp + valid flag)
- Add RTOS mutex wrapper functions as optional compile-time feature
- Support for enumerations and boolean signals
- Reverse lookup tables (name -> index) for faster topic-based access
- Python bindings for the generator
- Configuration file for custom naming conventions
- CAN message to sensor mapping for automatic frame decoding

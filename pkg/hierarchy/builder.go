package hierarchy

import (
	"fmt"
	"sort"

	"github.com/ApexCorse/steering-config/pkg/codegen"
	"github.com/ApexCorse/steering-config/pkg/parser"
)

// Builder constructs the Section→Module→Sensor hierarchy and assigns indices
type Builder struct {
	sensors  []parser.ParsedSensor
	sections map[string]*sectionInfo
	modules  map[string]*moduleInfo
}

// sectionInfo holds metadata for building a section
type sectionInfo struct {
	name    string
	modules map[string]*moduleInfo
	index   int
}

// sensorWithIndex wraps a ParsedSensor with its assigned global index
type sensorWithIndex struct {
	sensor    parser.ParsedSensor
	globalIdx int
}

// moduleInfo holds metadata for building a module
type moduleInfo struct {
	name        string
	section     string
	sensors     []sensorWithIndex
	index       int
	sensorStart int
}

// NewBuilder creates a new hierarchy builder
func NewBuilder(sensors []parser.ParsedSensor) *Builder {
	return &Builder{
		sensors:  sensors,
		sections: make(map[string]*sectionInfo),
		modules:  make(map[string]*moduleInfo),
	}
}

// Build constructs the hierarchy and returns generator data
func (b *Builder) Build() (*codegen.GeneratorData, error) {
	if len(b.sensors) == 0 {
		return nil, fmt.Errorf("no sensors with MQTT topics found in DBC file")
	}

	// Group sensors by section and module
	b.groupSensors()

	// Assign indices
	b.assignIndices()

	// Build the generator data
	data := b.buildGeneratorData()

	return data, nil
}

// groupSensors organizes sensors into section→module hierarchy
func (b *Builder) groupSensors() {
	for _, sensor := range b.sensors {
		// Get or create section
		sec, exists := b.sections[sensor.Section]
		if !exists {
			sec = &sectionInfo{
				name:    sensor.Section,
				modules: make(map[string]*moduleInfo),
			}
			b.sections[sensor.Section] = sec
		}

		// Get or create module within section
		modKey := sensor.Section + "/" + sensor.Module
		mod, exists := sec.modules[sensor.Module]
		if !exists {
			mod = &moduleInfo{
				name:    sensor.Module,
				section: sensor.Section,
			}
			sec.modules[sensor.Module] = mod
			b.modules[modKey] = mod
		}

		// Add sensor to module (will assign global index later)
		mod.sensors = append(mod.sensors, sensorWithIndex{sensor: sensor})
	}
}

// assignIndices assigns global indices to sections, modules, and sensors
func (b *Builder) assignIndices() {
	// Sort section names for deterministic ordering
	sectionNames := make([]string, 0, len(b.sections))
	for name := range b.sections {
		sectionNames = append(sectionNames, name)
	}
	sort.Strings(sectionNames)

	// Assign section indices and build ordered module list
	moduleIdx := 0
	sensorIdx := 0

	for secIdx, secName := range sectionNames {
		sec := b.sections[secName]
		sec.index = secIdx

		// Sort module names within section
		moduleNames := make([]string, 0, len(sec.modules))
		for name := range sec.modules {
			moduleNames = append(moduleNames, name)
		}
		sort.Strings(moduleNames)

		// Assign module indices and sensor indices
		for _, modName := range moduleNames {
			mod := sec.modules[modName]
			mod.index = moduleIdx
			mod.sensorStart = sensorIdx

			// Assign global index to each sensor
			for i := range mod.sensors {
				mod.sensors[i].globalIdx = sensorIdx
				sensorIdx++
			}

			moduleIdx++
		}
	}
}

// buildGeneratorData creates the final data structure for code generation
func (b *Builder) buildGeneratorData() *codegen.GeneratorData {
	data := &codegen.GeneratorData{
		Sections: make([]codegen.SectionInfo, 0, len(b.sections)),
		Modules:  make([]codegen.ModuleInfo, 0, len(b.modules)),
		Sensors:  make([]codegen.SensorInfo, 0, len(b.sensors)),
	}

	// Get sorted section names (already sorted in assignIndices)
	sectionNames := make([]string, 0, len(b.sections))
	for name := range b.sections {
		sectionNames = append(sectionNames, name)
	}
	sort.Strings(sectionNames)

	// Build sections and track module starts
	moduleStart := 0
	for _, secName := range sectionNames {
		sec := b.sections[secName]

		// Get sorted module names for this section
		moduleNames := make([]string, 0, len(sec.modules))
		for name := range sec.modules {
			moduleNames = append(moduleNames, name)
		}
		sort.Strings(moduleNames)

		data.Sections = append(data.Sections, codegen.SectionInfo{
			Index:       sec.index,
			Name:        sec.name,
			ModuleStart: moduleStart,
			ModuleCount: len(moduleNames),
		})

		moduleStart += len(moduleNames)
	}

	// Build modules (ordered by index)
	moduleList := make([]*moduleInfo, 0, len(b.modules))
	for _, mod := range b.modules {
		moduleList = append(moduleList, mod)
	}
	sort.Slice(moduleList, func(i, j int) bool {
		return moduleList[i].index < moduleList[j].index
	})

	for _, mod := range moduleList {
		sec := b.sections[mod.section]
		data.Modules = append(data.Modules, codegen.ModuleInfo{
			Index:       mod.index,
			Name:        mod.name,
			SectionIdx:  sec.index,
			SensorStart: mod.sensorStart,
			SensorCount: len(mod.sensors),
		})
	}

	// Collect all sensors with their global indices
	allSensors := make([]sensorWithIndex, 0, len(b.sensors))
	for _, mod := range moduleList {
		allSensors = append(allSensors, mod.sensors...)
	}
	sort.Slice(allSensors, func(i, j int) bool {
		return allSensors[i].globalIdx < allSensors[j].globalIdx
	})

	// Build sensors array
	for _, swi := range allSensors {
		sensor := swi.sensor
		data.Sensors = append(data.Sensors, codegen.SensorInfo{
			Index:     swi.globalIdx,
			Name:      sensor.Name,
			GlobalIdx: swi.globalIdx,
			StartBit:  int(sensor.StartBit),
			BitLength: int(sensor.BitLength),
			Factor:    sensor.Factor,
			Offset:    sensor.Offset,
		})
	}

	// Set counts
	data.SensorCount = len(data.Sensors)
	data.ModuleCount = len(data.Modules)
	data.SectionCount = len(data.Sections)

	return data
}

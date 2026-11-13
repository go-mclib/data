package main

import (
	"fmt"
	"strconv"
	"strings"
)

// mcdumpEntity is one entry of mcdump/entities.json.
type mcdumpEntity struct {
	ProtocolID    int     `json:"protocolId"`
	LootTable     string  `json:"lootTable"` // "" for types without a default loot table
	Width         float64 `json:"width"`
	Height        float64 `json:"height"`
	EyeHeight     float64 `json:"eyeHeight"`
	Category      string  `json:"category"`
	TrackingRange int     `json:"trackingRange"`
	// UpdateInterval is 0 for types without one (UpdateInterval.NEVER).
	UpdateInterval int  `json:"updateInterval"`
	TrackDeltas    bool `json:"trackDeltas"`
	// SteppedInterpolation: LivingEntity's SteppedInterpolationHandler.
	SteppedInterpolation bool `json:"steppedInterpolation"`
	// CanSerialize is EntityType.canSerialize (false for noSave types).
	CanSerialize bool `json:"canSerialize"`
	// PassengerAttachments and VehicleAttachments are the type's unrotated
	// EntityAttachments points (the fallback point when none are defined).
	PassengerAttachments [][3]float64 `json:"passengerAttachments"`
	VehicleAttachments   [][3]float64 `json:"vehicleAttachments"`
	// MetadataDefaults are the SynchedEntityData defined values, in index order.
	MetadataDefaults []struct {
		Index      int    `json:"index"`
		Serializer int    `json:"serializer"`
		Data       string `json:"data"` // hex wire value
	} `json:"metadataDefaults"`
}

// generateEntityDimensions emits standing hitbox dimensions (width, height, real eye
// height) for every entity type, straight from the mod's entities.json.
func generateEntityDimensions(ents map[string]mcdumpEntity, outPath string) {
	names := sortedKeys(ents)
	checkMinCount("entity hitboxes", len(names), 100)

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("entities"))
	fmt.Fprintf(&sb, "// dimensions contains the standing hitbox dimensions for %d entity types.\n", len(names))
	sb.WriteString("var dimensions = map[string]struct{ Width, Height, EyeHeight float32 }{\n")
	for _, name := range names {
		e := ents[name]
		fmt.Fprintf(&sb, "\t%q: {%s, %s, %s},\n",
			name, formatFloat32(e.Width), formatFloat32(e.Height), formatFloat32(e.EyeHeight))
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
	fmt.Printf("entity hitboxes: %d entities\n", len(names))
}

// generateEntityTracking emits each entity type's ServerEntity tracking
// settings, indexed by protocol id.
func generateEntityTracking(ents map[string]mcdumpEntity, outPath string) {
	byID := make([]string, len(ents))
	for name, e := range ents {
		if e.ProtocolID < 0 || e.ProtocolID >= len(byID) || byID[e.ProtocolID] != "" {
			panic(fmt.Sprintf("entity tracking: bad protocol id %d for %s", e.ProtocolID, name))
		}
		byID[e.ProtocolID] = name
	}
	checkMinCount("entity tracking", len(byID), 100)

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("entities"))
	sb.WriteString("// tracking holds each entity type's tracking settings by protocol id.\n")
	sb.WriteString("var tracking = [...]Tracking{\n")
	for id, name := range byID {
		e := ents[name]
		fmt.Fprintf(&sb, "\t%d: {Range: %d, UpdateInterval: %d, TrackDeltas: %t, SteppedPaths: %t}, // %s\n",
			id, e.TrackingRange, e.UpdateInterval, e.TrackDeltas, e.SteppedInterpolation, name)
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
	fmt.Printf("entity tracking: %d entities\n", len(byID))
}

// generateEntityRiding emits each entity type's riding data (EntityType
// canSerialize and the PASSENGER/VEHICLE attachment points), indexed by
// protocol id.
func generateEntityRiding(ents map[string]mcdumpEntity, outPath string) {
	byID := make([]string, len(ents))
	for name, e := range ents {
		if e.ProtocolID < 0 || e.ProtocolID >= len(byID) || byID[e.ProtocolID] != "" {
			panic(fmt.Sprintf("entity riding: bad protocol id %d for %s", e.ProtocolID, name))
		}
		byID[e.ProtocolID] = name
	}
	checkMinCount("entity riding", len(byID), 100)
	points := func(ps [][3]float64) string {
		parts := make([]string, len(ps))
		for i, p := range ps {
			parts[i] = fmt.Sprintf("{%s, %s, %s}", formatFloat32(p[0]), formatFloat32(p[1]), formatFloat32(p[2]))
		}
		return "[][3]float32{" + strings.Join(parts, ", ") + "}"
	}

	var sb strings.Builder
	sb.WriteString(generatedFileHeader("entities"))
	sb.WriteString("// riding holds each entity type's riding data by protocol id.\n")
	sb.WriteString("var riding = [...]Riding{\n")
	for id, name := range byID {
		e := ents[name]
		fmt.Fprintf(&sb, "\t%d: {CanSerialize: %t, Passengers: %s, Vehicle: %s}, // %s\n",
			id, e.CanSerialize, points(e.PassengerAttachments), points(e.VehicleAttachments), name)
	}
	sb.WriteString("}\n")

	writeFile(outPath, sb.String())
	fmt.Printf("entity riding: %d entities\n", len(byID))
}

func formatFloat32(f float64) string {
	s := strconv.FormatFloat(f, 'f', -1, 32)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

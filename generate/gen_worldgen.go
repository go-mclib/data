package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// generateWorldgen copies vanilla's worldgen datapack (every
// data/minecraft/worldgen registry, the trial_spawner, villager_trade and
// trade_set registries, compacted JSON), the structure templates
// (data/minecraft/structure/**.nbt) and the dumped multi-noise parameter
// lists into the worldgen package's embedded datapack directory.
func generateWorldgen(datapackDir, mcdumpDir, outDir string) {
	if err := os.RemoveAll(outDir); err != nil {
		panic(err)
	}
	compact := func(raw []byte) []byte {
		var buf bytes.Buffer
		if err := json.Compact(&buf, raw); err != nil {
			panic(err)
		}
		return buf.Bytes()
	}
	jsonCount := copyTree(filepath.Join(datapackDir, "worldgen"), filepath.Join(outDir, "worldgen"), ".json", compact)
	checkMinCount("worldgen registry entries", jsonCount, 1000)
	// RegistryDataLoader.WORLDGEN_REGISTRIES also loads the trial spawner configs
	trialCount := copyTree(filepath.Join(datapackDir, "trial_spawner"), filepath.Join(outDir, "trial_spawner"), ".json", compact)
	checkMinCount("trial spawner configs", trialCount, 20)
	// ... and the villager trades with their trade sets
	tradeCount := copyTree(filepath.Join(datapackDir, "villager_trade"), filepath.Join(outDir, "villager_trade"), ".json", compact)
	checkMinCount("villager trades", tradeCount, 300)
	tradeSetCount := copyTree(filepath.Join(datapackDir, "trade_set"), filepath.Join(outDir, "trade_set"), ".json", compact)
	checkMinCount("trade sets", tradeSetCount, 60)
	nbtCount := copyTree(filepath.Join(datapackDir, "structure"), filepath.Join(outDir, "structure"), ".nbt", nil)
	checkMinCount("structure templates", nbtCount, 1000)

	// parameter_lists.json: preset id -> resolved Climate.ParameterList entries
	lists := loadJSON[map[string]json.RawMessage](filepath.Join(mcdumpDir, "parameter_lists.json"))
	checkMinCount("multi-noise parameter lists", len(lists), 2)
	for id, entries := range lists {
		var buf bytes.Buffer
		if err := json.Compact(&buf, entries); err != nil {
			panic(err)
		}
		path := filepath.Join(outDir, "parameter_list", strings.TrimPrefix(id, "minecraft:")+".json")
		writeDataFile(path, buf.Bytes())
	}
	fmt.Printf("worldgen: %d registry entries, %d structure templates, %d parameter lists\n", jsonCount, nbtCount, len(lists))
}

// copyTree copies every file with the given extension below src to the same
// relative path below dst, transformed when transform is set.
func copyTree(src, dst, ext string, transform func([]byte) []byte) int {
	count := 0
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ext {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if transform != nil {
			raw = transform(raw)
		}
		rel, _ := filepath.Rel(src, path)
		writeDataFile(filepath.Join(dst, rel), raw)
		count++
		return nil
	})
	if err != nil {
		panic(err)
	}
	return count
}

func writeDataFile(path string, data []byte) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		panic(err)
	}
}

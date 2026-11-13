# Generate Go Bindings

Generate the input JSON, then run `go generate ./...` from the **data module root**.
The JSON files are reproducible and not committed — only the generated Go
bindings are.

## Generating the input JSON

Two producers, both reading the actual game:

```bash
# Run both commands from the data module root.
# 1. vanilla server datagen -> blocks/items/registries/packets/commands + tags
(cd vanilla_server_reports && ./generate.sh 26.3)

# 2. mcdump -> collision shapes, entity hitboxes, hardness, mob categories, light, friction, effect colors, crafting remainders, registry network NBT
./mcdump/dump.sh 26.3
```

## Files

Manual:

- `component_metadata.include.json`: Item component metadata;
- `entity_metadata.include.json`: Entity metadata definitions;

From the vanilla server datagen (`../vanilla_server_reports/`):

- `blocks.json`: Each block and its state enumerations mapped to their protocol ID (used to verify block-state ID calculation);
- `items/`: Each item and its components;
- `packets.json`: All network packets and their protocol IDs;
- `registries.json`: Base-game registries and their protocol IDs;
- `version.json`: the server jar's version info (protocol, game and data version → `version_gen.go`);

From [mcdump](../mcdump) (`mcdump/`, dumped straight from the game registries):

- `blocks.json`: per-state collision shapes, light emission/dampening, hardness, requires-correct-tool, friction, state property kinds, block entity types;
- `entities.json`: hitbox width/height, eye height, mob category, tracking range;
- `registries.json`: built-in registry id maps;
- `potions.json`, `effects.json`, `items.json`: potion effects, mob effect colors, crafting remainders;
- `registry_network.json`: synchronized registries in vanilla's order (→ `SynchronizedRegistryIDs`), each element's S2CRegistryData network NBT (→ `SynchronizedRegistryNetworkData`);
- `parameter_lists.json`: every MultiNoiseBiomeSourceParameterList preset resolved to its Climate.ParameterList (→ `worldgen/datapack/parameter_list`);

From decompiled assets ([go-mclib/mcsrc](https://github.com/go-mclib/mcsrc), checked out as `../mcsrc` relative to the data module root):

- `en_us.json`: English translations for all translation keys (items, blocks, UI, etc.);
- Synchronized registry entries, block/item tags, recipes and enchantments;
- Contextual integer/float providers and their predicates, including nested resource paths;
- the worldgen datapack (`data/minecraft/worldgen/**`, compacted) and structure templates (`data/minecraft/structure/**.nbt`), copied to `worldgen/datapack` for the `worldgen` package's embed.

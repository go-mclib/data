# mcdump

A standalone Java program that dumps Minecraft game data to JSON straight from
the game's own registries — the **source of truth** for data that can't be read
from the vanilla server datagen (collision shapes, entity hitboxes, hardness,
mob categories, light emission/dampening, friction, effect colors, crafting
remainders, synchronized registry network NBT).

No Fabric, no Gradle, no remapping: the bundled vanilla **server jar already
ships with real Mojang class/method names** and all its libraries, so `dump.sh`
just puts them on the classpath, compiles `Dump.java`, and runs it headless.

## What it dumps

`./dump.sh` writes to `../generate/mcdump/`:

- **`blocks.json`** — `{ blocks: { "minecraft:stone": { protocolId, hardness, requiresTool, friction, propertyKinds: { name: "int"|"bool"|"enum" }, hasBlockEntity, blockEntityType, states: [{ id, properties, shape, lightEmission, lightDampening, … }] } }, shapes: [[[minX,minY,minZ,maxX,maxY,maxZ], …], …] }`. `id` = global block-state (palette) id; `shape` indexes the deduped `shapes` table (real `BlockState.getCollisionShape().toAabbs()`). States also carry `cloneItem`/`cloneItemWithData` (`getCloneItemStack` against a block-entity-less level, `ItemStack.CODEC` SNBT, `""` when empty), `redstoneConductor`, `pushReaction` and `rigidTop`/`centerTop`; blocks carry `instrument`; `blockEntityComponentKeys` lists the keys each block entity type's `removeComponentsFromTag` discards.
- **`entities.json`** — `{ "minecraft:zombie": { protocolId, width, height, eyeHeight, category, trackingRange, metadataDefaults: [{ index, serializer, data }] } }`. `metadataDefaults` are the `SynchedEntityData` defined values (hex wire value per index) from the Entity constructor defines plus `defineSynchedData`, run on a constructor-less instance against the world registries.
- **`registries.json`** — every built-in registry → `{ entry name: protocolId }`.
- **`potions.json`** — each built-in potion identifier → its complete list of `MobEffectInstance` codec values, including empty-effect potions.
- **`effects.json`** — `{ "minecraft:speed": { color } }` (`MobEffect.getColor`).
- **`items.json`** — `{ "minecraft:water_bucket": { craftingRemainder } }` for every item with `Item.getCraftingRemainder`.
- **`registry_network.json`** — `[{ registry, entries: [{ id, nbt }] }]`: every `RegistryDataLoader.SYNCHRONIZED_REGISTRIES` registry in that order, loaded from the vanilla datapack like a new world, entries in registry id order. `nbt` is base64 network NBT (`NbtIo.writeAnyTag`) of the element encoded with the registry's listed codec through `NbtOps`, exactly what `S2CRegistryData` carries for a client without the vanilla pack (compound keys canonicalized to sorted insertion order for a deterministic dump).

These feed `gen_shapes.go`, `gen_block_hardness.go`, `gen_entity_dimensions.go`,
`gen_entities.go` (mob categories, metadata defaults), `gen_potions.go`, `gen_registry_network.go`, and `gen_game_data.go`. The dumper loads vanilla tags before evaluating state
predicates. Item component values and registry reports come from vanilla server
datagen; recipes, registry definitions and tags also use the decompiled assets.

## Usage

```bash
./dump.sh                       # version defaults to ../generate/version.json; needs
                                #   ../vanilla_server_reports/server-<version>.jar
                                #   (run ../vanilla_server_reports/generate.sh first)
cd .. && go generate ./...
```

`Dump.java` and `dump.sh` are committed; the extracted jars (`.work/`) and the
dumped `*.json` are not (the JSON is reproducible; only the generated Go bindings
are committed).

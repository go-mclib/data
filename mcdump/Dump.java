import com.google.gson.Gson;
import com.google.gson.GsonBuilder;
import com.google.gson.JsonArray;
import com.google.gson.JsonElement;
import com.google.gson.JsonObject;
import com.mojang.serialization.DynamicOps;
import com.mojang.serialization.JsonOps;
import net.minecraft.SharedConstants;
import net.minecraft.core.BlockPos;
import net.minecraft.core.Direction;
import net.minecraft.core.HolderLookup;
import net.minecraft.core.LayeredRegistryAccess;
import net.minecraft.core.Registry;
import net.minecraft.core.RegistryAccess;
import net.minecraft.core.component.DataComponentInitializers;
import net.minecraft.core.component.TypedDataComponent;
import net.minecraft.core.registries.BuiltInRegistries;
import net.minecraft.nbt.CompoundTag;
import net.minecraft.nbt.ListTag;
import net.minecraft.nbt.NbtIo;
import net.minecraft.nbt.NbtOps;
import net.minecraft.nbt.Tag;
import net.minecraft.resources.Identifier;
import net.minecraft.resources.RegistryDataLoader;
import net.minecraft.server.Bootstrap;
import net.minecraft.server.RegistryLayer;
import net.minecraft.server.packs.PackType;
import net.minecraft.server.packs.repository.PackRepository;
import net.minecraft.server.packs.repository.ServerPacksSource;
import net.minecraft.server.packs.resources.MultiPackResourceManager;
import net.minecraft.tags.BlockTags;
import net.minecraft.tags.TagLoader;
import io.netty.buffer.Unpooled;
import net.minecraft.network.RegistryFriendlyByteBuf;
import net.minecraft.network.syncher.EntityDataAccessor;
import net.minecraft.network.syncher.EntityDataSerializers;
import net.minecraft.network.syncher.SynchedEntityData;
import net.minecraft.server.level.ServerLevel;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.util.RandomSource;
import net.minecraft.world.effect.MobEffectInstance;
import net.minecraft.world.entity.Entity;
import net.minecraft.world.entity.EntityAttachment;
import net.minecraft.world.entity.EntityDimensions;
import net.minecraft.world.entity.EntityType;
import net.minecraft.world.entity.EntityTypes;
import net.minecraft.world.entity.Pose;
import net.minecraft.world.entity.player.Player;
import net.minecraft.world.level.Level;
import net.minecraft.world.item.Item;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.level.EmptyBlockGetter;
import net.minecraft.world.level.LevelReader;
import net.minecraft.world.level.block.Block;
import net.minecraft.world.level.block.Blocks;
import net.minecraft.world.level.block.FireBlock;
import net.minecraft.world.level.block.state.BlockBehaviour;
import net.minecraft.world.level.block.state.BlockState;
import net.minecraft.world.level.block.SupportType;
import net.minecraft.world.level.block.entity.BlockEntityType;
import net.minecraft.world.level.block.state.properties.BooleanProperty;
import net.minecraft.world.level.block.state.properties.IntegerProperty;
import net.minecraft.world.level.block.state.properties.Property;
import net.minecraft.world.level.material.FlowingFluid;
import net.minecraft.world.level.material.Fluids;
import net.minecraft.world.level.storage.ValueOutput;
import net.minecraft.world.phys.AABB;
import net.minecraft.world.phys.Vec3;
import net.minecraft.world.phys.shapes.VoxelShape;

import java.io.ByteArrayOutputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.io.Writer;
import java.lang.reflect.Field;
import java.lang.reflect.InvocationHandler;
import java.lang.reflect.Method;
import java.lang.reflect.Modifier;
import java.lang.reflect.Proxy;
import java.lang.reflect.ParameterizedType;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Base64;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.HexFormat;
import java.util.Map;
import java.util.Optional;
import java.util.TreeMap;
import net.minecraft.world.level.block.SoundType;

// standalone dumper: boots Minecraft's registries straight from the server jar
// (real Mojang names — no Fabric, no remapping) and writes the game's own data
// as JSON. The actual game code is the single source of truth.
//
// covers the data that previously needed PrismarineJS / source scraping or
// hand-kept Go tables (collision shapes, entity hitboxes, hardness, mob
// categories, friction, light emission/dampening, effect colors, crafting
// remainders) plus the built-in registry id maps and the synchronized registries'
// network NBT. Vanilla tags are bound before querying state predicates; dynamic
// item components come from server datagen.
public final class Dump {
	private static final Gson GSON = new GsonBuilder().setPrettyPrinting().disableHtmlEscaping().create();
	private static final Method FIRE_IGNITE_ODDS = fireOddsMethod("getIgniteOdds");
	private static final Method FIRE_BURN_ODDS = fireOddsMethod("getBurnOdds");
	private static final sun.misc.Unsafe UNSAFE = unsafe();
	private static final Method DEFINE_SYNCHED_DATA = defineSynchedDataMethod();

	public static void main(final String[] args) throws Exception {
		final Path out = Path.of(args.length > 0 ? args[0] : "go-mclib-dump");
		Files.createDirectories(out);

		SharedConstants.tryDetectVersion();
		Bootstrap.bootStrap();
		final var packs = ServerPacksSource.createVanillaTrustedRepository();
		packs.reload();
		packs.setSelected(List.of("vanilla"));
		try (var resources = new MultiPackResourceManager(PackType.SERVER_DATA, packs.openAllSelected())) {
			TagLoader.loadTagsForExistingRegistries(resources, RegistryAccess.fromRegistryOfRegistries(BuiltInRegistries.REGISTRY))
				.forEach(Registry.PendingTags::apply);
		}

		final RegistryAccess.Frozen world = worldRegistries(packs);
		// item components bind on data reload (ReloadableServerResources); entity
		// defaults such as an empty thrown item construct ItemStacks
		BuiltInRegistries.DATA_COMPONENT_INITIALIZERS.build(world).forEach(DataComponentInitializers.PendingComponents::apply);
		write(out, "blocks.json", blocks(world));
		write(out, "entities.json", entities(world));
		write(out, "registries.json", registries());
		write(out, "potions.json", potions());
		write(out, "effects.json", effects());
		write(out, "items.json", items(world));
		write(out, "registry_network.json", registryNetwork(world));
		write(out, "parameter_lists.json", parameterLists());

		System.out.println("[mcdump] dump written to " + out.toAbsolutePath());
	}

	// parameterLists resolves every MultiNoiseBiomeSourceParameterList preset
	// (OverworldBiomeBuilder for the overworld) to its Climate.ParameterList:
	// entries in list order, each parameter as quantized [min, max] longs.
	private static JsonObject parameterLists() {
		final JsonObject result = new JsonObject();
		final var presets = net.minecraft.world.level.biome.MultiNoiseBiomeSourceParameterList.knownPresets();
		final var ids = new java.util.ArrayList<>(presets.keySet());
		ids.sort(java.util.Comparator.comparing(p -> p.id().toString()));
		for (final var preset : ids) {
			final JsonArray entries = new JsonArray();
			for (final var pair : presets.get(preset).values()) {
				final var point = pair.getFirst();
				final JsonObject entry = new JsonObject();
				entry.addProperty("biome", pair.getSecond().identifier().toString());
				final JsonArray parameters = new JsonArray();
				for (final var parameter : List.of(point.temperature(), point.humidity(), point.continentalness(), point.erosion(), point.depth(), point.weirdness())) {
					final JsonArray span = new JsonArray();
					span.add(parameter.min());
					span.add(parameter.max());
					parameters.add(span);
				}
				entry.add("parameters", parameters);
				entry.addProperty("offset", point.offset());
				entries.add(entry);
			}
			result.add(preset.id().toString(), entries);
		}
		return result;
	}

	private static JsonObject potions() {
		final JsonObject result = new JsonObject();
		for (final var potion : sortedByKey(BuiltInRegistries.POTION)) {
			final JsonArray effects = new JsonArray();
			for (final var effect : potion.getEffects()) {
				effects.add(MobEffectInstance.CODEC.encodeStart(JsonOps.INSTANCE, effect).getOrThrow());
			}
			result.add(BuiltInRegistries.POTION.getKey(potion).toString(), effects);
		}
		return result;
	}

	// effects: every mob effect's particle/potion color.
	private static JsonObject effects() {
		final JsonObject result = new JsonObject();
		for (final var effect : sortedByKey(BuiltInRegistries.MOB_EFFECT)) {
			final JsonObject obj = new JsonObject();
			obj.addProperty("color", effect.getColor());
			result.add(BuiltInRegistries.MOB_EFFECT.getKey(effect).toString(), obj);
		}
		return result;
	}

	// items: the crafting remainder of every item that leaves one behind.
	// items: the crafting remainder and every prototype component as its
	// network encoding (DataComponentType.streamCodec), so components the
	// generator has no typed literal for keep their exact default value
	private static JsonObject items(final RegistryAccess world) {
		final JsonObject result = new JsonObject();
		for (final Item item : sortedByKey(BuiltInRegistries.ITEM)) {
			final JsonObject obj = new JsonObject();
			final var remainder = item.getCraftingRemainder();
			if (remainder != null) {
				obj.addProperty("craftingRemainder", BuiltInRegistries.ITEM.getKey(remainder.item().value()).toString());
			}
			final JsonObject wire = new JsonObject();
			for (final TypedDataComponent<?> component : item.components()) {
				wire.addProperty(BuiltInRegistries.DATA_COMPONENT_TYPE.getKey(component.type()).toString(), HexFormat.of().formatHex(componentWire(component, world)));
			}
			obj.add("componentWire", wire);
			result.add(BuiltInRegistries.ITEM.getKey(item).toString(), obj);
		}
		return result;
	}

	private static <T> byte[] componentWire(final TypedDataComponent<T> component, final RegistryAccess access) {
		final RegistryFriendlyByteBuf buf = new RegistryFriendlyByteBuf(Unpooled.buffer(), access);
		component.type().streamCodec().encode(buf, component.value());
		final byte[] bytes = new byte[buf.readableBytes()];
		buf.readBytes(bytes);
		return bytes;
	}

	// blocks: every state's palette id, properties, collision shape (deduped into
	// a shapes table), replaceability, flammability, top-face sturdiness, hardness,
	// tool requirement and clone item stack, plus the keys each block entity type's
	// removeComponentsFromTag discards.
	private static JsonObject blocks(final RegistryAccess world) {
		final LevelReader level = cloneLevel(world);
		final DynamicOps<Tag> ops = world.createSerializationContext(NbtOps.INSTANCE);
		final JsonObject root = new JsonObject();
		final JsonObject blocks = new JsonObject();
		final List<JsonArray> shapeTable = new ArrayList<>();
		final List<JsonArray> coordinateTable = new ArrayList<>();
		final Map<String, Integer> shapeIndex = new HashMap<>();
		final JsonArray soundTypes = new JsonArray();
		final Map<String, Integer> soundTypeIndex = new HashMap<>();

		for (final Block block : sortedByKey(BuiltInRegistries.BLOCK)) {
			final Identifier key = BuiltInRegistries.BLOCK.getKey(block);
			final BlockState def = block.defaultBlockState();

			final JsonObject bobj = new JsonObject();
			bobj.addProperty("protocolId", BuiltInRegistries.BLOCK.getId(block));
			bobj.addProperty("hardness", round(def.getDestroySpeed(EmptyBlockGetter.INSTANCE, BlockPos.ZERO)));
			bobj.addProperty("requiresTool", def.requiresCorrectToolForDrops());
			bobj.addProperty("friction", block.getFriction());
			// BlockBehaviour.getLootTable (Block.getDrops); "" for noLootTable blocks
			bobj.addProperty("lootTable", block.getLootTable().map(k -> k.identifier().toString()).orElse(""));
			// BlockBehaviour.Properties.instrument (constant per block)
			bobj.addProperty("instrument", def.instrument().getSerializedName());
			// property kinds (Property subclass), keyed by name; values and their
			// order come from the server report
			final JsonObject kinds = new JsonObject();
			for (final Property<?> prop : block.getStateDefinition().getProperties()) {
				kinds.addProperty(prop.getName(), prop instanceof IntegerProperty ? "int" : prop instanceof BooleanProperty ? "bool" : "enum");
			}
			bobj.add("propertyKinds", kinds);
			// BlockState.hasBlockEntity (EntityBlock) and the block entity type
			// whose validBlocks contain the block
			bobj.addProperty("hasBlockEntity", def.hasBlockEntity());
			// BlockBehaviour.Properties.offsetType: 0 NONE, 1 XZ, 2 XYZ, with the
			// block's getMaxHorizontalOffset/getMaxVerticalOffset
			if (def.hasOffsetFunction()) {
				int offsetType = 1;
				for (int x = 0; x < 64; x++) {
					if (def.getOffset(new BlockPos(x, 0, 0)).y != 0.0) {
						offsetType = 2;
						break;
					}
				}
				bobj.addProperty("offsetType", offsetType);
				bobj.addProperty("maxHorizontalOffset", (float) invokeFloat(block, "getMaxHorizontalOffset"));
				bobj.addProperty("maxVerticalOffset", (float) invokeFloat(block, "getMaxVerticalOffset"));
			}
			for (final BlockEntityType<?> type : sortedByKey(BuiltInRegistries.BLOCK_ENTITY_TYPE)) {
				if (type.isValid(def)) {
					bobj.addProperty("blockEntityType", BuiltInRegistries.BLOCK_ENTITY_TYPE.getKey(type).toString());
					break;
				}
			}

			final JsonArray states = new JsonArray();
			for (final BlockState state : block.getStateDefinition().getPossibleStates()) {
				final JsonObject sobj = new JsonObject();
				sobj.addProperty("id", Block.getId(state)); // global block-state (palette) id
				final JsonObject props = new JsonObject();
				for (final Property<?> prop : state.getProperties()) {
					props.addProperty(prop.getName(), valueName(state, prop));
				}
				sobj.add("properties", props);
				final VoxelShape shape = state.getCollisionShape(EmptyBlockGetter.INSTANCE, BlockPos.ZERO);
				sobj.addProperty("shape", shapeIndexOf(shape, shapeTable, coordinateTable, shapeIndex));
				// getShape (ClipContext.Block.OUTLINE, empty collision context). Some
				// blocks move their shapes by getOffset(pos) (flowers, bamboo,
				// dripstone): those shapes are stored without the offset and flagged.
				final VoxelShape outline = state.getShape(EmptyBlockGetter.INSTANCE, BlockPos.ZERO);
				final boolean outlineOffset = offsetDependent(state, (s, p) -> s.getShape(EmptyBlockGetter.INSTANCE, p));
				sobj.addProperty("outlineShape", shapeIndexOf(outlineOffset ? withoutOffset(state, outline) : outline, shapeTable, coordinateTable, shapeIndex));
				sobj.addProperty("outlineOffset", outlineOffset);
				if (offsetDependent(state, (s, p) -> s.getCollisionShape(EmptyBlockGetter.INSTANCE, p))) {
					sobj.addProperty("collisionBaseShape", shapeIndexOf(withoutOffset(state, shape), shapeTable, coordinateTable, shapeIndex));
				}
				sobj.addProperty("replaceable", state.canBeReplaced());
				sobj.addProperty("igniteOdds", fireOdds(FIRE_IGNITE_ODDS, state));
				sobj.addProperty("burnOdds", fireOdds(FIRE_BURN_ODDS, state));
				sobj.addProperty("sturdyTop", state.isFaceSturdy(EmptyBlockGetter.INSTANCE, BlockPos.ZERO, Direction.UP));
				sobj.addProperty("blocksMotion", state.is(BlockTags.BLOCKS_MOTION));
				sobj.addProperty("blocksFluidFlow", state.is(BlockTags.BLOCKS_FLUID_FLOW));
				sobj.addProperty("largeCollisionShape", state.hasLargeCollisionShape());
				sobj.addProperty("suffocating", state.isSuffocating(EmptyBlockGetter.INSTANCE, BlockPos.ZERO));
				sobj.addProperty("solid", state.isSolid());
				sobj.addProperty("solidRender", state.isSolidRender());
				sobj.addProperty("redstoneConductor", state.isRedstoneConductor(EmptyBlockGetter.INSTANCE, BlockPos.ZERO));
				sobj.addProperty("pushReaction", state.getPistonPushReaction().ordinal());
				int sturdyFaces = 0;
				for (final Direction direction : Direction.values()) {
					if (state.isFaceSturdy(EmptyBlockGetter.INSTANCE, BlockPos.ZERO, direction)) {
						sturdyFaces |= 1 << direction.get3DDataValue();
					}
				}
				sobj.addProperty("sturdyFaces", sturdyFaces);
				sobj.addProperty("rigidTop", state.isFaceSturdy(EmptyBlockGetter.INSTANCE, BlockPos.ZERO, Direction.UP, SupportType.RIGID));
				sobj.addProperty("centerTop", state.isFaceSturdy(EmptyBlockGetter.INSTANCE, BlockPos.ZERO, Direction.UP, SupportType.CENTER));
				final var fluid = state.getFluidState();
				// Both source and flowing variants share the same contained-fluid kind.
				sobj.addProperty("fluidKind", fluid.getType().isSame(Fluids.WATER) ? 1 : fluid.getType().isSame(Fluids.LAVA) ? 2 : 0);
				sobj.addProperty("fluidAmount", fluid.getAmount());
				sobj.addProperty("fluidFalling", !fluid.isEmpty() && fluid.hasProperty(FlowingFluid.FALLING) && fluid.getValue(FlowingFluid.FALLING));
				sobj.addProperty("lightEmission", state.getLightEmission());
				sobj.addProperty("lightDampening", state.getLightDampening());
				sobj.addProperty("mapColor", Byte.toUnsignedInt(state.getMapColor(EmptyBlockGetter.INSTANCE, BlockPos.ZERO).getPackedId(net.minecraft.world.level.material.MapColor.Brightness.NORMAL)) >> 2);
				// BlockState.getCloneItemStack without a block entity, plain and
				// with includeData (creative ctrl-pick)
				sobj.addProperty("cloneItem", cloneItem(state, level, ops, false));
				sobj.addProperty("cloneItemWithData", cloneItem(state, level, ops, true));
				// BlockState.getSoundType: index into the deduped soundTypes table
				sobj.addProperty("soundType", soundTypeIndexOf(state.getSoundType(), soundTypes, soundTypeIndex));
				states.add(sobj);
			}
			bobj.add("states", states);
			blocks.add(key.toString(), bobj);
		}

		root.add("blocks", blocks);
		final JsonArray shapes = new JsonArray();
		for (final JsonArray s : shapeTable) {
			shapes.add(s);
		}
		root.add("shapes", shapes);
		final JsonArray coordinates = new JsonArray();
		for (final JsonArray coords : coordinateTable) {
			coordinates.add(coords);
		}
		root.add("shapeCoordinates", coordinates);
		root.add("soundTypes", soundTypes);
		root.add("blockEntityComponentKeys", blockEntityComponentKeys());
		return root;
	}

	// soundTypeIndexOf dedupes a SoundType as [volume, pitch, break, step, place,
	// hit, fall] (sound event locations).
	private static int soundTypeIndexOf(final SoundType type, final JsonArray table, final Map<String, Integer> index) {
		final JsonArray entry = new JsonArray();
		entry.add(type.getVolume());
		entry.add(type.getPitch());
		entry.add(type.getBreakSound().location().toString());
		entry.add(type.getStepSound().location().toString());
		entry.add(type.getPlaceSound().location().toString());
		entry.add(type.getHitSound().location().toString());
		entry.add(type.getFallSound().location().toString());
		return index.computeIfAbsent(entry.toString(), k -> {
			table.add(entry);
			return table.size() - 1;
		});
	}

	// cloneItem is state.getCloneItemStack at the origin of level encoded with
	// ItemStack.CODEC as SNBT; "" for ItemStack.EMPTY.
	private static String cloneItem(final BlockState state, final LevelReader level, final DynamicOps<Tag> ops, final boolean includeData) {
		final ItemStack stack = state.getCloneItemStack(level, BlockPos.ZERO, includeData);
		if (stack.isEmpty()) {
			return "";
		}
		return canonical(ItemStack.CODEC.encodeStart(ops, stack).getOrThrow()).toString();
	}

	// cloneLevel is the LevelReader getCloneItemStack reads: the world
	// registries and no block entities. Default methods run as declared; any
	// other abstract method is unexpected and fails the dump.
	private static LevelReader cloneLevel(final RegistryAccess world) {
		final InvocationHandler handler = (proxy, method, args) -> {
			if (method.getName().equals("registryAccess") && method.getParameterCount() == 0) {
				return world;
			}
			if (method.getName().equals("getBlockEntity") && method.getParameterCount() == 1) {
				return null;
			}
			if (method.isDefault()) {
				return InvocationHandler.invokeDefault(proxy, method, args);
			}
			throw new UnsupportedOperationException("getCloneItemStack called LevelReader." + method.getName());
		};
		return (LevelReader) Proxy.newProxyInstance(LevelReader.class.getClassLoader(), new Class<?>[]{LevelReader.class}, handler);
	}

	// blockEntityComponentKeys: per block entity type, the keys
	// BlockEntity.removeComponentsFromTag discards (the saved fields its
	// collected components carry), recorded through a ValueOutput.
	private static JsonObject blockEntityComponentKeys() {
		final JsonObject result = new JsonObject();
		for (final BlockEntityType<?> type : sortedByKey(BuiltInRegistries.BLOCK_ENTITY_TYPE)) {
			BlockState valid = null;
			for (final Block block : sortedByKey(BuiltInRegistries.BLOCK)) {
				if (type.isValid(block.defaultBlockState())) {
					valid = block.defaultBlockState();
					break;
				}
			}
			if (valid == null) {
				throw new IllegalStateException("no valid block for " + BuiltInRegistries.BLOCK_ENTITY_TYPE.getKey(type));
			}
			final JsonArray keys = new JsonArray();
			final InvocationHandler handler = (proxy, method, args) -> {
				if (method.getName().equals("discard")) {
					keys.add((String) args[0]);
					return null;
				}
				throw new UnsupportedOperationException("removeComponentsFromTag called ValueOutput." + method.getName());
			};
			final ValueOutput output = (ValueOutput) Proxy.newProxyInstance(ValueOutput.class.getClassLoader(), new Class<?>[]{ValueOutput.class}, handler);
			type.create(BlockPos.ZERO, valid).removeComponentsFromTag(output);
			result.add(BuiltInRegistries.BLOCK_ENTITY_TYPE.getKey(type).toString(), keys);
		}
		return result;
	}

	// offsetDependent reports whether a shape of state moves with
	// getOffset(pos): it differs at a position with a different offset.
	private static boolean offsetDependent(final BlockState state, final java.util.function.BiFunction<BlockState, BlockPos, VoxelShape> shape) {
		if (!state.hasOffsetFunction()) {
			return false;
		}
		final Vec3 origin = state.getOffset(BlockPos.ZERO);
		for (int x = 1; x < 64; x++) {
			final BlockPos probe = new BlockPos(x, 0, 0);
			if (!state.getOffset(probe).equals(origin)) {
				return !shape.apply(state, BlockPos.ZERO).toAabbs().equals(shape.apply(state, probe).toAabbs());
			}
		}
		return false;
	}

	// withoutOffset moves a shape taken at BlockPos.ZERO back by that
	// position's offset.
	private static VoxelShape withoutOffset(final BlockState state, final VoxelShape shape) {
		final Vec3 offset = state.getOffset(BlockPos.ZERO);
		return shape.move(-offset.x, -offset.y, -offset.z);
	}

	// invokeFloat calls a protected float getter of BlockBehaviour on block.
	private static float invokeFloat(final Block block, final String name) {
		try {
			final Method method = BlockBehaviour.class.getDeclaredMethod(name);
			method.setAccessible(true);
			return (float) method.invoke(block);
		} catch (final ReflectiveOperationException e) {
			throw new IllegalStateException(name, e);
		}
	}

	private static int shapeIndexOf(final VoxelShape shape, final List<JsonArray> table, final List<JsonArray> coordinateTable, final Map<String, Integer> index) {
		final JsonArray boxes = new JsonArray();
		final StringBuilder key = new StringBuilder();
		for (final AABB b : shape.toAabbs()) {
			final JsonArray box = new JsonArray();
			for (final double d : new double[]{b.minX, b.minY, b.minZ, b.maxX, b.maxY, b.maxZ}) {
				box.add(d);
			}
			boxes.add(box);
			key.append(box).append('|');
		}
		final JsonArray coordinates = new JsonArray();
		for (final Direction.Axis axis : Direction.Axis.values()) {
			final JsonArray coords = new JsonArray();
			for (final double coord : shape.getCoords(axis)) {
				coords.add(coord);
			}
			coordinates.add(coords);
		}
		key.append(coordinates);
		final Integer existing = index.get(key.toString());
		if (existing != null) {
			return existing;
		}
		final int id = table.size();
		table.add(boxes);
		coordinateTable.add(coordinates);
		index.put(key.toString(), id);
		return id;
	}

	@SuppressWarnings({"unchecked", "rawtypes"})
	private static String valueName(final BlockState state, final Property prop) {
		return prop.getName(state.getValue(prop));
	}

	// entities: hitbox width/height, eye height, mob category, client tracking
	// range, update interval and delta tracking (ServerEntity).
	private static JsonObject entities(final RegistryAccess access) throws ReflectiveOperationException {
		final Map<EntityType<?>, Class<?>> classes = entityClasses();
		final JsonObject root = new JsonObject();
		for (final EntityType<?> type : sortedByKey(BuiltInRegistries.ENTITY_TYPE)) {
			final EntityDimensions dim = type.getDimensions();
			final JsonObject obj = new JsonObject();
			obj.addProperty("protocolId", BuiltInRegistries.ENTITY_TYPE.getId(type));
			obj.addProperty("width", round(dim.width()));
			obj.addProperty("height", round(dim.height()));
			obj.addProperty("eyeHeight", round(dim.eyeHeight()));
			obj.addProperty("category", type.getCategory().getName());
			obj.addProperty("trackingRange", type.clientTrackingRange());
			// ChunkMap.addEntity: UpdateInterval.NEVER (0 here) when the type has none
			obj.addProperty("updateInterval", type.hasUpdateInterval() ? type.updateInterval() : 0);
			obj.addProperty("trackDeltas", type.trackDeltas());
			obj.addProperty("steppedInterpolation", steppedInterpolation(classes.get(type)));
			// EntityType.getDefaultLootTable; "" for noLootTable types
			obj.addProperty("lootTable", type.getDefaultLootTable().map(k -> k.identifier().toString()).orElse(""));
			// EntityType.canSerialize (false for noSave types)
			obj.addProperty("canSerialize", type.canSerialize());
			obj.add("passengerAttachments", attachmentPoints(dim, EntityAttachment.PASSENGER));
			obj.add("vehicleAttachments", attachmentPoints(dim, EntityAttachment.VEHICLE));
			obj.add("metadataDefaults", metadataDefaults(classes.get(type), access));
			root.add(BuiltInRegistries.ENTITY_TYPE.getKey(type).toString(), obj);
		}
		return root;
	}

	// attachmentPoints are the unrotated EntityAttachments points of one
	// attachment kind (the fallback point when the type defines none).
	private static JsonArray attachmentPoints(final EntityDimensions dim, final EntityAttachment attachment) {
		final JsonArray points = new JsonArray();
		for (int i = 0; ; i++) {
			final Vec3 point = dim.attachments().getNullable(attachment, i, 0.0F);
			if (point == null) {
				return points;
			}
			final JsonArray xyz = new JsonArray();
			xyz.add(round(point.x));
			xyz.add(round(point.y));
			xyz.add(round(point.z));
			points.add(xyz);
		}
	}

	// steppedInterpolation reports entities whose createInterpolationHandler is
	// LivingEntity's (SteppedInterpolationHandler.create): on the server their
	// movement is tracked as SteppedInterpolationTracker paths.
	private static boolean steppedInterpolation(final Class<?> cls) {
		for (Class<?> c = cls; c != null; c = c.getSuperclass()) {
			try {
				c.getDeclaredMethod("createInterpolationHandler");
				return c == net.minecraft.world.entity.LivingEntity.class;
			} catch (final NoSuchMethodException e) {
				// inherited: keep walking up
			}
		}
		return false;
	}

	// entityClasses maps each type to the class in its EntityTypes field's generic
	// parameter (EntityType.getBaseClass is just Entity). Player is abstract; the
	// server instantiates ServerPlayer.
	private static Map<EntityType<?>, Class<?>> entityClasses() throws IllegalAccessException {
		final Map<EntityType<?>, Class<?>> classes = new HashMap<>();
		for (final Field field : EntityTypes.class.getFields()) {
			if (Modifier.isStatic(field.getModifiers()) && field.getType() == EntityType.class
				&& field.getGenericType() instanceof ParameterizedType parameterized
				&& parameterized.getActualTypeArguments()[0] instanceof Class<?> cls) {
				classes.put((EntityType<?>) field.get(null), cls == Player.class ? ServerPlayer.class : cls);
			}
		}
		return classes;
	}

	// metadataDefaults: every SynchedEntityData item's defined (initial) value, the
	// baseline ServerEntity compares against (getNonDefaultValues). The entity is
	// allocated without running its constructor; only the Entity constructor's
	// defines and defineSynchedData run, against a level carrying just the world
	// registries (variant defaults) and a seeded random.
	@SuppressWarnings("unchecked")
	private static JsonArray metadataDefaults(final Class<?> cls, final RegistryAccess access) throws ReflectiveOperationException {
		final Entity entity = (Entity) UNSAFE.allocateInstance(cls);
		final Level level = (Level) UNSAFE.allocateInstance(ServerLevel.class);
		putField(Level.class, "registryAccess", level, access);
		putField(Entity.class, "level", entity, level);
		putField(Entity.class, "random", entity, RandomSource.create(0L));
		final SynchedEntityData.Builder builder = new SynchedEntityData.Builder(entity);
		builder.define(entityAccessor("DATA_SHARED_FLAGS_ID"), (byte) 0);
		builder.define(entityAccessor("DATA_AIR_SUPPLY_ID"), entity.getMaxAirSupply());
		builder.define(entityAccessor("DATA_CUSTOM_NAME_VISIBLE"), false);
		builder.define(entityAccessor("DATA_CUSTOM_NAME"), Optional.empty());
		builder.define(entityAccessor("DATA_SILENT"), false);
		builder.define(entityAccessor("DATA_NO_GRAVITY"), false);
		builder.define(entityAccessor("DATA_POSE"), Pose.STANDING);
		builder.define(entityAccessor("DATA_TICKS_FROZEN"), 0);
		DEFINE_SYNCHED_DATA.invoke(entity, builder);
		final SynchedEntityData data = builder.build();
		final Field itemsField = SynchedEntityData.class.getDeclaredField("itemsById");
		itemsField.setAccessible(true);
		final JsonArray result = new JsonArray();
		for (final SynchedEntityData.DataItem<?> item : (SynchedEntityData.DataItem<?>[]) itemsField.get(data)) {
			final SynchedEntityData.DataValue<Object> value = (SynchedEntityData.DataValue<Object>) item.value();
			final RegistryFriendlyByteBuf buf = new RegistryFriendlyByteBuf(Unpooled.buffer(), access);
			value.serializer().codec().encode(buf, value.value());
			final byte[] bytes = new byte[buf.readableBytes()];
			buf.readBytes(bytes);
			final JsonObject entry = new JsonObject();
			entry.addProperty("index", value.id());
			entry.addProperty("serializer", EntityDataSerializers.getSerializedId(value.serializer()));
			entry.addProperty("data", HexFormat.of().formatHex(bytes));
			result.add(entry);
		}
		return result;
	}

	@SuppressWarnings("unchecked")
	private static <T> EntityDataAccessor<T> entityAccessor(final String name) throws ReflectiveOperationException {
		final Field field = Entity.class.getDeclaredField(name);
		field.setAccessible(true);
		return (EntityDataAccessor<T>) field.get(null);
	}

	private static void putField(final Class<?> owner, final String name, final Object target, final Object value) throws NoSuchFieldException {
		UNSAFE.putObject(target, UNSAFE.objectFieldOffset(owner.getDeclaredField(name)), value);
	}

	// worldRegistries: the composite registry access a new world loads from the vanilla datapack
	// (WorldLoader): static registries with their tags plus every datapack registry.
	private static RegistryAccess.Frozen worldRegistries(final PackRepository packs) {
		try (var resources = new MultiPackResourceManager(PackType.SERVER_DATA, packs.openAllSelected())) {
			final LayeredRegistryAccess<RegistryLayer> initialLayers = RegistryLayer.createRegistryAccess();
			final List<Registry.PendingTags<?>> staticTags = TagLoader.loadTagsForExistingRegistries(resources, initialLayers.getLayer(RegistryLayer.STATIC));
			final List<HolderLookup.RegistryLookup<?>> context = TagLoader.buildUpdatedLookups(initialLayers.getAccessForLoading(RegistryLayer.WORLD), staticTags);
			final RegistryAccess.Frozen world = RegistryDataLoader.load(resources, context, RegistryDataLoader.WORLD_REGISTRIES, Runnable::run).join();
			return initialLayers.replaceFrom(RegistryLayer.WORLD, world).compositeAccess();
		}
	}

	// registry_network: every synchronized registry, in RegistryDataLoader.SYNCHRONIZED_REGISTRIES
	// order, loaded from the vanilla datapack exactly like WorldLoader does for a new world and
	// encoded the way SynchronizeRegistriesTask packs them for a client that knows no packs: the
	// listed element codec through the composite registry ops over NbtOps, entries in registry
	// id order. Each element is the base64 of its network NBT (NbtIo.writeAnyTag), so tag types
	// survive exactly. Compound key order is canonicalized (see canonical).
	private static JsonArray registryNetwork(final RegistryAccess.Frozen composite) {
		final DynamicOps<Tag> ops = composite.createSerializationContext(NbtOps.INSTANCE);
		final JsonArray result = new JsonArray();
		for (final RegistryDataLoader.RegistryData<?> data : RegistryDataLoader.SYNCHRONIZED_REGISTRIES) {
			result.add(networkRegistry(ops, composite, data));
		}
		return result;
	}

	private static <T> JsonObject networkRegistry(final DynamicOps<Tag> ops, final RegistryAccess access, final RegistryDataLoader.RegistryData<T> data) {
		final Registry<T> registry = access.lookupOrThrow(data.key());
		final JsonArray entries = new JsonArray();
		registry.listElements().forEach(element -> {
			final Tag tag = data.elementCodec().encodeStart(ops, element.value())
				.getOrThrow(s -> new IllegalArgumentException("failed to serialize " + element.key() + ": " + s));
			final ByteArrayOutputStream bytes = new ByteArrayOutputStream();
			try (final DataOutputStream output = new DataOutputStream(bytes)) {
				NbtIo.writeAnyTag(canonical(tag), output);
			} catch (final IOException exception) {
				throw new UncheckedIOException(exception);
			}
			final JsonObject entry = new JsonObject();
			entry.addProperty("id", element.key().identifier().toString());
			entry.addProperty("nbt", Base64.getEncoder().encodeToString(bytes.toByteArray()));
			entries.add(entry);
		});
		final JsonObject obj = new JsonObject();
		obj.addProperty("registry", data.key().identifier().toString());
		obj.add("entries", entries);
		return obj;
	}

	// canonical rebuilds tag with every compound filled in sorted key order. CompoundTag is a
	// HashMap, and some codecs encode identity-hashed maps, so vanilla's own key order varies
	// between runs; key order carries no meaning, and a fixed insertion order keeps the dump
	// deterministic.
	private static Tag canonical(final Tag tag) {
		if (tag instanceof CompoundTag compound) {
			final CompoundTag copy = new CompoundTag();
			compound.keySet().stream().sorted().forEach(key -> copy.put(key, canonical(compound.get(key))));
			return copy;
		}
		if (tag instanceof ListTag list) {
			final ListTag copy = new ListTag();
			list.forEach(element -> copy.add(canonical(element)));
			return copy;
		}
		return tag;
	}

	// registries: every built-in registry -> { entry name: protocol id }. (synchronized
	// datapack registries such as biomes come from registry_network.json.)
	private static JsonObject registries() {
		final JsonObject root = new JsonObject();
		final TreeMap<String, JsonObject> byName = new TreeMap<>();
		for (final Registry<?> reg : BuiltInRegistries.REGISTRY) {
			byName.put(reg.key().identifier().toString(), registryEntries(reg));
		}
		byName.forEach(root::add);
		return root;
	}

	@SuppressWarnings({"unchecked", "rawtypes"})
	private static JsonObject registryEntries(final Registry reg) {
		final TreeMap<Integer, String> byId = new TreeMap<>();
		for (final Object value : reg) {
			final Identifier key = reg.getKey(value);
			if (key != null) {
				byId.put(reg.getId(value), key.toString());
			}
		}
		final JsonObject entries = new JsonObject();
		byId.forEach((id, name) -> entries.addProperty(name, id));
		return entries;
	}

	// --- helpers ---

	private static sun.misc.Unsafe unsafe() {
		try {
			final Field field = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
			field.setAccessible(true);
			return (sun.misc.Unsafe) field.get(null);
		} catch (final ReflectiveOperationException exception) {
			throw new ExceptionInInitializerError(exception);
		}
	}

	private static Method defineSynchedDataMethod() {
		try {
			final Method method = Entity.class.getDeclaredMethod("defineSynchedData", SynchedEntityData.Builder.class);
			method.setAccessible(true);
			return method;
		} catch (final ReflectiveOperationException exception) {
			throw new ExceptionInInitializerError(exception);
		}
	}

	private static Method fireOddsMethod(final String name) {
		try {
			final Method method = FireBlock.class.getDeclaredMethod(name, BlockState.class);
			method.setAccessible(true);
			return method;
		} catch (final ReflectiveOperationException exception) {
			throw new ExceptionInInitializerError(exception);
		}
	}

	private static int fireOdds(final Method method, final BlockState state) {
		try {
			return (int) method.invoke(Blocks.FIRE, state);
		} catch (final ReflectiveOperationException exception) {
			throw new IllegalStateException("cannot inspect fire odds", exception);
		}
	}

	private static <T> List<T> sortedByKey(final Registry<T> reg) {
		final List<T> list = new ArrayList<>();
		reg.forEach(list::add);
		list.sort(Comparator.comparing(v -> reg.getKey(v).toString()));
		return list;
	}

	private static double round(final double d) {
		return Math.round(d * 1.0e6) / 1.0e6;
	}

	private static void write(final Path dir, final String name, final JsonElement json) throws Exception {
		try (final Writer w = Files.newBufferedWriter(dir.resolve(name), StandardCharsets.UTF_8)) {
			GSON.toJson(json, w);
		}
	}
}

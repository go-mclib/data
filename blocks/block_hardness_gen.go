// Code generated for Minecraft 26.4 (Protocol 778); DO NOT EDIT.

package blocks

// Hardness returns the destroy time (hardness) for a block by registry name.
// Returns -1 for unbreakable blocks, 0 for instant break, -2 if not found.
func Hardness(name string) float32 {
	v, ok := blockHardness[name]
	if !ok {
		return -2
	}
	return v
}

// RequiresCorrectTool returns whether the block needs the correct tool to mine at full speed.
func RequiresCorrectTool(name string) bool {
	return blockRequiresCorrectTool[name]
}

var blockHardness = map[string]float32{
	"minecraft:acacia_button":                       0.5,
	"minecraft:acacia_door":                         3.0,
	"minecraft:acacia_fence":                        2.0,
	"minecraft:acacia_fence_gate":                   2.0,
	"minecraft:acacia_hanging_sign":                 1.0,
	"minecraft:acacia_leaves":                       0.2,
	"minecraft:acacia_log":                          2.0,
	"minecraft:acacia_planks":                       2.0,
	"minecraft:acacia_pressure_plate":               0.5,
	"minecraft:acacia_sapling":                      0.0,
	"minecraft:acacia_shelf":                        2.0,
	"minecraft:acacia_sign":                         1.0,
	"minecraft:acacia_slab":                         2.0,
	"minecraft:acacia_stairs":                       2.0,
	"minecraft:acacia_trapdoor":                     3.0,
	"minecraft:acacia_wall_hanging_sign":            1.0,
	"minecraft:acacia_wall_sign":                    1.0,
	"minecraft:acacia_wood":                         2.0,
	"minecraft:activator_rail":                      0.7,
	"minecraft:air":                                 0.0,
	"minecraft:allium":                              0.0,
	"minecraft:amethyst_block":                      1.5,
	"minecraft:amethyst_cluster":                    1.5,
	"minecraft:ancient_debris":                      30.0,
	"minecraft:andesite":                            1.5,
	"minecraft:andesite_slab":                       1.5,
	"minecraft:andesite_stairs":                     1.5,
	"minecraft:andesite_wall":                       1.5,
	"minecraft:anvil":                               5.0,
	"minecraft:attached_melon_stem":                 0.0,
	"minecraft:attached_pumpkin_stem":               0.0,
	"minecraft:azalea":                              0.0,
	"minecraft:azalea_leaves":                       0.2,
	"minecraft:azure_bluet":                         0.0,
	"minecraft:bamboo":                              1.0,
	"minecraft:bamboo_block":                        2.0,
	"minecraft:bamboo_button":                       0.5,
	"minecraft:bamboo_door":                         3.0,
	"minecraft:bamboo_fence":                        2.0,
	"minecraft:bamboo_fence_gate":                   2.0,
	"minecraft:bamboo_hanging_sign":                 1.0,
	"minecraft:bamboo_mosaic":                       2.0,
	"minecraft:bamboo_mosaic_slab":                  2.0,
	"minecraft:bamboo_mosaic_stairs":                2.0,
	"minecraft:bamboo_planks":                       2.0,
	"minecraft:bamboo_pressure_plate":               0.5,
	"minecraft:bamboo_sapling":                      1.0,
	"minecraft:bamboo_shelf":                        2.0,
	"minecraft:bamboo_sign":                         1.0,
	"minecraft:bamboo_slab":                         2.0,
	"minecraft:bamboo_stairs":                       2.0,
	"minecraft:bamboo_trapdoor":                     3.0,
	"minecraft:bamboo_wall_hanging_sign":            1.0,
	"minecraft:bamboo_wall_sign":                    1.0,
	"minecraft:barrel":                              2.5,
	"minecraft:barrier":                             -1.0,
	"minecraft:basalt":                              1.25,
	"minecraft:beacon":                              3.0,
	"minecraft:bedrock":                             -1.0,
	"minecraft:bee_nest":                            0.3,
	"minecraft:beehive":                             0.6,
	"minecraft:beetroots":                           0.0,
	"minecraft:bell":                                5.0,
	"minecraft:big_dripleaf":                        0.1,
	"minecraft:big_dripleaf_stem":                   0.1,
	"minecraft:birch_button":                        0.5,
	"minecraft:birch_door":                          3.0,
	"minecraft:birch_fence":                         2.0,
	"minecraft:birch_fence_gate":                    2.0,
	"minecraft:birch_hanging_sign":                  1.0,
	"minecraft:birch_leaves":                        0.2,
	"minecraft:birch_log":                           2.0,
	"minecraft:birch_planks":                        2.0,
	"minecraft:birch_pressure_plate":                0.5,
	"minecraft:birch_sapling":                       0.0,
	"minecraft:birch_shelf":                         2.0,
	"minecraft:birch_sign":                          1.0,
	"minecraft:birch_slab":                          2.0,
	"minecraft:birch_stairs":                        2.0,
	"minecraft:birch_trapdoor":                      3.0,
	"minecraft:birch_wall_hanging_sign":             1.0,
	"minecraft:birch_wall_sign":                     1.0,
	"minecraft:birch_wood":                          2.0,
	"minecraft:black_banner":                        1.0,
	"minecraft:black_bed":                           0.2,
	"minecraft:black_candle":                        0.1,
	"minecraft:black_candle_cake":                   0.5,
	"minecraft:black_carpet":                        0.1,
	"minecraft:black_concrete":                      1.8,
	"minecraft:black_concrete_powder":               0.5,
	"minecraft:black_concrete_slab":                 1.8,
	"minecraft:black_concrete_stairs":               1.8,
	"minecraft:black_glazed_terracotta":             1.4,
	"minecraft:black_shulker_box":                   2.0,
	"minecraft:black_stained_glass":                 0.3,
	"minecraft:black_stained_glass_pane":            0.3,
	"minecraft:black_terracotta":                    1.25,
	"minecraft:black_wall_banner":                   1.0,
	"minecraft:black_wool":                          0.8,
	"minecraft:black_wool_slab":                     0.8,
	"minecraft:black_wool_stairs":                   0.8,
	"minecraft:blackstone":                          1.5,
	"minecraft:blackstone_slab":                     2.0,
	"minecraft:blackstone_stairs":                   1.5,
	"minecraft:blackstone_wall":                     1.5,
	"minecraft:blast_furnace":                       3.5,
	"minecraft:blue_banner":                         1.0,
	"minecraft:blue_bed":                            0.2,
	"minecraft:blue_candle":                         0.1,
	"minecraft:blue_candle_cake":                    0.5,
	"minecraft:blue_carpet":                         0.1,
	"minecraft:blue_concrete":                       1.8,
	"minecraft:blue_concrete_powder":                0.5,
	"minecraft:blue_concrete_slab":                  1.8,
	"minecraft:blue_concrete_stairs":                1.8,
	"minecraft:blue_glazed_terracotta":              1.4,
	"minecraft:blue_ice":                            2.8,
	"minecraft:blue_orchid":                         0.0,
	"minecraft:blue_shulker_box":                    2.0,
	"minecraft:blue_stained_glass":                  0.3,
	"minecraft:blue_stained_glass_pane":             0.3,
	"minecraft:blue_terracotta":                     1.25,
	"minecraft:blue_wall_banner":                    1.0,
	"minecraft:blue_wool":                           0.8,
	"minecraft:blue_wool_slab":                      0.8,
	"minecraft:blue_wool_stairs":                    0.8,
	"minecraft:bone_block":                          2.0,
	"minecraft:bookshelf":                           1.5,
	"minecraft:brain_coral":                         0.0,
	"minecraft:brain_coral_block":                   1.5,
	"minecraft:brain_coral_fan":                     0.0,
	"minecraft:brain_coral_wall_fan":                0.0,
	"minecraft:brewing_stand":                       0.5,
	"minecraft:brick_slab":                          2.0,
	"minecraft:brick_stairs":                        2.0,
	"minecraft:brick_wall":                          2.0,
	"minecraft:bricks":                              2.0,
	"minecraft:brittle_ice":                         0.5,
	"minecraft:brown_banner":                        1.0,
	"minecraft:brown_bed":                           0.2,
	"minecraft:brown_candle":                        0.1,
	"minecraft:brown_candle_cake":                   0.5,
	"minecraft:brown_carpet":                        0.1,
	"minecraft:brown_concrete":                      1.8,
	"minecraft:brown_concrete_powder":               0.5,
	"minecraft:brown_concrete_slab":                 1.8,
	"minecraft:brown_concrete_stairs":               1.8,
	"minecraft:brown_glazed_terracotta":             1.4,
	"minecraft:brown_mushroom":                      0.0,
	"minecraft:brown_mushroom_block":                0.2,
	"minecraft:brown_shulker_box":                   2.0,
	"minecraft:brown_stained_glass":                 0.3,
	"minecraft:brown_stained_glass_pane":            0.3,
	"minecraft:brown_terracotta":                    1.25,
	"minecraft:brown_wall_banner":                   1.0,
	"minecraft:brown_wool":                          0.8,
	"minecraft:brown_wool_slab":                     0.8,
	"minecraft:brown_wool_stairs":                   0.8,
	"minecraft:bubble_column":                       0.0,
	"minecraft:bubble_coral":                        0.0,
	"minecraft:bubble_coral_block":                  1.5,
	"minecraft:bubble_coral_fan":                    0.0,
	"minecraft:bubble_coral_wall_fan":               0.0,
	"minecraft:budding_amethyst":                    1.5,
	"minecraft:bush":                                0.0,
	"minecraft:cactus":                              0.4,
	"minecraft:cactus_flower":                       0.0,
	"minecraft:cake":                                0.5,
	"minecraft:calcite":                             0.75,
	"minecraft:calcite_pillar":                      0.75,
	"minecraft:calcite_slab":                        0.75,
	"minecraft:calcite_stairs":                      0.75,
	"minecraft:calcite_wall":                        0.75,
	"minecraft:calibrated_sculk_sensor":             1.5,
	"minecraft:campfire":                            2.0,
	"minecraft:candle":                              0.1,
	"minecraft:candle_cake":                         0.5,
	"minecraft:carrots":                             0.0,
	"minecraft:cartography_table":                   2.5,
	"minecraft:carved_pumpkin":                      1.0,
	"minecraft:cauldron":                            2.0,
	"minecraft:cave_air":                            0.0,
	"minecraft:cave_vines":                          0.0,
	"minecraft:cave_vines_plant":                    0.0,
	"minecraft:chain_command_block":                 -1.0,
	"minecraft:cherry_button":                       0.5,
	"minecraft:cherry_door":                         3.0,
	"minecraft:cherry_fence":                        2.0,
	"minecraft:cherry_fence_gate":                   2.0,
	"minecraft:cherry_hanging_sign":                 1.0,
	"minecraft:cherry_leaves":                       0.2,
	"minecraft:cherry_log":                          2.0,
	"minecraft:cherry_planks":                       2.0,
	"minecraft:cherry_pressure_plate":               0.5,
	"minecraft:cherry_sapling":                      0.0,
	"minecraft:cherry_shelf":                        2.0,
	"minecraft:cherry_sign":                         1.0,
	"minecraft:cherry_slab":                         2.0,
	"minecraft:cherry_stairs":                       2.0,
	"minecraft:cherry_trapdoor":                     3.0,
	"minecraft:cherry_wall_hanging_sign":            1.0,
	"minecraft:cherry_wall_sign":                    1.0,
	"minecraft:cherry_wood":                         2.0,
	"minecraft:chest":                               2.5,
	"minecraft:chipped_anvil":                       5.0,
	"minecraft:chiseled_bookshelf":                  1.5,
	"minecraft:chiseled_cinnabar":                   1.5,
	"minecraft:chiseled_copper":                     3.0,
	"minecraft:chiseled_deepslate":                  3.5,
	"minecraft:chiseled_nether_bricks":              2.0,
	"minecraft:chiseled_packed_ice":                 0.5,
	"minecraft:chiseled_polished_blackstone":        1.5,
	"minecraft:chiseled_quartz_block":               0.8,
	"minecraft:chiseled_red_sandstone":              0.8,
	"minecraft:chiseled_resin_bricks":               1.5,
	"minecraft:chiseled_sandstone":                  0.8,
	"minecraft:chiseled_soulshale":                  2.0,
	"minecraft:chiseled_stone_bricks":               1.5,
	"minecraft:chiseled_sulfur":                     1.5,
	"minecraft:chiseled_tuff":                       1.5,
	"minecraft:chiseled_tuff_bricks":                1.5,
	"minecraft:chorus_flower":                       0.4,
	"minecraft:chorus_plant":                        0.4,
	"minecraft:cinnabar":                            1.5,
	"minecraft:cinnabar_brick_slab":                 1.5,
	"minecraft:cinnabar_brick_stairs":               1.5,
	"minecraft:cinnabar_brick_wall":                 1.5,
	"minecraft:cinnabar_bricks":                     1.5,
	"minecraft:cinnabar_slab":                       1.5,
	"minecraft:cinnabar_stairs":                     1.5,
	"minecraft:cinnabar_wall":                       1.5,
	"minecraft:clay":                                0.6,
	"minecraft:closed_eyeblossom":                   0.0,
	"minecraft:coal_block":                          5.0,
	"minecraft:coal_ore":                            3.0,
	"minecraft:coarse_dirt":                         0.5,
	"minecraft:cobbled_deepslate":                   3.5,
	"minecraft:cobbled_deepslate_slab":              3.5,
	"minecraft:cobbled_deepslate_stairs":            3.5,
	"minecraft:cobbled_deepslate_wall":              3.5,
	"minecraft:cobblestone":                         2.0,
	"minecraft:cobblestone_slab":                    2.0,
	"minecraft:cobblestone_stairs":                  2.0,
	"minecraft:cobblestone_wall":                    2.0,
	"minecraft:cobweb":                              4.0,
	"minecraft:cocoa":                               0.2,
	"minecraft:command_block":                       -1.0,
	"minecraft:comparator":                          0.0,
	"minecraft:composter":                           0.6,
	"minecraft:conduit":                             3.0,
	"minecraft:copper_bars":                         5.0,
	"minecraft:copper_block":                        3.0,
	"minecraft:copper_bulb":                         3.0,
	"minecraft:copper_chain":                        5.0,
	"minecraft:copper_chest":                        3.0,
	"minecraft:copper_door":                         3.0,
	"minecraft:copper_golem_statue":                 3.0,
	"minecraft:copper_grate":                        3.0,
	"minecraft:copper_lantern":                      3.5,
	"minecraft:copper_ore":                          3.0,
	"minecraft:copper_torch":                        0.0,
	"minecraft:copper_trapdoor":                     3.0,
	"minecraft:copper_wall_torch":                   0.0,
	"minecraft:cornflower":                          0.0,
	"minecraft:cracked_deepslate_bricks":            3.5,
	"minecraft:cracked_deepslate_tiles":             3.5,
	"minecraft:cracked_nether_bricks":               2.0,
	"minecraft:cracked_polished_blackstone_bricks":  1.5,
	"minecraft:cracked_stone_bricks":                1.5,
	"minecraft:crafter":                             1.5,
	"minecraft:crafting_table":                      2.5,
	"minecraft:creaking_heart":                      10.0,
	"minecraft:creeper_head":                        1.0,
	"minecraft:creeper_wall_head":                   1.0,
	"minecraft:crimson_button":                      0.5,
	"minecraft:crimson_door":                        3.0,
	"minecraft:crimson_fence":                       2.0,
	"minecraft:crimson_fence_gate":                  2.0,
	"minecraft:crimson_fungus":                      0.0,
	"minecraft:crimson_hanging_sign":                1.0,
	"minecraft:crimson_hyphae":                      2.0,
	"minecraft:crimson_nylium":                      0.4,
	"minecraft:crimson_planks":                      2.0,
	"minecraft:crimson_pressure_plate":              0.5,
	"minecraft:crimson_roots":                       0.0,
	"minecraft:crimson_shelf":                       2.0,
	"minecraft:crimson_sign":                        1.0,
	"minecraft:crimson_slab":                        2.0,
	"minecraft:crimson_stairs":                      2.0,
	"minecraft:crimson_stem":                        2.0,
	"minecraft:crimson_trapdoor":                    3.0,
	"minecraft:crimson_wall_hanging_sign":           1.0,
	"minecraft:crimson_wall_sign":                   1.0,
	"minecraft:crying_obsidian":                     50.0,
	"minecraft:cut_copper":                          3.0,
	"minecraft:cut_copper_slab":                     3.0,
	"minecraft:cut_copper_stairs":                   3.0,
	"minecraft:cut_red_sandstone":                   0.8,
	"minecraft:cut_red_sandstone_slab":              2.0,
	"minecraft:cut_sandstone":                       0.8,
	"minecraft:cut_sandstone_slab":                  2.0,
	"minecraft:cyan_banner":                         1.0,
	"minecraft:cyan_bed":                            0.2,
	"minecraft:cyan_candle":                         0.1,
	"minecraft:cyan_candle_cake":                    0.5,
	"minecraft:cyan_carpet":                         0.1,
	"minecraft:cyan_concrete":                       1.8,
	"minecraft:cyan_concrete_powder":                0.5,
	"minecraft:cyan_concrete_slab":                  1.8,
	"minecraft:cyan_concrete_stairs":                1.8,
	"minecraft:cyan_glazed_terracotta":              1.4,
	"minecraft:cyan_shulker_box":                    2.0,
	"minecraft:cyan_stained_glass":                  0.3,
	"minecraft:cyan_stained_glass_pane":             0.3,
	"minecraft:cyan_terracotta":                     1.25,
	"minecraft:cyan_wall_banner":                    1.0,
	"minecraft:cyan_wool":                           0.8,
	"minecraft:cyan_wool_slab":                      0.8,
	"minecraft:cyan_wool_stairs":                    0.8,
	"minecraft:damaged_anvil":                       5.0,
	"minecraft:dandelion":                           0.0,
	"minecraft:dark_oak_button":                     0.5,
	"minecraft:dark_oak_door":                       3.0,
	"minecraft:dark_oak_fence":                      2.0,
	"minecraft:dark_oak_fence_gate":                 2.0,
	"minecraft:dark_oak_hanging_sign":               1.0,
	"minecraft:dark_oak_leaves":                     0.2,
	"minecraft:dark_oak_log":                        2.0,
	"minecraft:dark_oak_planks":                     2.0,
	"minecraft:dark_oak_pressure_plate":             0.5,
	"minecraft:dark_oak_sapling":                    0.0,
	"minecraft:dark_oak_shelf":                      2.0,
	"minecraft:dark_oak_sign":                       1.0,
	"minecraft:dark_oak_slab":                       2.0,
	"minecraft:dark_oak_stairs":                     2.0,
	"minecraft:dark_oak_trapdoor":                   3.0,
	"minecraft:dark_oak_wall_hanging_sign":          1.0,
	"minecraft:dark_oak_wall_sign":                  1.0,
	"minecraft:dark_oak_wood":                       2.0,
	"minecraft:dark_prismarine":                     1.5,
	"minecraft:dark_prismarine_slab":                1.5,
	"minecraft:dark_prismarine_stairs":              1.5,
	"minecraft:daylight_detector":                   0.2,
	"minecraft:dead_brain_coral":                    0.0,
	"minecraft:dead_brain_coral_block":              1.5,
	"minecraft:dead_brain_coral_fan":                0.0,
	"minecraft:dead_brain_coral_wall_fan":           0.0,
	"minecraft:dead_bubble_coral":                   0.0,
	"minecraft:dead_bubble_coral_block":             1.5,
	"minecraft:dead_bubble_coral_fan":               0.0,
	"minecraft:dead_bubble_coral_wall_fan":          0.0,
	"minecraft:dead_bush":                           0.0,
	"minecraft:dead_fire_coral":                     0.0,
	"minecraft:dead_fire_coral_block":               1.5,
	"minecraft:dead_fire_coral_fan":                 0.0,
	"minecraft:dead_fire_coral_wall_fan":            0.0,
	"minecraft:dead_horn_coral":                     0.0,
	"minecraft:dead_horn_coral_block":               1.5,
	"minecraft:dead_horn_coral_fan":                 0.0,
	"minecraft:dead_horn_coral_wall_fan":            0.0,
	"minecraft:dead_tube_coral":                     0.0,
	"minecraft:dead_tube_coral_block":               1.5,
	"minecraft:dead_tube_coral_fan":                 0.0,
	"minecraft:dead_tube_coral_wall_fan":            0.0,
	"minecraft:decorated_pot":                       0.0,
	"minecraft:deepslate":                           3.0,
	"minecraft:deepslate_brick_slab":                3.5,
	"minecraft:deepslate_brick_stairs":              3.5,
	"minecraft:deepslate_brick_wall":                3.5,
	"minecraft:deepslate_bricks":                    3.5,
	"minecraft:deepslate_coal_ore":                  4.5,
	"minecraft:deepslate_copper_ore":                4.5,
	"minecraft:deepslate_diamond_ore":               4.5,
	"minecraft:deepslate_emerald_ore":               4.5,
	"minecraft:deepslate_gold_ore":                  4.5,
	"minecraft:deepslate_iron_ore":                  4.5,
	"minecraft:deepslate_lapis_ore":                 4.5,
	"minecraft:deepslate_redstone_ore":              4.5,
	"minecraft:deepslate_tile_slab":                 3.5,
	"minecraft:deepslate_tile_stairs":               3.5,
	"minecraft:deepslate_tile_wall":                 3.5,
	"minecraft:deepslate_tiles":                     3.5,
	"minecraft:detector_rail":                       0.7,
	"minecraft:diamond_block":                       5.0,
	"minecraft:diamond_ore":                         3.0,
	"minecraft:diorite":                             1.5,
	"minecraft:diorite_slab":                        1.5,
	"minecraft:diorite_stairs":                      1.5,
	"minecraft:diorite_wall":                        1.5,
	"minecraft:dirt":                                0.5,
	"minecraft:dirt_path":                           0.65,
	"minecraft:dispenser":                           3.5,
	"minecraft:dragon_egg":                          3.0,
	"minecraft:dragon_head":                         1.0,
	"minecraft:dragon_wall_head":                    1.0,
	"minecraft:dried_ghast":                         0.0,
	"minecraft:dried_kelp_block":                    0.5,
	"minecraft:dripstone_block":                     1.5,
	"minecraft:dropper":                             3.5,
	"minecraft:emerald_block":                       5.0,
	"minecraft:emerald_ore":                         3.0,
	"minecraft:enchanting_table":                    5.0,
	"minecraft:end_gateway":                         -1.0,
	"minecraft:end_portal":                          -1.0,
	"minecraft:end_portal_frame":                    -1.0,
	"minecraft:end_rod":                             0.0,
	"minecraft:end_stone":                           3.0,
	"minecraft:end_stone_brick_slab":                3.0,
	"minecraft:end_stone_brick_stairs":              3.0,
	"minecraft:end_stone_brick_wall":                3.0,
	"minecraft:end_stone_bricks":                    3.0,
	"minecraft:ender_chest":                         22.5,
	"minecraft:exposed_chiseled_copper":             3.0,
	"minecraft:exposed_copper":                      3.0,
	"minecraft:exposed_copper_bars":                 5.0,
	"minecraft:exposed_copper_bulb":                 3.0,
	"minecraft:exposed_copper_chain":                5.0,
	"minecraft:exposed_copper_chest":                3.0,
	"minecraft:exposed_copper_door":                 3.0,
	"minecraft:exposed_copper_golem_statue":         3.0,
	"minecraft:exposed_copper_grate":                3.0,
	"minecraft:exposed_copper_lantern":              3.5,
	"minecraft:exposed_copper_trapdoor":             3.0,
	"minecraft:exposed_cut_copper":                  3.0,
	"minecraft:exposed_cut_copper_slab":             3.0,
	"minecraft:exposed_cut_copper_stairs":           3.0,
	"minecraft:exposed_lightning_rod":               3.0,
	"minecraft:farmland":                            0.6,
	"minecraft:fern":                                0.0,
	"minecraft:fire":                                0.0,
	"minecraft:fire_coral":                          0.0,
	"minecraft:fire_coral_block":                    1.5,
	"minecraft:fire_coral_fan":                      0.0,
	"minecraft:fire_coral_wall_fan":                 0.0,
	"minecraft:firefly_bush":                        0.0,
	"minecraft:fletching_table":                     2.5,
	"minecraft:flower_pot":                          0.0,
	"minecraft:flowering_azalea":                    0.0,
	"minecraft:flowering_azalea_leaves":             0.2,
	"minecraft:frogspawn":                           0.0,
	"minecraft:frosted_ice":                         0.5,
	"minecraft:furnace":                             3.5,
	"minecraft:gilded_blackstone":                   1.5,
	"minecraft:glass":                               0.3,
	"minecraft:glass_pane":                          0.3,
	"minecraft:glow_lichen":                         0.2,
	"minecraft:glowstone":                           0.3,
	"minecraft:gold_block":                          3.0,
	"minecraft:gold_ore":                            3.0,
	"minecraft:golden_dandelion":                    0.0,
	"minecraft:granite":                             1.5,
	"minecraft:granite_slab":                        1.5,
	"minecraft:granite_stairs":                      1.5,
	"minecraft:granite_wall":                        1.5,
	"minecraft:grass_block":                         0.6,
	"minecraft:gravel":                              0.6,
	"minecraft:gray_banner":                         1.0,
	"minecraft:gray_bed":                            0.2,
	"minecraft:gray_candle":                         0.1,
	"minecraft:gray_candle_cake":                    0.5,
	"minecraft:gray_carpet":                         0.1,
	"minecraft:gray_concrete":                       1.8,
	"minecraft:gray_concrete_powder":                0.5,
	"minecraft:gray_concrete_slab":                  1.8,
	"minecraft:gray_concrete_stairs":                1.8,
	"minecraft:gray_glazed_terracotta":              1.4,
	"minecraft:gray_shulker_box":                    2.0,
	"minecraft:gray_stained_glass":                  0.3,
	"minecraft:gray_stained_glass_pane":             0.3,
	"minecraft:gray_terracotta":                     1.25,
	"minecraft:gray_wall_banner":                    1.0,
	"minecraft:gray_wool":                           0.8,
	"minecraft:gray_wool_slab":                      0.8,
	"minecraft:gray_wool_stairs":                    0.8,
	"minecraft:green_banner":                        1.0,
	"minecraft:green_bed":                           0.2,
	"minecraft:green_candle":                        0.1,
	"minecraft:green_candle_cake":                   0.5,
	"minecraft:green_carpet":                        0.1,
	"minecraft:green_concrete":                      1.8,
	"minecraft:green_concrete_powder":               0.5,
	"minecraft:green_concrete_slab":                 1.8,
	"minecraft:green_concrete_stairs":               1.8,
	"minecraft:green_glazed_terracotta":             1.4,
	"minecraft:green_shulker_box":                   2.0,
	"minecraft:green_stained_glass":                 0.3,
	"minecraft:green_stained_glass_pane":            0.3,
	"minecraft:green_terracotta":                    1.25,
	"minecraft:green_wall_banner":                   1.0,
	"minecraft:green_wool":                          0.8,
	"minecraft:green_wool_slab":                     0.8,
	"minecraft:green_wool_stairs":                   0.8,
	"minecraft:grindstone":                          2.0,
	"minecraft:hanging_roots":                       0.0,
	"minecraft:hay_block":                           0.5,
	"minecraft:heavy_core":                          10.0,
	"minecraft:heavy_weighted_pressure_plate":       0.5,
	"minecraft:honey_block":                         0.0,
	"minecraft:honeycomb_block":                     0.6,
	"minecraft:hopper":                              3.0,
	"minecraft:horn_coral":                          0.0,
	"minecraft:horn_coral_block":                    1.5,
	"minecraft:horn_coral_fan":                      0.0,
	"minecraft:horn_coral_wall_fan":                 0.0,
	"minecraft:ice":                                 0.5,
	"minecraft:ice_crystal":                         1.5,
	"minecraft:icicle":                              0.5,
	"minecraft:infested_chiseled_stone_bricks":      0.75,
	"minecraft:infested_cobblestone":                1.0,
	"minecraft:infested_cracked_stone_bricks":       0.75,
	"minecraft:infested_deepslate":                  1.5,
	"minecraft:infested_mossy_stone_bricks":         0.75,
	"minecraft:infested_stone":                      0.75,
	"minecraft:infested_stone_bricks":               0.75,
	"minecraft:iron_bars":                           5.0,
	"minecraft:iron_block":                          5.0,
	"minecraft:iron_chain":                          5.0,
	"minecraft:iron_door":                           5.0,
	"minecraft:iron_ore":                            3.0,
	"minecraft:iron_trapdoor":                       5.0,
	"minecraft:jack_o_lantern":                      1.0,
	"minecraft:jigsaw":                              -1.0,
	"minecraft:jukebox":                             2.0,
	"minecraft:jungle_button":                       0.5,
	"minecraft:jungle_door":                         3.0,
	"minecraft:jungle_fence":                        2.0,
	"minecraft:jungle_fence_gate":                   2.0,
	"minecraft:jungle_hanging_sign":                 1.0,
	"minecraft:jungle_leaves":                       0.2,
	"minecraft:jungle_log":                          2.0,
	"minecraft:jungle_planks":                       2.0,
	"minecraft:jungle_pressure_plate":               0.5,
	"minecraft:jungle_sapling":                      0.0,
	"minecraft:jungle_shelf":                        2.0,
	"minecraft:jungle_sign":                         1.0,
	"minecraft:jungle_slab":                         2.0,
	"minecraft:jungle_stairs":                       2.0,
	"minecraft:jungle_trapdoor":                     3.0,
	"minecraft:jungle_wall_hanging_sign":            1.0,
	"minecraft:jungle_wall_sign":                    1.0,
	"minecraft:jungle_wood":                         2.0,
	"minecraft:kelp":                                0.0,
	"minecraft:kelp_plant":                          0.0,
	"minecraft:ladder":                              0.4,
	"minecraft:lantern":                             3.5,
	"minecraft:lapis_block":                         3.0,
	"minecraft:lapis_ore":                           3.0,
	"minecraft:large_amethyst_bud":                  1.5,
	"minecraft:large_fern":                          0.0,
	"minecraft:lava":                                100.0,
	"minecraft:lava_cauldron":                       2.0,
	"minecraft:leaf_litter":                         0.0,
	"minecraft:lectern":                             2.5,
	"minecraft:lever":                               0.5,
	"minecraft:light":                               -1.0,
	"minecraft:light_blue_banner":                   1.0,
	"minecraft:light_blue_bed":                      0.2,
	"minecraft:light_blue_candle":                   0.1,
	"minecraft:light_blue_candle_cake":              0.5,
	"minecraft:light_blue_carpet":                   0.1,
	"minecraft:light_blue_concrete":                 1.8,
	"minecraft:light_blue_concrete_powder":          0.5,
	"minecraft:light_blue_concrete_slab":            1.8,
	"minecraft:light_blue_concrete_stairs":          1.8,
	"minecraft:light_blue_glazed_terracotta":        1.4,
	"minecraft:light_blue_shulker_box":              2.0,
	"minecraft:light_blue_stained_glass":            0.3,
	"minecraft:light_blue_stained_glass_pane":       0.3,
	"minecraft:light_blue_terracotta":               1.25,
	"minecraft:light_blue_wall_banner":              1.0,
	"minecraft:light_blue_wool":                     0.8,
	"minecraft:light_blue_wool_slab":                0.8,
	"minecraft:light_blue_wool_stairs":              0.8,
	"minecraft:light_gray_banner":                   1.0,
	"minecraft:light_gray_bed":                      0.2,
	"minecraft:light_gray_candle":                   0.1,
	"minecraft:light_gray_candle_cake":              0.5,
	"minecraft:light_gray_carpet":                   0.1,
	"minecraft:light_gray_concrete":                 1.8,
	"minecraft:light_gray_concrete_powder":          0.5,
	"minecraft:light_gray_concrete_slab":            1.8,
	"minecraft:light_gray_concrete_stairs":          1.8,
	"minecraft:light_gray_glazed_terracotta":        1.4,
	"minecraft:light_gray_shulker_box":              2.0,
	"minecraft:light_gray_stained_glass":            0.3,
	"minecraft:light_gray_stained_glass_pane":       0.3,
	"minecraft:light_gray_terracotta":               1.25,
	"minecraft:light_gray_wall_banner":              1.0,
	"minecraft:light_gray_wool":                     0.8,
	"minecraft:light_gray_wool_slab":                0.8,
	"minecraft:light_gray_wool_stairs":              0.8,
	"minecraft:light_weighted_pressure_plate":       0.5,
	"minecraft:lightning_rod":                       3.0,
	"minecraft:lilac":                               0.0,
	"minecraft:lily_of_the_valley":                  0.0,
	"minecraft:lily_pad":                            0.0,
	"minecraft:lime_banner":                         1.0,
	"minecraft:lime_bed":                            0.2,
	"minecraft:lime_candle":                         0.1,
	"minecraft:lime_candle_cake":                    0.5,
	"minecraft:lime_carpet":                         0.1,
	"minecraft:lime_concrete":                       1.8,
	"minecraft:lime_concrete_powder":                0.5,
	"minecraft:lime_concrete_slab":                  1.8,
	"minecraft:lime_concrete_stairs":                1.8,
	"minecraft:lime_glazed_terracotta":              1.4,
	"minecraft:lime_shulker_box":                    2.0,
	"minecraft:lime_stained_glass":                  0.3,
	"minecraft:lime_stained_glass_pane":             0.3,
	"minecraft:lime_terracotta":                     1.25,
	"minecraft:lime_wall_banner":                    1.0,
	"minecraft:lime_wool":                           0.8,
	"minecraft:lime_wool_slab":                      0.8,
	"minecraft:lime_wool_stairs":                    0.8,
	"minecraft:lodestone":                           3.5,
	"minecraft:loom":                                2.5,
	"minecraft:magenta_banner":                      1.0,
	"minecraft:magenta_bed":                         0.2,
	"minecraft:magenta_candle":                      0.1,
	"minecraft:magenta_candle_cake":                 0.5,
	"minecraft:magenta_carpet":                      0.1,
	"minecraft:magenta_concrete":                    1.8,
	"minecraft:magenta_concrete_powder":             0.5,
	"minecraft:magenta_concrete_slab":               1.8,
	"minecraft:magenta_concrete_stairs":             1.8,
	"minecraft:magenta_glazed_terracotta":           1.4,
	"minecraft:magenta_shulker_box":                 2.0,
	"minecraft:magenta_stained_glass":               0.3,
	"minecraft:magenta_stained_glass_pane":          0.3,
	"minecraft:magenta_terracotta":                  1.25,
	"minecraft:magenta_wall_banner":                 1.0,
	"minecraft:magenta_wool":                        0.8,
	"minecraft:magenta_wool_slab":                   0.8,
	"minecraft:magenta_wool_stairs":                 0.8,
	"minecraft:magma_block":                         0.5,
	"minecraft:mangrove_button":                     0.5,
	"minecraft:mangrove_door":                       3.0,
	"minecraft:mangrove_fence":                      2.0,
	"minecraft:mangrove_fence_gate":                 2.0,
	"minecraft:mangrove_hanging_sign":               1.0,
	"minecraft:mangrove_leaves":                     0.2,
	"minecraft:mangrove_log":                        2.0,
	"minecraft:mangrove_planks":                     2.0,
	"minecraft:mangrove_pressure_plate":             0.5,
	"minecraft:mangrove_propagule":                  0.0,
	"minecraft:mangrove_roots":                      0.7,
	"minecraft:mangrove_shelf":                      2.0,
	"minecraft:mangrove_sign":                       1.0,
	"minecraft:mangrove_slab":                       2.0,
	"minecraft:mangrove_stairs":                     2.0,
	"minecraft:mangrove_trapdoor":                   3.0,
	"minecraft:mangrove_wall_hanging_sign":          1.0,
	"minecraft:mangrove_wall_sign":                  1.0,
	"minecraft:mangrove_wood":                       2.0,
	"minecraft:medium_amethyst_bud":                 1.5,
	"minecraft:melon":                               1.0,
	"minecraft:melon_stem":                          0.0,
	"minecraft:moss_block":                          0.1,
	"minecraft:moss_carpet":                         0.1,
	"minecraft:mossy_cobblestone":                   2.0,
	"minecraft:mossy_cobblestone_slab":              2.0,
	"minecraft:mossy_cobblestone_stairs":            2.0,
	"minecraft:mossy_cobblestone_wall":              2.0,
	"minecraft:mossy_stone_brick_slab":              1.5,
	"minecraft:mossy_stone_brick_stairs":            1.5,
	"minecraft:mossy_stone_brick_wall":              1.5,
	"minecraft:mossy_stone_bricks":                  1.5,
	"minecraft:moving_piston":                       -1.0,
	"minecraft:mud":                                 0.5,
	"minecraft:mud_brick_slab":                      1.5,
	"minecraft:mud_brick_stairs":                    1.5,
	"minecraft:mud_brick_wall":                      1.5,
	"minecraft:mud_bricks":                          1.5,
	"minecraft:muddy_mangrove_roots":                0.7,
	"minecraft:mushroom_stem":                       0.2,
	"minecraft:mycelium":                            0.6,
	"minecraft:nether_brick_fence":                  2.0,
	"minecraft:nether_brick_slab":                   2.0,
	"minecraft:nether_brick_stairs":                 2.0,
	"minecraft:nether_brick_wall":                   2.0,
	"minecraft:nether_bricks":                       2.0,
	"minecraft:nether_gold_ore":                     3.0,
	"minecraft:nether_portal":                       -1.0,
	"minecraft:nether_quartz_ore":                   3.0,
	"minecraft:nether_sprouts":                      0.0,
	"minecraft:nether_wart":                         0.0,
	"minecraft:nether_wart_block":                   1.0,
	"minecraft:netherite_block":                     50.0,
	"minecraft:netherrack":                          0.4,
	"minecraft:note_block":                          0.8,
	"minecraft:oak_button":                          0.5,
	"minecraft:oak_door":                            3.0,
	"minecraft:oak_fence":                           2.0,
	"minecraft:oak_fence_gate":                      2.0,
	"minecraft:oak_hanging_sign":                    1.0,
	"minecraft:oak_leaves":                          0.2,
	"minecraft:oak_log":                             2.0,
	"minecraft:oak_planks":                          2.0,
	"minecraft:oak_pressure_plate":                  0.5,
	"minecraft:oak_sapling":                         0.0,
	"minecraft:oak_shelf":                           2.0,
	"minecraft:oak_sign":                            1.0,
	"minecraft:oak_slab":                            2.0,
	"minecraft:oak_stairs":                          2.0,
	"minecraft:oak_trapdoor":                        3.0,
	"minecraft:oak_wall_hanging_sign":               1.0,
	"minecraft:oak_wall_sign":                       1.0,
	"minecraft:oak_wood":                            2.0,
	"minecraft:observer":                            3.0,
	"minecraft:obsidian":                            50.0,
	"minecraft:ochre_froglight":                     0.3,
	"minecraft:open_eyeblossom":                     0.0,
	"minecraft:orange_banner":                       1.0,
	"minecraft:orange_bed":                          0.2,
	"minecraft:orange_candle":                       0.1,
	"minecraft:orange_candle_cake":                  0.5,
	"minecraft:orange_carpet":                       0.1,
	"minecraft:orange_concrete":                     1.8,
	"minecraft:orange_concrete_powder":              0.5,
	"minecraft:orange_concrete_slab":                1.8,
	"minecraft:orange_concrete_stairs":              1.8,
	"minecraft:orange_glazed_terracotta":            1.4,
	"minecraft:orange_poplar_leaves":                0.2,
	"minecraft:orange_shulker_box":                  2.0,
	"minecraft:orange_stained_glass":                0.3,
	"minecraft:orange_stained_glass_pane":           0.3,
	"minecraft:orange_terracotta":                   1.25,
	"minecraft:orange_tulip":                        0.0,
	"minecraft:orange_wall_banner":                  1.0,
	"minecraft:orange_wool":                         0.8,
	"minecraft:orange_wool_slab":                    0.8,
	"minecraft:orange_wool_stairs":                  0.8,
	"minecraft:oxeye_daisy":                         0.0,
	"minecraft:oxidized_chiseled_copper":            3.0,
	"minecraft:oxidized_copper":                     3.0,
	"minecraft:oxidized_copper_bars":                5.0,
	"minecraft:oxidized_copper_bulb":                3.0,
	"minecraft:oxidized_copper_chain":               5.0,
	"minecraft:oxidized_copper_chest":               3.0,
	"minecraft:oxidized_copper_door":                3.0,
	"minecraft:oxidized_copper_golem_statue":        3.0,
	"minecraft:oxidized_copper_grate":               3.0,
	"minecraft:oxidized_copper_lantern":             3.5,
	"minecraft:oxidized_copper_trapdoor":            3.0,
	"minecraft:oxidized_cut_copper":                 3.0,
	"minecraft:oxidized_cut_copper_slab":            3.0,
	"minecraft:oxidized_cut_copper_stairs":          3.0,
	"minecraft:oxidized_lightning_rod":              3.0,
	"minecraft:packed_ice":                          0.5,
	"minecraft:packed_ice_brick_slab":               0.5,
	"minecraft:packed_ice_brick_stairs":             0.5,
	"minecraft:packed_ice_brick_wall":               0.5,
	"minecraft:packed_ice_bricks":                   0.5,
	"minecraft:packed_mud":                          1.0,
	"minecraft:pale_hanging_moss":                   0.0,
	"minecraft:pale_moss_block":                     0.1,
	"minecraft:pale_moss_carpet":                    0.1,
	"minecraft:pale_oak_button":                     0.5,
	"minecraft:pale_oak_door":                       3.0,
	"minecraft:pale_oak_fence":                      2.0,
	"minecraft:pale_oak_fence_gate":                 2.0,
	"minecraft:pale_oak_hanging_sign":               1.0,
	"minecraft:pale_oak_leaves":                     0.2,
	"minecraft:pale_oak_log":                        2.0,
	"minecraft:pale_oak_planks":                     2.0,
	"minecraft:pale_oak_pressure_plate":             0.5,
	"minecraft:pale_oak_sapling":                    0.0,
	"minecraft:pale_oak_shelf":                      2.0,
	"minecraft:pale_oak_sign":                       1.0,
	"minecraft:pale_oak_slab":                       2.0,
	"minecraft:pale_oak_stairs":                     2.0,
	"minecraft:pale_oak_trapdoor":                   3.0,
	"minecraft:pale_oak_wall_hanging_sign":          1.0,
	"minecraft:pale_oak_wall_sign":                  1.0,
	"minecraft:pale_oak_wood":                       2.0,
	"minecraft:pearlescent_froglight":               0.3,
	"minecraft:peony":                               0.0,
	"minecraft:petrified_oak_slab":                  2.0,
	"minecraft:piglin_head":                         1.0,
	"minecraft:piglin_wall_head":                    1.0,
	"minecraft:pink_banner":                         1.0,
	"minecraft:pink_bed":                            0.2,
	"minecraft:pink_candle":                         0.1,
	"minecraft:pink_candle_cake":                    0.5,
	"minecraft:pink_carpet":                         0.1,
	"minecraft:pink_concrete":                       1.8,
	"minecraft:pink_concrete_powder":                0.5,
	"minecraft:pink_concrete_slab":                  1.8,
	"minecraft:pink_concrete_stairs":                1.8,
	"minecraft:pink_glazed_terracotta":              1.4,
	"minecraft:pink_petals":                         0.0,
	"minecraft:pink_shulker_box":                    2.0,
	"minecraft:pink_stained_glass":                  0.3,
	"minecraft:pink_stained_glass_pane":             0.3,
	"minecraft:pink_terracotta":                     1.25,
	"minecraft:pink_tulip":                          0.0,
	"minecraft:pink_wall_banner":                    1.0,
	"minecraft:pink_wool":                           0.8,
	"minecraft:pink_wool_slab":                      0.8,
	"minecraft:pink_wool_stairs":                    0.8,
	"minecraft:piston":                              1.5,
	"minecraft:piston_head":                         1.5,
	"minecraft:pitcher_crop":                        0.0,
	"minecraft:pitcher_plant":                       0.0,
	"minecraft:player_head":                         1.0,
	"minecraft:player_wall_head":                    1.0,
	"minecraft:podzol":                              0.5,
	"minecraft:pointed_dripstone":                   1.5,
	"minecraft:polished_andesite":                   1.5,
	"minecraft:polished_andesite_slab":              1.5,
	"minecraft:polished_andesite_stairs":            1.5,
	"minecraft:polished_basalt":                     1.25,
	"minecraft:polished_blackstone":                 2.0,
	"minecraft:polished_blackstone_brick_slab":      2.0,
	"minecraft:polished_blackstone_brick_stairs":    1.5,
	"minecraft:polished_blackstone_brick_wall":      1.5,
	"minecraft:polished_blackstone_bricks":          1.5,
	"minecraft:polished_blackstone_button":          0.5,
	"minecraft:polished_blackstone_pressure_plate":  0.5,
	"minecraft:polished_blackstone_slab":            2.0,
	"minecraft:polished_blackstone_stairs":          2.0,
	"minecraft:polished_blackstone_wall":            2.0,
	"minecraft:polished_calcite":                    0.75,
	"minecraft:polished_calcite_brick_slab":         0.75,
	"minecraft:polished_calcite_brick_stairs":       0.75,
	"minecraft:polished_calcite_brick_wall":         0.75,
	"minecraft:polished_calcite_bricks":             0.75,
	"minecraft:polished_calcite_slab":               0.75,
	"minecraft:polished_calcite_stairs":             0.75,
	"minecraft:polished_calcite_wall":               0.75,
	"minecraft:polished_cinnabar":                   1.5,
	"minecraft:polished_cinnabar_slab":              1.5,
	"minecraft:polished_cinnabar_stairs":            1.5,
	"minecraft:polished_cinnabar_wall":              1.5,
	"minecraft:polished_deepslate":                  3.5,
	"minecraft:polished_deepslate_slab":             3.5,
	"minecraft:polished_deepslate_stairs":           3.5,
	"minecraft:polished_deepslate_wall":             3.5,
	"minecraft:polished_diorite":                    1.5,
	"minecraft:polished_diorite_slab":               1.5,
	"minecraft:polished_diorite_stairs":             1.5,
	"minecraft:polished_granite":                    1.5,
	"minecraft:polished_granite_slab":               1.5,
	"minecraft:polished_granite_stairs":             1.5,
	"minecraft:polished_sulfur":                     1.5,
	"minecraft:polished_sulfur_slab":                1.5,
	"minecraft:polished_sulfur_stairs":              1.5,
	"minecraft:polished_sulfur_wall":                1.5,
	"minecraft:polished_tuff":                       1.5,
	"minecraft:polished_tuff_slab":                  1.5,
	"minecraft:polished_tuff_stairs":                1.5,
	"minecraft:polished_tuff_wall":                  1.5,
	"minecraft:poplar_button":                       0.5,
	"minecraft:poplar_door":                         3.0,
	"minecraft:poplar_fence":                        2.0,
	"minecraft:poplar_fence_gate":                   2.0,
	"minecraft:poplar_hanging_sign":                 1.0,
	"minecraft:poplar_log":                          2.0,
	"minecraft:poplar_planks":                       2.0,
	"minecraft:poplar_pressure_plate":               0.5,
	"minecraft:poplar_sapling":                      0.0,
	"minecraft:poplar_shelf":                        2.0,
	"minecraft:poplar_sign":                         1.0,
	"minecraft:poplar_slab":                         2.0,
	"minecraft:poplar_stairs":                       2.0,
	"minecraft:poplar_trapdoor":                     3.0,
	"minecraft:poplar_wall_hanging_sign":            1.0,
	"minecraft:poplar_wall_sign":                    1.0,
	"minecraft:poplar_wood":                         2.0,
	"minecraft:poppy":                               0.0,
	"minecraft:potatoes":                            0.0,
	"minecraft:potent_sulfur":                       1.5,
	"minecraft:potted_acacia_sapling":               0.0,
	"minecraft:potted_allium":                       0.0,
	"minecraft:potted_azalea_bush":                  0.0,
	"minecraft:potted_azure_bluet":                  0.0,
	"minecraft:potted_bamboo":                       0.0,
	"minecraft:potted_birch_sapling":                0.0,
	"minecraft:potted_blue_orchid":                  0.0,
	"minecraft:potted_brown_mushroom":               0.0,
	"minecraft:potted_cactus":                       0.0,
	"minecraft:potted_cherry_sapling":               0.0,
	"minecraft:potted_closed_eyeblossom":            0.0,
	"minecraft:potted_cornflower":                   0.0,
	"minecraft:potted_crimson_fungus":               0.0,
	"minecraft:potted_crimson_roots":                0.0,
	"minecraft:potted_dandelion":                    0.0,
	"minecraft:potted_dark_oak_sapling":             0.0,
	"minecraft:potted_dead_bush":                    0.0,
	"minecraft:potted_fern":                         0.0,
	"minecraft:potted_flowering_azalea_bush":        0.0,
	"minecraft:potted_golden_dandelion":             0.0,
	"minecraft:potted_jungle_sapling":               0.0,
	"minecraft:potted_lily_of_the_valley":           0.0,
	"minecraft:potted_mangrove_propagule":           0.0,
	"minecraft:potted_oak_sapling":                  0.0,
	"minecraft:potted_open_eyeblossom":              0.0,
	"minecraft:potted_orange_tulip":                 0.0,
	"minecraft:potted_oxeye_daisy":                  0.0,
	"minecraft:potted_pale_oak_sapling":             0.0,
	"minecraft:potted_pink_tulip":                   0.0,
	"minecraft:potted_poplar_sapling":               0.0,
	"minecraft:potted_poppy":                        0.0,
	"minecraft:potted_red_mushroom":                 0.0,
	"minecraft:potted_red_tulip":                    0.0,
	"minecraft:potted_spruce_sapling":               0.0,
	"minecraft:potted_torchflower":                  0.0,
	"minecraft:potted_warped_fungus":                0.0,
	"minecraft:potted_warped_roots":                 0.0,
	"minecraft:potted_white_tulip":                  0.0,
	"minecraft:potted_wither_rose":                  0.0,
	"minecraft:powder_snow":                         0.25,
	"minecraft:powder_snow_cauldron":                2.0,
	"minecraft:powered_rail":                        0.7,
	"minecraft:prismarine":                          1.5,
	"minecraft:prismarine_brick_slab":               1.5,
	"minecraft:prismarine_brick_stairs":             1.5,
	"minecraft:prismarine_bricks":                   1.5,
	"minecraft:prismarine_slab":                     1.5,
	"minecraft:prismarine_stairs":                   1.5,
	"minecraft:prismarine_wall":                     1.5,
	"minecraft:pumpkin":                             1.0,
	"minecraft:pumpkin_stem":                        0.0,
	"minecraft:purple_banner":                       1.0,
	"minecraft:purple_bed":                          0.2,
	"minecraft:purple_candle":                       0.1,
	"minecraft:purple_candle_cake":                  0.5,
	"minecraft:purple_carpet":                       0.1,
	"minecraft:purple_concrete":                     1.8,
	"minecraft:purple_concrete_powder":              0.5,
	"minecraft:purple_concrete_slab":                1.8,
	"minecraft:purple_concrete_stairs":              1.8,
	"minecraft:purple_glazed_terracotta":            1.4,
	"minecraft:purple_shulker_box":                  2.0,
	"minecraft:purple_stained_glass":                0.3,
	"minecraft:purple_stained_glass_pane":           0.3,
	"minecraft:purple_terracotta":                   1.25,
	"minecraft:purple_wall_banner":                  1.0,
	"minecraft:purple_wool":                         0.8,
	"minecraft:purple_wool_slab":                    0.8,
	"minecraft:purple_wool_stairs":                  0.8,
	"minecraft:purpur_block":                        1.5,
	"minecraft:purpur_pillar":                       1.5,
	"minecraft:purpur_slab":                         2.0,
	"minecraft:purpur_stairs":                       1.5,
	"minecraft:quartz_block":                        0.8,
	"minecraft:quartz_bricks":                       0.8,
	"minecraft:quartz_pillar":                       0.8,
	"minecraft:quartz_slab":                         2.0,
	"minecraft:quartz_stairs":                       0.8,
	"minecraft:rail":                                0.7,
	"minecraft:raw_copper_block":                    5.0,
	"minecraft:raw_gold_block":                      5.0,
	"minecraft:raw_iron_block":                      5.0,
	"minecraft:red_banner":                          1.0,
	"minecraft:red_bed":                             0.2,
	"minecraft:red_candle":                          0.1,
	"minecraft:red_candle_cake":                     0.5,
	"minecraft:red_carpet":                          0.1,
	"minecraft:red_concrete":                        1.8,
	"minecraft:red_concrete_powder":                 0.5,
	"minecraft:red_concrete_slab":                   1.8,
	"minecraft:red_concrete_stairs":                 1.8,
	"minecraft:red_glazed_terracotta":               1.4,
	"minecraft:red_mushroom":                        0.0,
	"minecraft:red_mushroom_block":                  0.2,
	"minecraft:red_nether_brick_slab":               2.0,
	"minecraft:red_nether_brick_stairs":             2.0,
	"minecraft:red_nether_brick_wall":               2.0,
	"minecraft:red_nether_bricks":                   2.0,
	"minecraft:red_poplar_leaves":                   0.2,
	"minecraft:red_sand":                            0.5,
	"minecraft:red_sandstone":                       0.8,
	"minecraft:red_sandstone_slab":                  2.0,
	"minecraft:red_sandstone_stairs":                0.8,
	"minecraft:red_sandstone_wall":                  0.8,
	"minecraft:red_shrub":                           0.0,
	"minecraft:red_shulker_box":                     2.0,
	"minecraft:red_stained_glass":                   0.3,
	"minecraft:red_stained_glass_pane":              0.3,
	"minecraft:red_terracotta":                      1.25,
	"minecraft:red_tulip":                           0.0,
	"minecraft:red_wall_banner":                     1.0,
	"minecraft:red_wool":                            0.8,
	"minecraft:red_wool_slab":                       0.8,
	"minecraft:red_wool_stairs":                     0.8,
	"minecraft:redstone_block":                      5.0,
	"minecraft:redstone_lamp":                       0.3,
	"minecraft:redstone_ore":                        3.0,
	"minecraft:redstone_torch":                      0.0,
	"minecraft:redstone_wall_torch":                 0.0,
	"minecraft:redstone_wire":                       0.0,
	"minecraft:reinforced_deepslate":                55.0,
	"minecraft:repeater":                            0.0,
	"minecraft:repeating_command_block":             -1.0,
	"minecraft:resin_block":                         0.0,
	"minecraft:resin_brick_slab":                    1.5,
	"minecraft:resin_brick_stairs":                  1.5,
	"minecraft:resin_brick_wall":                    1.5,
	"minecraft:resin_bricks":                        1.5,
	"minecraft:resin_clump":                         0.0,
	"minecraft:respawn_anchor":                      50.0,
	"minecraft:rooted_dirt":                         0.5,
	"minecraft:rose_bush":                           0.0,
	"minecraft:sand":                                0.5,
	"minecraft:sandstone":                           0.8,
	"minecraft:sandstone_slab":                      2.0,
	"minecraft:sandstone_stairs":                    0.8,
	"minecraft:sandstone_wall":                      0.8,
	"minecraft:scaffolding":                         0.0,
	"minecraft:sculk":                               0.2,
	"minecraft:sculk_catalyst":                      3.0,
	"minecraft:sculk_sensor":                        1.5,
	"minecraft:sculk_shrieker":                      3.0,
	"minecraft:sculk_vein":                          0.2,
	"minecraft:sea_lantern":                         0.3,
	"minecraft:sea_pickle":                          0.0,
	"minecraft:seagrass":                            0.0,
	"minecraft:shelf_mushroom":                      0.0,
	"minecraft:short_dry_grass":                     0.0,
	"minecraft:short_grass":                         0.0,
	"minecraft:shroomlight":                         1.0,
	"minecraft:shulker_box":                         2.0,
	"minecraft:skeleton_skull":                      1.0,
	"minecraft:skeleton_wall_skull":                 1.0,
	"minecraft:slime_block":                         0.0,
	"minecraft:small_amethyst_bud":                  1.5,
	"minecraft:small_dripleaf":                      0.0,
	"minecraft:smithing_table":                      2.5,
	"minecraft:smoker":                              3.5,
	"minecraft:smooth_basalt":                       1.25,
	"minecraft:smooth_quartz":                       2.0,
	"minecraft:smooth_quartz_slab":                  2.0,
	"minecraft:smooth_quartz_stairs":                2.0,
	"minecraft:smooth_red_sandstone":                2.0,
	"minecraft:smooth_red_sandstone_slab":           2.0,
	"minecraft:smooth_red_sandstone_stairs":         2.0,
	"minecraft:smooth_sandstone":                    2.0,
	"minecraft:smooth_sandstone_slab":               2.0,
	"minecraft:smooth_sandstone_stairs":             2.0,
	"minecraft:smooth_stone":                        2.0,
	"minecraft:smooth_stone_slab":                   2.0,
	"minecraft:sniffer_egg":                         0.5,
	"minecraft:snow":                                0.1,
	"minecraft:snow_block":                          0.2,
	"minecraft:snow_brick_slab":                     0.6,
	"minecraft:snow_brick_stairs":                   0.6,
	"minecraft:snow_brick_wall":                     0.6,
	"minecraft:snow_bricks":                         0.6,
	"minecraft:soul_campfire":                       2.0,
	"minecraft:soul_fire":                           0.0,
	"minecraft:soul_lantern":                        3.5,
	"minecraft:soul_sand":                           0.5,
	"minecraft:soul_soil":                           0.5,
	"minecraft:soul_torch":                          0.0,
	"minecraft:soul_wall_torch":                     0.0,
	"minecraft:spawner":                             5.0,
	"minecraft:sponge":                              0.6,
	"minecraft:spore_blossom":                       0.0,
	"minecraft:spruce_button":                       0.5,
	"minecraft:spruce_door":                         3.0,
	"minecraft:spruce_fence":                        2.0,
	"minecraft:spruce_fence_gate":                   2.0,
	"minecraft:spruce_hanging_sign":                 1.0,
	"minecraft:spruce_leaves":                       0.2,
	"minecraft:spruce_log":                          2.0,
	"minecraft:spruce_planks":                       2.0,
	"minecraft:spruce_pressure_plate":               0.5,
	"minecraft:spruce_sapling":                      0.0,
	"minecraft:spruce_shelf":                        2.0,
	"minecraft:spruce_sign":                         1.0,
	"minecraft:spruce_slab":                         2.0,
	"minecraft:spruce_stairs":                       2.0,
	"minecraft:spruce_trapdoor":                     3.0,
	"minecraft:spruce_wall_hanging_sign":            1.0,
	"minecraft:spruce_wall_sign":                    1.0,
	"minecraft:spruce_wood":                         2.0,
	"minecraft:sticky_piston":                       1.5,
	"minecraft:stone":                               1.5,
	"minecraft:stone_brick_slab":                    2.0,
	"minecraft:stone_brick_stairs":                  1.5,
	"minecraft:stone_brick_wall":                    1.5,
	"minecraft:stone_bricks":                        1.5,
	"minecraft:stone_button":                        0.5,
	"minecraft:stone_pressure_plate":                0.5,
	"minecraft:stone_slab":                          2.0,
	"minecraft:stone_stairs":                        1.5,
	"minecraft:stonecutter":                         3.5,
	"minecraft:straw_bed":                           0.2,
	"minecraft:stripped_acacia_log":                 2.0,
	"minecraft:stripped_acacia_wood":                2.0,
	"minecraft:stripped_bamboo_block":               2.0,
	"minecraft:stripped_birch_log":                  2.0,
	"minecraft:stripped_birch_wood":                 2.0,
	"minecraft:stripped_cherry_log":                 2.0,
	"minecraft:stripped_cherry_wood":                2.0,
	"minecraft:stripped_crimson_hyphae":             2.0,
	"minecraft:stripped_crimson_stem":               2.0,
	"minecraft:stripped_dark_oak_log":               2.0,
	"minecraft:stripped_dark_oak_wood":              2.0,
	"minecraft:stripped_jungle_log":                 2.0,
	"minecraft:stripped_jungle_wood":                2.0,
	"minecraft:stripped_mangrove_log":               2.0,
	"minecraft:stripped_mangrove_wood":              2.0,
	"minecraft:stripped_oak_log":                    2.0,
	"minecraft:stripped_oak_wood":                   2.0,
	"minecraft:stripped_pale_oak_log":               2.0,
	"minecraft:stripped_pale_oak_wood":              2.0,
	"minecraft:stripped_poplar_log":                 2.0,
	"minecraft:stripped_poplar_wood":                2.0,
	"minecraft:stripped_spruce_log":                 2.0,
	"minecraft:stripped_spruce_wood":                2.0,
	"minecraft:stripped_warped_hyphae":              2.0,
	"minecraft:stripped_warped_stem":                2.0,
	"minecraft:structure_block":                     -1.0,
	"minecraft:structure_void":                      0.0,
	"minecraft:sugar_cane":                          0.0,
	"minecraft:sulfur":                              1.5,
	"minecraft:sulfur_brick_slab":                   1.5,
	"minecraft:sulfur_brick_stairs":                 1.5,
	"minecraft:sulfur_brick_wall":                   1.5,
	"minecraft:sulfur_bricks":                       1.5,
	"minecraft:sulfur_slab":                         1.5,
	"minecraft:sulfur_spike":                        1.5,
	"minecraft:sulfur_stairs":                       1.5,
	"minecraft:sulfur_wall":                         1.5,
	"minecraft:sunflower":                           0.0,
	"minecraft:suspicious_gravel":                   0.25,
	"minecraft:suspicious_sand":                     0.25,
	"minecraft:sweet_berry_bush":                    0.0,
	"minecraft:tall_dry_grass":                      0.0,
	"minecraft:tall_grass":                          0.0,
	"minecraft:tall_seagrass":                       0.0,
	"minecraft:target":                              0.5,
	"minecraft:terracotta":                          1.25,
	"minecraft:test_block":                          -1.0,
	"minecraft:test_instance_block":                 -1.0,
	"minecraft:tinted_glass":                        0.3,
	"minecraft:tnt":                                 0.0,
	"minecraft:torch":                               0.0,
	"minecraft:torchflower":                         0.0,
	"minecraft:torchflower_crop":                    0.0,
	"minecraft:trapped_chest":                       2.5,
	"minecraft:trial_spawner":                       50.0,
	"minecraft:tripwire":                            0.0,
	"minecraft:tripwire_hook":                       0.0,
	"minecraft:tube_coral":                          0.0,
	"minecraft:tube_coral_block":                    1.5,
	"minecraft:tube_coral_fan":                      0.0,
	"minecraft:tube_coral_wall_fan":                 0.0,
	"minecraft:tuff":                                1.5,
	"minecraft:tuff_brick_slab":                     1.5,
	"minecraft:tuff_brick_stairs":                   1.5,
	"minecraft:tuff_brick_wall":                     1.5,
	"minecraft:tuff_bricks":                         1.5,
	"minecraft:tuff_slab":                           1.5,
	"minecraft:tuff_stairs":                         1.5,
	"minecraft:tuff_wall":                           1.5,
	"minecraft:turtle_egg":                          0.5,
	"minecraft:twisting_vines":                      0.0,
	"minecraft:twisting_vines_plant":                0.0,
	"minecraft:vault":                               50.0,
	"minecraft:verdant_froglight":                   0.3,
	"minecraft:vine":                                0.2,
	"minecraft:void_air":                            0.0,
	"minecraft:wall_torch":                          0.0,
	"minecraft:warped_button":                       0.5,
	"minecraft:warped_door":                         3.0,
	"minecraft:warped_fence":                        2.0,
	"minecraft:warped_fence_gate":                   2.0,
	"minecraft:warped_fungus":                       0.0,
	"minecraft:warped_hanging_sign":                 1.0,
	"minecraft:warped_hyphae":                       2.0,
	"minecraft:warped_nylium":                       0.4,
	"minecraft:warped_planks":                       2.0,
	"minecraft:warped_pressure_plate":               0.5,
	"minecraft:warped_roots":                        0.0,
	"minecraft:warped_shelf":                        2.0,
	"minecraft:warped_sign":                         1.0,
	"minecraft:warped_slab":                         2.0,
	"minecraft:warped_stairs":                       2.0,
	"minecraft:warped_stem":                         2.0,
	"minecraft:warped_trapdoor":                     3.0,
	"minecraft:warped_wall_hanging_sign":            1.0,
	"minecraft:warped_wall_sign":                    1.0,
	"minecraft:warped_wart_block":                   1.0,
	"minecraft:water":                               100.0,
	"minecraft:water_cauldron":                      2.0,
	"minecraft:waxed_chiseled_copper":               3.0,
	"minecraft:waxed_copper_bars":                   5.0,
	"minecraft:waxed_copper_block":                  3.0,
	"minecraft:waxed_copper_bulb":                   3.0,
	"minecraft:waxed_copper_chain":                  5.0,
	"minecraft:waxed_copper_chest":                  3.0,
	"minecraft:waxed_copper_door":                   3.0,
	"minecraft:waxed_copper_golem_statue":           3.0,
	"minecraft:waxed_copper_grate":                  3.0,
	"minecraft:waxed_copper_lantern":                3.5,
	"minecraft:waxed_copper_trapdoor":               3.0,
	"minecraft:waxed_cut_copper":                    3.0,
	"minecraft:waxed_cut_copper_slab":               3.0,
	"minecraft:waxed_cut_copper_stairs":             3.0,
	"minecraft:waxed_exposed_chiseled_copper":       3.0,
	"minecraft:waxed_exposed_copper":                3.0,
	"minecraft:waxed_exposed_copper_bars":           5.0,
	"minecraft:waxed_exposed_copper_bulb":           3.0,
	"minecraft:waxed_exposed_copper_chain":          5.0,
	"minecraft:waxed_exposed_copper_chest":          3.0,
	"minecraft:waxed_exposed_copper_door":           3.0,
	"minecraft:waxed_exposed_copper_golem_statue":   3.0,
	"minecraft:waxed_exposed_copper_grate":          3.0,
	"minecraft:waxed_exposed_copper_lantern":        3.5,
	"minecraft:waxed_exposed_copper_trapdoor":       3.0,
	"minecraft:waxed_exposed_cut_copper":            3.0,
	"minecraft:waxed_exposed_cut_copper_slab":       3.0,
	"minecraft:waxed_exposed_cut_copper_stairs":     3.0,
	"minecraft:waxed_exposed_lightning_rod":         3.0,
	"minecraft:waxed_lightning_rod":                 3.0,
	"minecraft:waxed_oxidized_chiseled_copper":      3.0,
	"minecraft:waxed_oxidized_copper":               3.0,
	"minecraft:waxed_oxidized_copper_bars":          5.0,
	"minecraft:waxed_oxidized_copper_bulb":          3.0,
	"minecraft:waxed_oxidized_copper_chain":         5.0,
	"minecraft:waxed_oxidized_copper_chest":         3.0,
	"minecraft:waxed_oxidized_copper_door":          3.0,
	"minecraft:waxed_oxidized_copper_golem_statue":  3.0,
	"minecraft:waxed_oxidized_copper_grate":         3.0,
	"minecraft:waxed_oxidized_copper_lantern":       3.5,
	"minecraft:waxed_oxidized_copper_trapdoor":      3.0,
	"minecraft:waxed_oxidized_cut_copper":           3.0,
	"minecraft:waxed_oxidized_cut_copper_slab":      3.0,
	"minecraft:waxed_oxidized_cut_copper_stairs":    3.0,
	"minecraft:waxed_oxidized_lightning_rod":        3.0,
	"minecraft:waxed_weathered_chiseled_copper":     3.0,
	"minecraft:waxed_weathered_copper":              3.0,
	"minecraft:waxed_weathered_copper_bars":         5.0,
	"minecraft:waxed_weathered_copper_bulb":         3.0,
	"minecraft:waxed_weathered_copper_chain":        5.0,
	"minecraft:waxed_weathered_copper_chest":        3.0,
	"minecraft:waxed_weathered_copper_door":         3.0,
	"minecraft:waxed_weathered_copper_golem_statue": 3.0,
	"minecraft:waxed_weathered_copper_grate":        3.0,
	"minecraft:waxed_weathered_copper_lantern":      3.5,
	"minecraft:waxed_weathered_copper_trapdoor":     3.0,
	"minecraft:waxed_weathered_cut_copper":          3.0,
	"minecraft:waxed_weathered_cut_copper_slab":     3.0,
	"minecraft:waxed_weathered_cut_copper_stairs":   3.0,
	"minecraft:waxed_weathered_lightning_rod":       3.0,
	"minecraft:weathered_chiseled_copper":           3.0,
	"minecraft:weathered_copper":                    3.0,
	"minecraft:weathered_copper_bars":               5.0,
	"minecraft:weathered_copper_bulb":               3.0,
	"minecraft:weathered_copper_chain":              5.0,
	"minecraft:weathered_copper_chest":              3.0,
	"minecraft:weathered_copper_door":               3.0,
	"minecraft:weathered_copper_golem_statue":       3.0,
	"minecraft:weathered_copper_grate":              3.0,
	"minecraft:weathered_copper_lantern":            3.5,
	"minecraft:weathered_copper_trapdoor":           3.0,
	"minecraft:weathered_cut_copper":                3.0,
	"minecraft:weathered_cut_copper_slab":           3.0,
	"minecraft:weathered_cut_copper_stairs":         3.0,
	"minecraft:weathered_lightning_rod":             3.0,
	"minecraft:weeping_vines":                       0.0,
	"minecraft:weeping_vines_plant":                 0.0,
	"minecraft:wet_sponge":                          0.6,
	"minecraft:wheat":                               0.0,
	"minecraft:white_banner":                        1.0,
	"minecraft:white_bed":                           0.2,
	"minecraft:white_candle":                        0.1,
	"minecraft:white_candle_cake":                   0.5,
	"minecraft:white_carpet":                        0.1,
	"minecraft:white_concrete":                      1.8,
	"minecraft:white_concrete_powder":               0.5,
	"minecraft:white_concrete_slab":                 1.8,
	"minecraft:white_concrete_stairs":               1.8,
	"minecraft:white_glazed_terracotta":             1.4,
	"minecraft:white_shulker_box":                   2.0,
	"minecraft:white_stained_glass":                 0.3,
	"minecraft:white_stained_glass_pane":            0.3,
	"minecraft:white_terracotta":                    1.25,
	"minecraft:white_tulip":                         0.0,
	"minecraft:white_wall_banner":                   1.0,
	"minecraft:white_wool":                          0.8,
	"minecraft:white_wool_slab":                     0.8,
	"minecraft:white_wool_stairs":                   0.8,
	"minecraft:wildflowers":                         0.0,
	"minecraft:wither_rose":                         0.0,
	"minecraft:wither_skeleton_skull":               1.0,
	"minecraft:wither_skeleton_wall_skull":          1.0,
	"minecraft:yellow_banner":                       1.0,
	"minecraft:yellow_bed":                          0.2,
	"minecraft:yellow_candle":                       0.1,
	"minecraft:yellow_candle_cake":                  0.5,
	"minecraft:yellow_carpet":                       0.1,
	"minecraft:yellow_concrete":                     1.8,
	"minecraft:yellow_concrete_powder":              0.5,
	"minecraft:yellow_concrete_slab":                1.8,
	"minecraft:yellow_concrete_stairs":              1.8,
	"minecraft:yellow_glazed_terracotta":            1.4,
	"minecraft:yellow_poplar_leaves":                0.2,
	"minecraft:yellow_shulker_box":                  2.0,
	"minecraft:yellow_stained_glass":                0.3,
	"minecraft:yellow_stained_glass_pane":           0.3,
	"minecraft:yellow_terracotta":                   1.25,
	"minecraft:yellow_wall_banner":                  1.0,
	"minecraft:yellow_wool":                         0.8,
	"minecraft:yellow_wool_slab":                    0.8,
	"minecraft:yellow_wool_stairs":                  0.8,
	"minecraft:zombie_head":                         1.0,
	"minecraft:zombie_wall_head":                    1.0,
}

// ExplosionResistance returns the resistance of a block without its fluid.
func ExplosionResistance(blockID int32) float32 {
	if blockID < 0 || int(blockID) >= len(explosionResistance) {
		return 0
	}
	return explosionResistance[blockID]
}

var explosionResistance = [...]float32{
	503:  0.5,       // minecraft:acacia_button
	714:  3.0,       // minecraft:acacia_door
	704:  3.0,       // minecraft:acacia_fence
	694:  3.0,       // minecraft:acacia_fence_gate
	283:  1.0,       // minecraft:acacia_hanging_sign
	98:   0.2,       // minecraft:acacia_leaves
	55:   2.0,       // minecraft:acacia_log
	17:   3.0,       // minecraft:acacia_planks
	313:  0.5,       // minecraft:acacia_pressure_plate
	30:   0.0,       // minecraft:acacia_sapling
	223:  3.0,       // minecraft:acacia_shelf
	257:  1.0,       // minecraft:acacia_sign
	666:  3.0,       // minecraft:acacia_slab
	573:  3.0,       // minecraft:acacia_stairs
	373:  3.0,       // minecraft:acacia_trapdoor
	296:  1.0,       // minecraft:acacia_wall_hanging_sign
	272:  1.0,       // minecraft:acacia_wall_sign
	79:   2.0,       // minecraft:acacia_wood
	539:  0.7,       // minecraft:activator_rail
	0:    0.0,       // minecraft:air
	205:  0.0,       // minecraft:allium
	1078: 1.5,       // minecraft:amethyst_block
	1081: 1.5,       // minecraft:amethyst_cluster
	1016: 1200.0,    // minecraft:ancient_debris
	6:    6.0,       // minecraft:andesite
	920:  6.0,       // minecraft:andesite_slab
	907:  6.0,       // minecraft:andesite_stairs
	932:  6.0,       // minecraft:andesite_wall
	524:  1200.0,    // minecraft:anvil
	417:  0.0,       // minecraft:attached_melon_stem
	416:  0.0,       // minecraft:attached_pumpkin_stem
	1253: 0.0,       // minecraft:azalea
	106:  0.2,       // minecraft:azalea_leaves
	206:  0.0,       // minecraft:azure_bluet
	892:  1.0,       // minecraft:bamboo
	63:   2.0,       // minecraft:bamboo_block
	509:  0.5,       // minecraft:bamboo_button
	720:  3.0,       // minecraft:bamboo_door
	710:  3.0,       // minecraft:bamboo_fence
	700:  3.0,       // minecraft:bamboo_fence_gate
	292:  1.0,       // minecraft:bamboo_hanging_sign
	25:   3.0,       // minecraft:bamboo_mosaic
	673:  3.0,       // minecraft:bamboo_mosaic_slab
	580:  3.0,       // minecraft:bamboo_mosaic_stairs
	24:   3.0,       // minecraft:bamboo_planks
	319:  0.5,       // minecraft:bamboo_pressure_plate
	891:  1.0,       // minecraft:bamboo_sapling
	224:  3.0,       // minecraft:bamboo_shelf
	264:  1.0,       // minecraft:bamboo_sign
	672:  3.0,       // minecraft:bamboo_slab
	579:  3.0,       // minecraft:bamboo_stairs
	379:  3.0,       // minecraft:bamboo_trapdoor
	305:  1.0,       // minecraft:bamboo_wall_hanging_sign
	279:  1.0,       // minecraft:bamboo_wall_sign
	939:  2.5,       // minecraft:barrel
	582:  3600000.8, // minecraft:barrier
	341:  4.2,       // minecraft:basalt
	463:  3.0,       // minecraft:beacon
	36:   3600000.0, // minecraft:bedrock
	1011: 0.3,       // minecraft:bee_nest
	1012: 0.6,       // minecraft:beehive
	732:  0.0,       // minecraft:beetroots
	948:  5.0,       // minecraft:bell
	1260: 0.1,       // minecraft:big_dripleaf
	1261: 0.1,       // minecraft:big_dripleaf_stem
	501:  0.5,       // minecraft:birch_button
	712:  3.0,       // minecraft:birch_door
	702:  3.0,       // minecraft:birch_fence
	692:  3.0,       // minecraft:birch_fence_gate
	282:  1.0,       // minecraft:birch_hanging_sign
	96:   0.2,       // minecraft:birch_leaves
	53:   2.0,       // minecraft:birch_log
	15:   3.0,       // minecraft:birch_planks
	311:  0.5,       // minecraft:birch_pressure_plate
	28:   0.0,       // minecraft:birch_sapling
	225:  3.0,       // minecraft:birch_shelf
	256:  1.0,       // minecraft:birch_sign
	664:  3.0,       // minecraft:birch_slab
	460:  3.0,       // minecraft:birch_stairs
	371:  3.0,       // minecraft:birch_trapdoor
	295:  1.0,       // minecraft:birch_wall_hanging_sign
	271:  1.0,       // minecraft:birch_wall_sign
	77:   2.0,       // minecraft:birch_wood
	641:  1.0,       // minecraft:black_banner
	134:  0.2,       // minecraft:black_bed
	1060: 0.1,       // minecraft:black_candle
	1077: 0.5,       // minecraft:black_candle_cake
	611:  0.1,       // minecraft:black_carpet
	793:  1.8,       // minecraft:black_concrete
	841:  0.5,       // minecraft:black_concrete_powder
	825:  1.8,       // minecraft:black_concrete_slab
	809:  1.8,       // minecraft:black_concrete_stairs
	777:  1.4,       // minecraft:black_glazed_terracotta
	761:  2.0,       // minecraft:black_shulker_box
	368:  0.3,       // minecraft:black_stained_glass
	572:  0.3,       // minecraft:black_stained_glass_pane
	556:  4.2,       // minecraft:black_terracotta
	657:  1.0,       // minecraft:black_wall_banner
	166:  0.8,       // minecraft:black_wool
	198:  0.8,       // minecraft:black_wool_slab
	182:  0.8,       // minecraft:black_wool_stairs
	1024: 6.0,       // minecraft:blackstone
	1027: 6.0,       // minecraft:blackstone_slab
	1025: 6.0,       // minecraft:blackstone_stairs
	1026: 6.0,       // minecraft:blackstone_wall
	941:  3.5,       // minecraft:blast_furnace
	637:  1.0,       // minecraft:blue_banner
	130:  0.2,       // minecraft:blue_bed
	1056: 0.1,       // minecraft:blue_candle
	1073: 0.5,       // minecraft:blue_candle_cake
	607:  0.1,       // minecraft:blue_carpet
	789:  1.8,       // minecraft:blue_concrete
	837:  0.5,       // minecraft:blue_concrete_powder
	821:  1.8,       // minecraft:blue_concrete_slab
	805:  1.8,       // minecraft:blue_concrete_stairs
	773:  1.4,       // minecraft:blue_glazed_terracotta
	889:  2.8,       // minecraft:blue_ice
	204:  0.0,       // minecraft:blue_orchid
	757:  2.0,       // minecraft:blue_shulker_box
	364:  0.3,       // minecraft:blue_stained_glass
	568:  0.3,       // minecraft:blue_stained_glass_pane
	552:  4.2,       // minecraft:blue_terracotta
	653:  1.0,       // minecraft:blue_wall_banner
	162:  0.8,       // minecraft:blue_wool
	194:  0.8,       // minecraft:blue_wool_slab
	178:  0.8,       // minecraft:blue_wool_stairs
	742:  2.0,       // minecraft:bone_block
	221:  1.5,       // minecraft:bookshelf
	864:  0.0,       // minecraft:brain_coral
	854:  6.0,       // minecraft:brain_coral_block
	874:  0.0,       // minecraft:brain_coral_fan
	884:  0.0,       // minecraft:brain_coral_wall_fan
	440:  0.5,       // minecraft:brewing_stand
	679:  6.0,       // minecraft:brick_slab
	424:  6.0,       // minecraft:brick_stairs
	924:  6.0,       // minecraft:brick_wall
	219:  6.0,       // minecraft:bricks
	738:  0.5,       // minecraft:brittle_ice
	638:  1.0,       // minecraft:brown_banner
	131:  0.2,       // minecraft:brown_bed
	1057: 0.1,       // minecraft:brown_candle
	1074: 0.5,       // minecraft:brown_candle_cake
	608:  0.1,       // minecraft:brown_carpet
	790:  1.8,       // minecraft:brown_concrete
	838:  0.5,       // minecraft:brown_concrete_powder
	822:  1.8,       // minecraft:brown_concrete_slab
	806:  1.8,       // minecraft:brown_concrete_stairs
	774:  1.4,       // minecraft:brown_glazed_terracotta
	215:  0.0,       // minecraft:brown_mushroom
	392:  0.2,       // minecraft:brown_mushroom_block
	758:  2.0,       // minecraft:brown_shulker_box
	365:  0.3,       // minecraft:brown_stained_glass
	569:  0.3,       // minecraft:brown_stained_glass_pane
	553:  4.2,       // minecraft:brown_terracotta
	654:  1.0,       // minecraft:brown_wall_banner
	163:  0.8,       // minecraft:brown_wool
	195:  0.8,       // minecraft:brown_wool_slab
	179:  0.8,       // minecraft:brown_wool_stairs
	896:  0.0,       // minecraft:bubble_column
	865:  0.0,       // minecraft:bubble_coral
	855:  6.0,       // minecraft:bubble_coral_block
	875:  0.0,       // minecraft:bubble_coral_fan
	885:  0.0,       // minecraft:bubble_coral_wall_fan
	1080: 1.5,       // minecraft:budding_amethyst
	143:  0.0,       // minecraft:bush
	332:  0.4,       // minecraft:cactus
	333:  0.0,       // minecraft:cactus_flower
	351:  0.5,       // minecraft:cake
	1126: 0.75,      // minecraft:calcite
	1127: 0.75,      // minecraft:calcite_pillar
	1128: 0.75,      // minecraft:calcite_slab
	1129: 0.75,      // minecraft:calcite_stairs
	1130: 0.75,      // minecraft:calcite_wall
	1142: 1.5,       // minecraft:calibrated_sculk_sensor
	959:  2.0,       // minecraft:campfire
	1044: 0.1,       // minecraft:candle
	1061: 0.5,       // minecraft:candle_cake
	497:  0.0,       // minecraft:carrots
	942:  2.5,       // minecraft:cartography_table
	349:  1.0,       // minecraft:carved_pumpkin
	441:  2.0,       // minecraft:cauldron
	895:  0.0,       // minecraft:cave_air
	1250: 0.0,       // minecraft:cave_vines
	1251: 0.0,       // minecraft:cave_vines_plant
	736:  3600000.0, // minecraft:chain_command_block
	504:  0.5,       // minecraft:cherry_button
	715:  3.0,       // minecraft:cherry_door
	705:  3.0,       // minecraft:cherry_fence
	695:  3.0,       // minecraft:cherry_fence_gate
	284:  1.0,       // minecraft:cherry_hanging_sign
	99:   0.2,       // minecraft:cherry_leaves
	56:   2.0,       // minecraft:cherry_log
	18:   3.0,       // minecraft:cherry_planks
	314:  0.5,       // minecraft:cherry_pressure_plate
	31:   0.0,       // minecraft:cherry_sapling
	226:  3.0,       // minecraft:cherry_shelf
	258:  1.0,       // minecraft:cherry_sign
	667:  3.0,       // minecraft:cherry_slab
	574:  3.0,       // minecraft:cherry_stairs
	374:  3.0,       // minecraft:cherry_trapdoor
	297:  1.0,       // minecraft:cherry_wall_hanging_sign
	273:  1.0,       // minecraft:cherry_wall_sign
	80:   2.0,       // minecraft:cherry_wood
	245:  2.5,       // minecraft:chest
	525:  1200.0,    // minecraft:chipped_anvil
	222:  1.5,       // minecraft:chiseled_bookshelf
	1125: 6.0,       // minecraft:chiseled_cinnabar
	1166: 6.0,       // minecraft:chiseled_copper
	1283: 6.0,       // minecraft:chiseled_deepslate
	1041: 6.0,       // minecraft:chiseled_nether_bricks
	619:  0.5,       // minecraft:chiseled_packed_ice
	1031: 6.0,       // minecraft:chiseled_polished_blackstone
	536:  0.8,       // minecraft:chiseled_quartz_block
	659:  0.8,       // minecraft:chiseled_red_sandstone
	434:  6.0,       // minecraft:chiseled_resin_bricks
	116:  0.8,       // minecraft:chiseled_sandstone
	1147: 6.0,       // minecraft:chiseled_soulshale
	383:  6.0,       // minecraft:chiseled_stone_bricks
	1112: 6.0,       // minecraft:chiseled_sulfur
	1093: 6.0,       // minecraft:chiseled_tuff
	1098: 6.0,       // minecraft:chiseled_tuff_bricks
	723:  0.4,       // minecraft:chorus_flower
	722:  0.4,       // minecraft:chorus_plant
	1113: 6.0,       // minecraft:cinnabar
	1122: 6.0,       // minecraft:cinnabar_brick_slab
	1123: 6.0,       // minecraft:cinnabar_brick_stairs
	1124: 6.0,       // minecraft:cinnabar_brick_wall
	1121: 6.0,       // minecraft:cinnabar_bricks
	1114: 6.0,       // minecraft:cinnabar_slab
	1115: 6.0,       // minecraft:cinnabar_stairs
	1116: 6.0,       // minecraft:cinnabar_wall
	334:  0.6,       // minecraft:clay
	1307: 0.0,       // minecraft:closed_eyeblossom
	613:  6.0,       // minecraft:coal_block
	48:   3.0,       // minecraft:coal_ore
	10:   0.5,       // minecraft:coarse_dirt
	1267: 6.0,       // minecraft:cobbled_deepslate
	1269: 6.0,       // minecraft:cobbled_deepslate_slab
	1268: 6.0,       // minecraft:cobbled_deepslate_stairs
	1270: 6.0,       // minecraft:cobbled_deepslate_wall
	12:   6.0,       // minecraft:cobblestone
	678:  6.0,       // minecraft:cobblestone_slab
	268:  6.0,       // minecraft:cobblestone_stairs
	464:  6.0,       // minecraft:cobblestone_wall
	139:  4.0,       // minecraft:cobweb
	450:  3.0,       // minecraft:cocoa
	462:  3600000.0, // minecraft:command_block
	530:  0.0,       // minecraft:comparator
	1009: 0.6,       // minecraft:composter
	890:  3.0,       // minecraft:conduit
	396:  6.0,       // minecraft:copper_bars
	1148: 6.0,       // minecraft:copper_block
	1214: 6.0,       // minecraft:copper_bulb
	405:  6.0,       // minecraft:copper_chain
	1222: 6.0,       // minecraft:copper_chest
	1190: 6.0,       // minecraft:copper_door
	1230: 6.0,       // minecraft:copper_golem_statue
	1206: 6.0,       // minecraft:copper_grate
	951:  3.5,       // minecraft:copper_lantern
	1156: 3.0,       // minecraft:copper_ore
	345:  0.0,       // minecraft:copper_torch
	1198: 6.0,       // minecraft:copper_trapdoor
	346:  0.0,       // minecraft:copper_wall_torch
	212:  0.0,       // minecraft:cornflower
	1284: 6.0,       // minecraft:cracked_deepslate_bricks
	1285: 6.0,       // minecraft:cracked_deepslate_tiles
	1042: 6.0,       // minecraft:cracked_nether_bricks
	1030: 6.0,       // minecraft:cracked_polished_blackstone_bricks
	382:  6.0,       // minecraft:cracked_stone_bricks
	1299: 3.5,       // minecraft:crafter
	250:  2.5,       // minecraft:crafting_table
	243:  10.0,      // minecraft:creaking_heart
	518:  1.0,       // minecraft:creeper_head
	519:  1.0,       // minecraft:creeper_wall_head
	997:  0.5,       // minecraft:crimson_button
	999:  3.0,       // minecraft:crimson_door
	989:  3.0,       // minecraft:crimson_fence
	993:  3.0,       // minecraft:crimson_fence_gate
	976:  0.0,       // minecraft:crimson_fungus
	288:  1.0,       // minecraft:crimson_hanging_sign
	973:  2.0,       // minecraft:crimson_hyphae
	975:  0.4,       // minecraft:crimson_nylium
	983:  3.0,       // minecraft:crimson_planks
	987:  0.5,       // minecraft:crimson_pressure_plate
	982:  0.0,       // minecraft:crimson_roots
	227:  3.0,       // minecraft:crimson_shelf
	1001: 1.0,       // minecraft:crimson_sign
	985:  3.0,       // minecraft:crimson_slab
	995:  3.0,       // minecraft:crimson_stairs
	971:  2.0,       // minecraft:crimson_stem
	991:  3.0,       // minecraft:crimson_trapdoor
	303:  1.0,       // minecraft:crimson_wall_hanging_sign
	1003: 1.0,       // minecraft:crimson_wall_sign
	1017: 1200.0,    // minecraft:crying_obsidian
	1158: 6.0,       // minecraft:cut_copper
	1182: 6.0,       // minecraft:cut_copper_slab
	1174: 6.0,       // minecraft:cut_copper_stairs
	660:  0.8,       // minecraft:cut_red_sandstone
	685:  0.8,       // minecraft:cut_red_sandstone_slab
	117:  0.8,       // minecraft:cut_sandstone
	676:  6.0,       // minecraft:cut_sandstone_slab
	635:  1.0,       // minecraft:cyan_banner
	128:  0.2,       // minecraft:cyan_bed
	1054: 0.1,       // minecraft:cyan_candle
	1071: 0.5,       // minecraft:cyan_candle_cake
	605:  0.1,       // minecraft:cyan_carpet
	787:  1.8,       // minecraft:cyan_concrete
	835:  0.5,       // minecraft:cyan_concrete_powder
	819:  1.8,       // minecraft:cyan_concrete_slab
	803:  1.8,       // minecraft:cyan_concrete_stairs
	771:  1.4,       // minecraft:cyan_glazed_terracotta
	755:  2.0,       // minecraft:cyan_shulker_box
	362:  0.3,       // minecraft:cyan_stained_glass
	566:  0.3,       // minecraft:cyan_stained_glass_pane
	550:  4.2,       // minecraft:cyan_terracotta
	651:  1.0,       // minecraft:cyan_wall_banner
	160:  0.8,       // minecraft:cyan_wool
	192:  0.8,       // minecraft:cyan_wool_slab
	176:  0.8,       // minecraft:cyan_wool_stairs
	526:  1200.0,    // minecraft:damaged_anvil
	200:  0.0,       // minecraft:dandelion
	505:  0.5,       // minecraft:dark_oak_button
	716:  3.0,       // minecraft:dark_oak_door
	706:  3.0,       // minecraft:dark_oak_fence
	696:  3.0,       // minecraft:dark_oak_fence_gate
	286:  1.0,       // minecraft:dark_oak_hanging_sign
	100:  0.2,       // minecraft:dark_oak_leaves
	57:   2.0,       // minecraft:dark_oak_log
	19:   3.0,       // minecraft:dark_oak_planks
	315:  0.5,       // minecraft:dark_oak_pressure_plate
	32:   0.0,       // minecraft:dark_oak_sapling
	228:  3.0,       // minecraft:dark_oak_shelf
	260:  1.0,       // minecraft:dark_oak_sign
	668:  3.0,       // minecraft:dark_oak_slab
	575:  3.0,       // minecraft:dark_oak_stairs
	375:  3.0,       // minecraft:dark_oak_trapdoor
	299:  1.0,       // minecraft:dark_oak_wall_hanging_sign
	275:  1.0,       // minecraft:dark_oak_wall_sign
	81:   2.0,       // minecraft:dark_oak_wood
	587:  6.0,       // minecraft:dark_prismarine
	593:  6.0,       // minecraft:dark_prismarine_slab
	590:  6.0,       // minecraft:dark_prismarine_stairs
	531:  0.2,       // minecraft:daylight_detector
	859:  0.0,       // minecraft:dead_brain_coral
	849:  6.0,       // minecraft:dead_brain_coral_block
	869:  0.0,       // minecraft:dead_brain_coral_fan
	879:  0.0,       // minecraft:dead_brain_coral_wall_fan
	860:  0.0,       // minecraft:dead_bubble_coral
	850:  6.0,       // minecraft:dead_bubble_coral_block
	870:  0.0,       // minecraft:dead_bubble_coral_fan
	880:  0.0,       // minecraft:dead_bubble_coral_wall_fan
	142:  0.0,       // minecraft:dead_bush
	861:  0.0,       // minecraft:dead_fire_coral
	851:  6.0,       // minecraft:dead_fire_coral_block
	871:  0.0,       // minecraft:dead_fire_coral_fan
	881:  0.0,       // minecraft:dead_fire_coral_wall_fan
	862:  0.0,       // minecraft:dead_horn_coral
	852:  6.0,       // minecraft:dead_horn_coral_block
	872:  0.0,       // minecraft:dead_horn_coral_fan
	882:  0.0,       // minecraft:dead_horn_coral_wall_fan
	858:  0.0,       // minecraft:dead_tube_coral
	848:  6.0,       // minecraft:dead_tube_coral_block
	868:  0.0,       // minecraft:dead_tube_coral_fan
	878:  0.0,       // minecraft:dead_tube_coral_wall_fan
	1298: 0.0,       // minecraft:decorated_pot
	1266: 6.0,       // minecraft:deepslate
	1281: 6.0,       // minecraft:deepslate_brick_slab
	1280: 6.0,       // minecraft:deepslate_brick_stairs
	1282: 6.0,       // minecraft:deepslate_brick_wall
	1279: 6.0,       // minecraft:deepslate_bricks
	49:   3.0,       // minecraft:deepslate_coal_ore
	1157: 3.0,       // minecraft:deepslate_copper_ore
	248:  3.0,       // minecraft:deepslate_diamond_ore
	454:  3.0,       // minecraft:deepslate_emerald_ore
	45:   3.0,       // minecraft:deepslate_gold_ore
	47:   3.0,       // minecraft:deepslate_iron_ore
	112:  3.0,       // minecraft:deepslate_lapis_ore
	321:  3.0,       // minecraft:deepslate_redstone_ore
	1277: 6.0,       // minecraft:deepslate_tile_slab
	1276: 6.0,       // minecraft:deepslate_tile_stairs
	1278: 6.0,       // minecraft:deepslate_tile_wall
	1275: 6.0,       // minecraft:deepslate_tiles
	137:  0.7,       // minecraft:detector_rail
	249:  6.0,       // minecraft:diamond_block
	247:  3.0,       // minecraft:diamond_ore
	4:    6.0,       // minecraft:diorite
	923:  6.0,       // minecraft:diorite_slab
	910:  6.0,       // minecraft:diorite_stairs
	936:  6.0,       // minecraft:diorite_wall
	9:    0.5,       // minecraft:dirt
	733:  0.65,      // minecraft:dirt_path
	114:  3.5,       // minecraft:dispenser
	448:  9.0,       // minecraft:dragon_egg
	520:  1.0,       // minecraft:dragon_head
	521:  1.0,       // minecraft:dragon_wall_head
	847:  0.0,       // minecraft:dried_ghast
	844:  2.5,       // minecraft:dried_kelp_block
	1246: 1.0,       // minecraft:dripstone_block
	540:  3.5,       // minecraft:dropper
	458:  6.0,       // minecraft:emerald_block
	453:  3.0,       // minecraft:emerald_ore
	439:  1200.0,    // minecraft:enchanting_table
	734:  3600000.0, // minecraft:end_gateway
	445:  3600000.0, // minecraft:end_portal
	446:  3600000.0, // minecraft:end_portal_frame
	721:  0.0,       // minecraft:end_rod
	447:  9.0,       // minecraft:end_stone
	916:  9.0,       // minecraft:end_stone_brick_slab
	902:  9.0,       // minecraft:end_stone_brick_stairs
	935:  9.0,       // minecraft:end_stone_brick_wall
	728:  9.0,       // minecraft:end_stone_bricks
	455:  600.0,     // minecraft:ender_chest
	1167: 6.0,       // minecraft:exposed_chiseled_copper
	1149: 6.0,       // minecraft:exposed_copper
	397:  6.0,       // minecraft:exposed_copper_bars
	1215: 6.0,       // minecraft:exposed_copper_bulb
	406:  6.0,       // minecraft:exposed_copper_chain
	1223: 6.0,       // minecraft:exposed_copper_chest
	1191: 6.0,       // minecraft:exposed_copper_door
	1231: 6.0,       // minecraft:exposed_copper_golem_statue
	1207: 6.0,       // minecraft:exposed_copper_grate
	952:  3.5,       // minecraft:exposed_copper_lantern
	1199: 6.0,       // minecraft:exposed_copper_trapdoor
	1159: 6.0,       // minecraft:exposed_cut_copper
	1183: 6.0,       // minecraft:exposed_cut_copper_slab
	1175: 6.0,       // minecraft:exposed_cut_copper_stairs
	1239: 6.0,       // minecraft:exposed_lightning_rod
	252:  0.6,       // minecraft:farmland
	141:  0.0,       // minecraft:fern
	240:  0.0,       // minecraft:fire
	866:  0.0,       // minecraft:fire_coral
	856:  6.0,       // minecraft:fire_coral_block
	876:  0.0,       // minecraft:fire_coral_fan
	886:  0.0,       // minecraft:fire_coral_wall_fan
	1310: 0.0,       // minecraft:firefly_bush
	943:  2.5,       // minecraft:fletching_table
	466:  0.0,       // minecraft:flower_pot
	1254: 0.0,       // minecraft:flowering_azalea
	107:  0.2,       // minecraft:flowering_azalea_leaves
	1296: 0.0,       // minecraft:frogspawn
	737:  0.5,       // minecraft:frosted_ice
	253:  3.5,       // minecraft:furnace
	1035: 6.0,       // minecraft:gilded_blackstone
	110:  0.3,       // minecraft:glass
	413:  0.3,       // minecraft:glass_pane
	421:  0.2,       // minecraft:glow_lichen
	347:  0.3,       // minecraft:glowstone
	217:  6.0,       // minecraft:gold_block
	44:   3.0,       // minecraft:gold_ore
	201:  0.0,       // minecraft:golden_dandelion
	2:    6.0,       // minecraft:granite
	919:  6.0,       // minecraft:granite_slab
	906:  6.0,       // minecraft:granite_stairs
	928:  6.0,       // minecraft:granite_wall
	8:    0.6,       // minecraft:grass_block
	42:   0.6,       // minecraft:gravel
	633:  1.0,       // minecraft:gray_banner
	126:  0.2,       // minecraft:gray_bed
	1052: 0.1,       // minecraft:gray_candle
	1069: 0.5,       // minecraft:gray_candle_cake
	603:  0.1,       // minecraft:gray_carpet
	785:  1.8,       // minecraft:gray_concrete
	833:  0.5,       // minecraft:gray_concrete_powder
	817:  1.8,       // minecraft:gray_concrete_slab
	801:  1.8,       // minecraft:gray_concrete_stairs
	769:  1.4,       // minecraft:gray_glazed_terracotta
	753:  2.0,       // minecraft:gray_shulker_box
	360:  0.3,       // minecraft:gray_stained_glass
	564:  0.3,       // minecraft:gray_stained_glass_pane
	548:  4.2,       // minecraft:gray_terracotta
	649:  1.0,       // minecraft:gray_wall_banner
	158:  0.8,       // minecraft:gray_wool
	190:  0.8,       // minecraft:gray_wool_slab
	174:  0.8,       // minecraft:gray_wool_stairs
	639:  1.0,       // minecraft:green_banner
	132:  0.2,       // minecraft:green_bed
	1058: 0.1,       // minecraft:green_candle
	1075: 0.5,       // minecraft:green_candle_cake
	609:  0.1,       // minecraft:green_carpet
	791:  1.8,       // minecraft:green_concrete
	839:  0.5,       // minecraft:green_concrete_powder
	823:  1.8,       // minecraft:green_concrete_slab
	807:  1.8,       // minecraft:green_concrete_stairs
	775:  1.4,       // minecraft:green_glazed_terracotta
	759:  2.0,       // minecraft:green_shulker_box
	366:  0.3,       // minecraft:green_stained_glass
	570:  0.3,       // minecraft:green_stained_glass_pane
	554:  4.2,       // minecraft:green_terracotta
	655:  1.0,       // minecraft:green_wall_banner
	164:  0.8,       // minecraft:green_wool
	196:  0.8,       // minecraft:green_wool_slab
	180:  0.8,       // minecraft:green_wool_stairs
	944:  6.0,       // minecraft:grindstone
	1263: 0.0,       // minecraft:hanging_roots
	595:  0.5,       // minecraft:hay_block
	1302: 1200.0,    // minecraft:heavy_core
	529:  0.5,       // minecraft:heavy_weighted_pressure_plate
	1013: 0.0,       // minecraft:honey_block
	1014: 0.6,       // minecraft:honeycomb_block
	534:  4.8,       // minecraft:hopper
	867:  0.0,       // minecraft:horn_coral
	857:  6.0,       // minecraft:horn_coral_block
	877:  0.0,       // minecraft:horn_coral_fan
	887:  0.0,       // minecraft:horn_coral_wall_fan
	326:  0.5,       // minecraft:ice
	1079: 1.5,       // minecraft:ice_crystal
	1247: 0.5,       // minecraft:icicle
	391:  0.75,      // minecraft:infested_chiseled_stone_bricks
	387:  0.75,      // minecraft:infested_cobblestone
	390:  0.75,      // minecraft:infested_cracked_stone_bricks
	1286: 0.75,      // minecraft:infested_deepslate
	389:  0.75,      // minecraft:infested_mossy_stone_bricks
	386:  0.75,      // minecraft:infested_stone
	388:  0.75,      // minecraft:infested_stone_bricks
	395:  6.0,       // minecraft:iron_bars
	218:  6.0,       // minecraft:iron_block
	404:  6.0,       // minecraft:iron_chain
	308:  5.0,       // minecraft:iron_door
	46:   3.0,       // minecraft:iron_ore
	584:  5.0,       // minecraft:iron_trapdoor
	350:  1.0,       // minecraft:jack_o_lantern
	1006: 3600000.0, // minecraft:jigsaw
	336:  6.0,       // minecraft:jukebox
	502:  0.5,       // minecraft:jungle_button
	713:  3.0,       // minecraft:jungle_door
	703:  3.0,       // minecraft:jungle_fence
	693:  3.0,       // minecraft:jungle_fence_gate
	285:  1.0,       // minecraft:jungle_hanging_sign
	97:   0.2,       // minecraft:jungle_leaves
	54:   2.0,       // minecraft:jungle_log
	16:   3.0,       // minecraft:jungle_planks
	312:  0.5,       // minecraft:jungle_pressure_plate
	29:   0.0,       // minecraft:jungle_sapling
	229:  3.0,       // minecraft:jungle_shelf
	259:  1.0,       // minecraft:jungle_sign
	665:  3.0,       // minecraft:jungle_slab
	461:  3.0,       // minecraft:jungle_stairs
	372:  3.0,       // minecraft:jungle_trapdoor
	298:  1.0,       // minecraft:jungle_wall_hanging_sign
	274:  1.0,       // minecraft:jungle_wall_sign
	78:   2.0,       // minecraft:jungle_wood
	842:  0.0,       // minecraft:kelp
	843:  0.0,       // minecraft:kelp_plant
	266:  0.4,       // minecraft:ladder
	949:  3.5,       // minecraft:lantern
	113:  3.0,       // minecraft:lapis_block
	111:  3.0,       // minecraft:lapis_ore
	1082: 1.5,       // minecraft:large_amethyst_bud
	625:  0.0,       // minecraft:large_fern
	38:   100.0,     // minecraft:lava
	443:  2.0,       // minecraft:lava_cauldron
	1258: 0.0,       // minecraft:leaf_litter
	945:  2.5,       // minecraft:lectern
	306:  0.5,       // minecraft:lever
	583:  3600000.8, // minecraft:light
	629:  1.0,       // minecraft:light_blue_banner
	122:  0.2,       // minecraft:light_blue_bed
	1048: 0.1,       // minecraft:light_blue_candle
	1065: 0.5,       // minecraft:light_blue_candle_cake
	599:  0.1,       // minecraft:light_blue_carpet
	781:  1.8,       // minecraft:light_blue_concrete
	829:  0.5,       // minecraft:light_blue_concrete_powder
	813:  1.8,       // minecraft:light_blue_concrete_slab
	797:  1.8,       // minecraft:light_blue_concrete_stairs
	765:  1.4,       // minecraft:light_blue_glazed_terracotta
	749:  2.0,       // minecraft:light_blue_shulker_box
	356:  0.3,       // minecraft:light_blue_stained_glass
	560:  0.3,       // minecraft:light_blue_stained_glass_pane
	544:  4.2,       // minecraft:light_blue_terracotta
	645:  1.0,       // minecraft:light_blue_wall_banner
	154:  0.8,       // minecraft:light_blue_wool
	186:  0.8,       // minecraft:light_blue_wool_slab
	170:  0.8,       // minecraft:light_blue_wool_stairs
	634:  1.0,       // minecraft:light_gray_banner
	127:  0.2,       // minecraft:light_gray_bed
	1053: 0.1,       // minecraft:light_gray_candle
	1070: 0.5,       // minecraft:light_gray_candle_cake
	604:  0.1,       // minecraft:light_gray_carpet
	786:  1.8,       // minecraft:light_gray_concrete
	834:  0.5,       // minecraft:light_gray_concrete_powder
	818:  1.8,       // minecraft:light_gray_concrete_slab
	802:  1.8,       // minecraft:light_gray_concrete_stairs
	770:  1.4,       // minecraft:light_gray_glazed_terracotta
	754:  2.0,       // minecraft:light_gray_shulker_box
	361:  0.3,       // minecraft:light_gray_stained_glass
	565:  0.3,       // minecraft:light_gray_stained_glass_pane
	549:  4.2,       // minecraft:light_gray_terracotta
	650:  1.0,       // minecraft:light_gray_wall_banner
	159:  0.8,       // minecraft:light_gray_wool
	191:  0.8,       // minecraft:light_gray_wool_slab
	175:  0.8,       // minecraft:light_gray_wool_stairs
	528:  0.5,       // minecraft:light_weighted_pressure_plate
	1238: 6.0,       // minecraft:lightning_rod
	621:  0.0,       // minecraft:lilac
	214:  0.0,       // minecraft:lily_of_the_valley
	428:  0.0,       // minecraft:lily_pad
	631:  1.0,       // minecraft:lime_banner
	124:  0.2,       // minecraft:lime_bed
	1050: 0.1,       // minecraft:lime_candle
	1067: 0.5,       // minecraft:lime_candle_cake
	601:  0.1,       // minecraft:lime_carpet
	783:  1.8,       // minecraft:lime_concrete
	831:  0.5,       // minecraft:lime_concrete_powder
	815:  1.8,       // minecraft:lime_concrete_slab
	799:  1.8,       // minecraft:lime_concrete_stairs
	767:  1.4,       // minecraft:lime_glazed_terracotta
	751:  2.0,       // minecraft:lime_shulker_box
	358:  0.3,       // minecraft:lime_stained_glass
	562:  0.3,       // minecraft:lime_stained_glass_pane
	546:  4.2,       // minecraft:lime_terracotta
	647:  1.0,       // minecraft:lime_wall_banner
	156:  0.8,       // minecraft:lime_wool
	188:  0.8,       // minecraft:lime_wool_slab
	172:  0.8,       // minecraft:lime_wool_stairs
	1023: 3.5,       // minecraft:lodestone
	938:  2.5,       // minecraft:loom
	628:  1.0,       // minecraft:magenta_banner
	121:  0.2,       // minecraft:magenta_bed
	1047: 0.1,       // minecraft:magenta_candle
	1064: 0.5,       // minecraft:magenta_candle_cake
	598:  0.1,       // minecraft:magenta_carpet
	780:  1.8,       // minecraft:magenta_concrete
	828:  0.5,       // minecraft:magenta_concrete_powder
	812:  1.8,       // minecraft:magenta_concrete_slab
	796:  1.8,       // minecraft:magenta_concrete_stairs
	764:  1.4,       // minecraft:magenta_glazed_terracotta
	748:  2.0,       // minecraft:magenta_shulker_box
	355:  0.3,       // minecraft:magenta_stained_glass
	559:  0.3,       // minecraft:magenta_stained_glass_pane
	543:  4.2,       // minecraft:magenta_terracotta
	644:  1.0,       // minecraft:magenta_wall_banner
	153:  0.8,       // minecraft:magenta_wool
	185:  0.8,       // minecraft:magenta_wool_slab
	169:  0.8,       // minecraft:magenta_wool_stairs
	739:  0.5,       // minecraft:magma_block
	507:  0.5,       // minecraft:mangrove_button
	718:  3.0,       // minecraft:mangrove_door
	708:  3.0,       // minecraft:mangrove_fence
	698:  3.0,       // minecraft:mangrove_fence_gate
	290:  1.0,       // minecraft:mangrove_hanging_sign
	102:  0.2,       // minecraft:mangrove_leaves
	59:   2.0,       // minecraft:mangrove_log
	22:   3.0,       // minecraft:mangrove_planks
	317:  0.5,       // minecraft:mangrove_pressure_plate
	34:   0.0,       // minecraft:mangrove_propagule
	61:   0.7,       // minecraft:mangrove_roots
	230:  3.0,       // minecraft:mangrove_shelf
	262:  1.0,       // minecraft:mangrove_sign
	670:  3.0,       // minecraft:mangrove_slab
	577:  3.0,       // minecraft:mangrove_stairs
	377:  3.0,       // minecraft:mangrove_trapdoor
	301:  1.0,       // minecraft:mangrove_wall_hanging_sign
	277:  1.0,       // minecraft:mangrove_wall_sign
	82:   2.0,       // minecraft:mangrove_wood
	1083: 1.5,       // minecraft:medium_amethyst_bud
	415:  1.0,       // minecraft:melon
	419:  0.0,       // minecraft:melon_stem
	1259: 0.1,       // minecraft:moss_block
	1255: 0.1,       // minecraft:moss_carpet
	236:  6.0,       // minecraft:mossy_cobblestone
	915:  6.0,       // minecraft:mossy_cobblestone_slab
	901:  6.0,       // minecraft:mossy_cobblestone_stairs
	465:  6.0,       // minecraft:mossy_cobblestone_wall
	913:  6.0,       // minecraft:mossy_stone_brick_slab
	899:  6.0,       // minecraft:mossy_stone_brick_stairs
	927:  6.0,       // minecraft:mossy_stone_brick_wall
	381:  6.0,       // minecraft:mossy_stone_bricks
	199:  0.0,       // minecraft:moving_piston
	1265: 0.5,       // minecraft:mud
	681:  3.0,       // minecraft:mud_brick_slab
	426:  3.0,       // minecraft:mud_brick_stairs
	930:  3.0,       // minecraft:mud_brick_wall
	385:  3.0,       // minecraft:mud_bricks
	62:   0.7,       // minecraft:muddy_mangrove_roots
	394:  0.2,       // minecraft:mushroom_stem
	427:  0.6,       // minecraft:mycelium
	436:  6.0,       // minecraft:nether_brick_fence
	682:  6.0,       // minecraft:nether_brick_slab
	437:  6.0,       // minecraft:nether_brick_stairs
	931:  6.0,       // minecraft:nether_brick_wall
	435:  6.0,       // minecraft:nether_bricks
	50:   3.0,       // minecraft:nether_gold_ore
	348:  0.0,       // minecraft:nether_portal
	533:  3.0,       // minecraft:nether_quartz_ore
	970:  0.0,       // minecraft:nether_sprouts
	438:  0.0,       // minecraft:nether_wart
	740:  1.0,       // minecraft:nether_wart_block
	1015: 1200.0,    // minecraft:netherite_block
	338:  0.4,       // minecraft:netherrack
	118:  0.8,       // minecraft:note_block
	499:  0.5,       // minecraft:oak_button
	265:  3.0,       // minecraft:oak_door
	337:  3.0,       // minecraft:oak_fence
	423:  3.0,       // minecraft:oak_fence_gate
	280:  1.0,       // minecraft:oak_hanging_sign
	94:   0.2,       // minecraft:oak_leaves
	51:   2.0,       // minecraft:oak_log
	13:   3.0,       // minecraft:oak_planks
	309:  0.5,       // minecraft:oak_pressure_plate
	26:   0.0,       // minecraft:oak_sapling
	231:  3.0,       // minecraft:oak_shelf
	254:  1.0,       // minecraft:oak_sign
	662:  3.0,       // minecraft:oak_slab
	244:  3.0,       // minecraft:oak_stairs
	369:  3.0,       // minecraft:oak_trapdoor
	293:  1.0,       // minecraft:oak_wall_hanging_sign
	269:  1.0,       // minecraft:oak_wall_sign
	75:   2.0,       // minecraft:oak_wood
	744:  3.0,       // minecraft:observer
	237:  1200.0,    // minecraft:obsidian
	1293: 0.3,       // minecraft:ochre_froglight
	1306: 0.0,       // minecraft:open_eyeblossom
	627:  1.0,       // minecraft:orange_banner
	120:  0.2,       // minecraft:orange_bed
	1046: 0.1,       // minecraft:orange_candle
	1063: 0.5,       // minecraft:orange_candle_cake
	597:  0.1,       // minecraft:orange_carpet
	779:  1.8,       // minecraft:orange_concrete
	827:  0.5,       // minecraft:orange_concrete_powder
	811:  1.8,       // minecraft:orange_concrete_slab
	795:  1.8,       // minecraft:orange_concrete_stairs
	763:  1.4,       // minecraft:orange_glazed_terracotta
	104:  0.2,       // minecraft:orange_poplar_leaves
	747:  2.0,       // minecraft:orange_shulker_box
	354:  0.3,       // minecraft:orange_stained_glass
	558:  0.3,       // minecraft:orange_stained_glass_pane
	542:  4.2,       // minecraft:orange_terracotta
	208:  0.0,       // minecraft:orange_tulip
	643:  1.0,       // minecraft:orange_wall_banner
	152:  0.8,       // minecraft:orange_wool
	184:  0.8,       // minecraft:orange_wool_slab
	168:  0.8,       // minecraft:orange_wool_stairs
	211:  0.0,       // minecraft:oxeye_daisy
	1169: 6.0,       // minecraft:oxidized_chiseled_copper
	1151: 6.0,       // minecraft:oxidized_copper
	399:  6.0,       // minecraft:oxidized_copper_bars
	1217: 6.0,       // minecraft:oxidized_copper_bulb
	408:  6.0,       // minecraft:oxidized_copper_chain
	1225: 6.0,       // minecraft:oxidized_copper_chest
	1193: 6.0,       // minecraft:oxidized_copper_door
	1233: 6.0,       // minecraft:oxidized_copper_golem_statue
	1209: 6.0,       // minecraft:oxidized_copper_grate
	954:  3.5,       // minecraft:oxidized_copper_lantern
	1201: 6.0,       // minecraft:oxidized_copper_trapdoor
	1161: 6.0,       // minecraft:oxidized_cut_copper
	1185: 6.0,       // minecraft:oxidized_cut_copper_slab
	1177: 6.0,       // minecraft:oxidized_cut_copper_stairs
	1241: 6.0,       // minecraft:oxidized_lightning_rod
	614:  0.5,       // minecraft:packed_ice
	616:  0.5,       // minecraft:packed_ice_brick_slab
	617:  0.5,       // minecraft:packed_ice_brick_stairs
	618:  0.5,       // minecraft:packed_ice_brick_wall
	615:  0.5,       // minecraft:packed_ice_bricks
	384:  3.0,       // minecraft:packed_mud
	1305: 0.0,       // minecraft:pale_hanging_moss
	1303: 0.1,       // minecraft:pale_moss_block
	1304: 0.1,       // minecraft:pale_moss_carpet
	506:  0.5,       // minecraft:pale_oak_button
	717:  3.0,       // minecraft:pale_oak_door
	707:  3.0,       // minecraft:pale_oak_fence
	697:  3.0,       // minecraft:pale_oak_fence_gate
	287:  1.0,       // minecraft:pale_oak_hanging_sign
	101:  0.2,       // minecraft:pale_oak_leaves
	58:   2.0,       // minecraft:pale_oak_log
	21:   3.0,       // minecraft:pale_oak_planks
	316:  0.5,       // minecraft:pale_oak_pressure_plate
	33:   0.0,       // minecraft:pale_oak_sapling
	232:  3.0,       // minecraft:pale_oak_shelf
	261:  1.0,       // minecraft:pale_oak_sign
	669:  3.0,       // minecraft:pale_oak_slab
	576:  3.0,       // minecraft:pale_oak_stairs
	376:  3.0,       // minecraft:pale_oak_trapdoor
	300:  1.0,       // minecraft:pale_oak_wall_hanging_sign
	276:  1.0,       // minecraft:pale_oak_wall_sign
	20:   2.0,       // minecraft:pale_oak_wood
	1295: 0.3,       // minecraft:pearlescent_froglight
	623:  0.0,       // minecraft:peony
	677:  6.0,       // minecraft:petrified_oak_slab
	522:  1.0,       // minecraft:piglin_head
	523:  1.0,       // minecraft:piglin_wall_head
	632:  1.0,       // minecraft:pink_banner
	125:  0.2,       // minecraft:pink_bed
	1051: 0.1,       // minecraft:pink_candle
	1068: 0.5,       // minecraft:pink_candle_cake
	602:  0.1,       // minecraft:pink_carpet
	784:  1.8,       // minecraft:pink_concrete
	832:  0.5,       // minecraft:pink_concrete_powder
	816:  1.8,       // minecraft:pink_concrete_slab
	800:  1.8,       // minecraft:pink_concrete_stairs
	768:  1.4,       // minecraft:pink_glazed_terracotta
	1256: 0.0,       // minecraft:pink_petals
	752:  2.0,       // minecraft:pink_shulker_box
	359:  0.3,       // minecraft:pink_stained_glass
	563:  0.3,       // minecraft:pink_stained_glass_pane
	547:  4.2,       // minecraft:pink_terracotta
	210:  0.0,       // minecraft:pink_tulip
	648:  1.0,       // minecraft:pink_wall_banner
	157:  0.8,       // minecraft:pink_wool
	189:  0.8,       // minecraft:pink_wool_slab
	173:  0.8,       // minecraft:pink_wool_stairs
	149:  1.5,       // minecraft:piston
	150:  1.5,       // minecraft:piston_head
	730:  0.0,       // minecraft:pitcher_crop
	731:  0.0,       // minecraft:pitcher_plant
	516:  1.0,       // minecraft:player_head
	517:  1.0,       // minecraft:player_wall_head
	11:   0.5,       // minecraft:podzol
	1248: 3.0,       // minecraft:pointed_dripstone
	7:    6.0,       // minecraft:polished_andesite
	922:  6.0,       // minecraft:polished_andesite_slab
	909:  6.0,       // minecraft:polished_andesite_stairs
	342:  4.2,       // minecraft:polished_basalt
	1028: 6.0,       // minecraft:polished_blackstone
	1032: 6.0,       // minecraft:polished_blackstone_brick_slab
	1033: 6.0,       // minecraft:polished_blackstone_brick_stairs
	1034: 6.0,       // minecraft:polished_blackstone_brick_wall
	1029: 6.0,       // minecraft:polished_blackstone_bricks
	1039: 0.5,       // minecraft:polished_blackstone_button
	1038: 0.5,       // minecraft:polished_blackstone_pressure_plate
	1037: 6.0,       // minecraft:polished_blackstone_slab
	1036: 6.0,       // minecraft:polished_blackstone_stairs
	1040: 6.0,       // minecraft:polished_blackstone_wall
	1131: 0.75,      // minecraft:polished_calcite
	1136: 0.75,      // minecraft:polished_calcite_brick_slab
	1137: 0.75,      // minecraft:polished_calcite_brick_stairs
	1138: 0.75,      // minecraft:polished_calcite_brick_wall
	1135: 0.75,      // minecraft:polished_calcite_bricks
	1132: 0.75,      // minecraft:polished_calcite_slab
	1133: 0.75,      // minecraft:polished_calcite_stairs
	1134: 0.75,      // minecraft:polished_calcite_wall
	1117: 6.0,       // minecraft:polished_cinnabar
	1118: 6.0,       // minecraft:polished_cinnabar_slab
	1119: 6.0,       // minecraft:polished_cinnabar_stairs
	1120: 6.0,       // minecraft:polished_cinnabar_wall
	1271: 6.0,       // minecraft:polished_deepslate
	1273: 6.0,       // minecraft:polished_deepslate_slab
	1272: 6.0,       // minecraft:polished_deepslate_stairs
	1274: 6.0,       // minecraft:polished_deepslate_wall
	5:    6.0,       // minecraft:polished_diorite
	914:  6.0,       // minecraft:polished_diorite_slab
	900:  6.0,       // minecraft:polished_diorite_stairs
	3:    6.0,       // minecraft:polished_granite
	911:  6.0,       // minecraft:polished_granite_slab
	897:  6.0,       // minecraft:polished_granite_stairs
	1104: 6.0,       // minecraft:polished_sulfur
	1105: 6.0,       // minecraft:polished_sulfur_slab
	1106: 6.0,       // minecraft:polished_sulfur_stairs
	1107: 6.0,       // minecraft:polished_sulfur_wall
	1089: 6.0,       // minecraft:polished_tuff
	1090: 6.0,       // minecraft:polished_tuff_slab
	1091: 6.0,       // minecraft:polished_tuff_stairs
	1092: 6.0,       // minecraft:polished_tuff_wall
	508:  0.5,       // minecraft:poplar_button
	719:  3.0,       // minecraft:poplar_door
	709:  3.0,       // minecraft:poplar_fence
	699:  3.0,       // minecraft:poplar_fence_gate
	291:  1.0,       // minecraft:poplar_hanging_sign
	60:   2.0,       // minecraft:poplar_log
	23:   3.0,       // minecraft:poplar_planks
	318:  0.5,       // minecraft:poplar_pressure_plate
	35:   0.0,       // minecraft:poplar_sapling
	233:  3.0,       // minecraft:poplar_shelf
	263:  1.0,       // minecraft:poplar_sign
	671:  3.0,       // minecraft:poplar_slab
	578:  3.0,       // minecraft:poplar_stairs
	378:  3.0,       // minecraft:poplar_trapdoor
	302:  1.0,       // minecraft:poplar_wall_hanging_sign
	278:  1.0,       // minecraft:poplar_wall_sign
	83:   2.0,       // minecraft:poplar_wood
	203:  0.0,       // minecraft:poppy
	498:  0.0,       // minecraft:potatoes
	1100: 6.0,       // minecraft:potent_sulfur
	472:  0.0,       // minecraft:potted_acacia_sapling
	483:  0.0,       // minecraft:potted_allium
	1291: 0.0,       // minecraft:potted_azalea_bush
	484:  0.0,       // minecraft:potted_azure_bluet
	893:  0.0,       // minecraft:potted_bamboo
	470:  0.0,       // minecraft:potted_birch_sapling
	482:  0.0,       // minecraft:potted_blue_orchid
	494:  0.0,       // minecraft:potted_brown_mushroom
	496:  0.0,       // minecraft:potted_cactus
	473:  0.0,       // minecraft:potted_cherry_sapling
	1309: 0.0,       // minecraft:potted_closed_eyeblossom
	490:  0.0,       // minecraft:potted_cornflower
	1019: 0.0,       // minecraft:potted_crimson_fungus
	1021: 0.0,       // minecraft:potted_crimson_roots
	479:  0.0,       // minecraft:potted_dandelion
	474:  0.0,       // minecraft:potted_dark_oak_sapling
	495:  0.0,       // minecraft:potted_dead_bush
	478:  0.0,       // minecraft:potted_fern
	1292: 0.0,       // minecraft:potted_flowering_azalea_bush
	480:  0.0,       // minecraft:potted_golden_dandelion
	471:  0.0,       // minecraft:potted_jungle_sapling
	491:  0.0,       // minecraft:potted_lily_of_the_valley
	477:  0.0,       // minecraft:potted_mangrove_propagule
	468:  0.0,       // minecraft:potted_oak_sapling
	1308: 0.0,       // minecraft:potted_open_eyeblossom
	486:  0.0,       // minecraft:potted_orange_tulip
	489:  0.0,       // minecraft:potted_oxeye_daisy
	475:  0.0,       // minecraft:potted_pale_oak_sapling
	488:  0.0,       // minecraft:potted_pink_tulip
	476:  0.0,       // minecraft:potted_poplar_sapling
	481:  0.0,       // minecraft:potted_poppy
	493:  0.0,       // minecraft:potted_red_mushroom
	485:  0.0,       // minecraft:potted_red_tulip
	469:  0.0,       // minecraft:potted_spruce_sapling
	467:  0.0,       // minecraft:potted_torchflower
	1020: 0.0,       // minecraft:potted_warped_fungus
	1022: 0.0,       // minecraft:potted_warped_roots
	487:  0.0,       // minecraft:potted_white_tulip
	492:  0.0,       // minecraft:potted_wither_rose
	1140: 0.25,      // minecraft:powder_snow
	444:  2.0,       // minecraft:powder_snow_cauldron
	136:  0.7,       // minecraft:powered_rail
	585:  6.0,       // minecraft:prismarine
	592:  6.0,       // minecraft:prismarine_brick_slab
	589:  6.0,       // minecraft:prismarine_brick_stairs
	586:  6.0,       // minecraft:prismarine_bricks
	591:  6.0,       // minecraft:prismarine_slab
	588:  6.0,       // minecraft:prismarine_stairs
	925:  6.0,       // minecraft:prismarine_wall
	414:  1.0,       // minecraft:pumpkin
	418:  0.0,       // minecraft:pumpkin_stem
	636:  1.0,       // minecraft:purple_banner
	129:  0.2,       // minecraft:purple_bed
	1055: 0.1,       // minecraft:purple_candle
	1072: 0.5,       // minecraft:purple_candle_cake
	606:  0.1,       // minecraft:purple_carpet
	788:  1.8,       // minecraft:purple_concrete
	836:  0.5,       // minecraft:purple_concrete_powder
	820:  1.8,       // minecraft:purple_concrete_slab
	804:  1.8,       // minecraft:purple_concrete_stairs
	772:  1.4,       // minecraft:purple_glazed_terracotta
	756:  2.0,       // minecraft:purple_shulker_box
	363:  0.3,       // minecraft:purple_stained_glass
	567:  0.3,       // minecraft:purple_stained_glass_pane
	551:  4.2,       // minecraft:purple_terracotta
	652:  1.0,       // minecraft:purple_wall_banner
	161:  0.8,       // minecraft:purple_wool
	193:  0.8,       // minecraft:purple_wool_slab
	177:  0.8,       // minecraft:purple_wool_stairs
	724:  6.0,       // minecraft:purpur_block
	726:  6.0,       // minecraft:purpur_pillar
	725:  6.0,       // minecraft:purpur_slab
	727:  6.0,       // minecraft:purpur_stairs
	535:  0.8,       // minecraft:quartz_block
	1043: 0.8,       // minecraft:quartz_bricks
	537:  0.8,       // minecraft:quartz_pillar
	683:  0.8,       // minecraft:quartz_slab
	538:  0.8,       // minecraft:quartz_stairs
	267:  0.7,       // minecraft:rail
	1289: 6.0,       // minecraft:raw_copper_block
	1290: 6.0,       // minecraft:raw_gold_block
	1288: 6.0,       // minecraft:raw_iron_block
	640:  1.0,       // minecraft:red_banner
	133:  0.2,       // minecraft:red_bed
	1059: 0.1,       // minecraft:red_candle
	1076: 0.5,       // minecraft:red_candle_cake
	610:  0.1,       // minecraft:red_carpet
	792:  1.8,       // minecraft:red_concrete
	840:  0.5,       // minecraft:red_concrete_powder
	824:  1.8,       // minecraft:red_concrete_slab
	808:  1.8,       // minecraft:red_concrete_stairs
	776:  1.4,       // minecraft:red_glazed_terracotta
	216:  0.0,       // minecraft:red_mushroom
	393:  0.2,       // minecraft:red_mushroom_block
	921:  6.0,       // minecraft:red_nether_brick_slab
	908:  6.0,       // minecraft:red_nether_brick_stairs
	933:  6.0,       // minecraft:red_nether_brick_wall
	741:  6.0,       // minecraft:red_nether_bricks
	103:  0.2,       // minecraft:red_poplar_leaves
	41:   0.5,       // minecraft:red_sand
	658:  0.8,       // minecraft:red_sandstone
	684:  0.8,       // minecraft:red_sandstone_slab
	661:  0.8,       // minecraft:red_sandstone_stairs
	926:  0.8,       // minecraft:red_sandstone_wall
	144:  0.0,       // minecraft:red_shrub
	760:  2.0,       // minecraft:red_shulker_box
	367:  0.3,       // minecraft:red_stained_glass
	571:  0.3,       // minecraft:red_stained_glass_pane
	555:  4.2,       // minecraft:red_terracotta
	207:  0.0,       // minecraft:red_tulip
	656:  1.0,       // minecraft:red_wall_banner
	165:  0.8,       // minecraft:red_wool
	197:  0.8,       // minecraft:red_wool_slab
	181:  0.8,       // minecraft:red_wool_stairs
	532:  6.0,       // minecraft:redstone_block
	449:  0.3,       // minecraft:redstone_lamp
	320:  3.0,       // minecraft:redstone_ore
	322:  0.0,       // minecraft:redstone_torch
	323:  0.0,       // minecraft:redstone_wall_torch
	246:  0.0,       // minecraft:redstone_wire
	1297: 1200.0,    // minecraft:reinforced_deepslate
	352:  0.0,       // minecraft:repeater
	735:  3600000.0, // minecraft:repeating_command_block
	429:  0.0,       // minecraft:resin_block
	432:  6.0,       // minecraft:resin_brick_slab
	431:  6.0,       // minecraft:resin_brick_stairs
	433:  6.0,       // minecraft:resin_brick_wall
	430:  6.0,       // minecraft:resin_bricks
	422:  0.0,       // minecraft:resin_clump
	1018: 1200.0,    // minecraft:respawn_anchor
	1264: 0.5,       // minecraft:rooted_dirt
	622:  0.0,       // minecraft:rose_bush
	39:   0.5,       // minecraft:sand
	115:  0.8,       // minecraft:sandstone
	675:  6.0,       // minecraft:sandstone_slab
	452:  0.8,       // minecraft:sandstone_stairs
	934:  0.8,       // minecraft:sandstone_wall
	937:  0.0,       // minecraft:scaffolding
	1143: 0.2,       // minecraft:sculk
	1145: 3.0,       // minecraft:sculk_catalyst
	1141: 1.5,       // minecraft:sculk_sensor
	1146: 3.0,       // minecraft:sculk_shrieker
	1144: 0.2,       // minecraft:sculk_vein
	594:  0.3,       // minecraft:sea_lantern
	888:  0.0,       // minecraft:sea_pickle
	147:  0.0,       // minecraft:seagrass
	451:  0.0,       // minecraft:shelf_mushroom
	145:  0.0,       // minecraft:short_dry_grass
	140:  0.0,       // minecraft:short_grass
	977:  1.0,       // minecraft:shroomlight
	745:  2.0,       // minecraft:shulker_box
	510:  1.0,       // minecraft:skeleton_skull
	511:  1.0,       // minecraft:skeleton_wall_skull
	581:  0.0,       // minecraft:slime_block
	1084: 1.5,       // minecraft:small_amethyst_bud
	1262: 0.0,       // minecraft:small_dripleaf
	946:  2.5,       // minecraft:smithing_table
	940:  3.5,       // minecraft:smoker
	1287: 4.2,       // minecraft:smooth_basalt
	689:  6.0,       // minecraft:smooth_quartz
	918:  6.0,       // minecraft:smooth_quartz_slab
	905:  6.0,       // minecraft:smooth_quartz_stairs
	690:  6.0,       // minecraft:smooth_red_sandstone
	912:  6.0,       // minecraft:smooth_red_sandstone_slab
	898:  6.0,       // minecraft:smooth_red_sandstone_stairs
	688:  6.0,       // minecraft:smooth_sandstone
	917:  6.0,       // minecraft:smooth_sandstone_slab
	904:  6.0,       // minecraft:smooth_sandstone_stairs
	686:  6.0,       // minecraft:smooth_stone
	687:  6.0,       // minecraft:smooth_stone_slab
	846:  0.5,       // minecraft:sniffer_egg
	325:  0.1,       // minecraft:snow
	327:  0.2,       // minecraft:snow_block
	329:  0.6,       // minecraft:snow_brick_slab
	330:  0.6,       // minecraft:snow_brick_stairs
	331:  0.6,       // minecraft:snow_brick_wall
	328:  0.6,       // minecraft:snow_bricks
	960:  2.0,       // minecraft:soul_campfire
	241:  0.0,       // minecraft:soul_fire
	950:  3.5,       // minecraft:soul_lantern
	339:  0.5,       // minecraft:soul_sand
	340:  0.5,       // minecraft:soul_soil
	343:  0.0,       // minecraft:soul_torch
	344:  0.0,       // minecraft:soul_wall_torch
	242:  5.0,       // minecraft:spawner
	108:  0.6,       // minecraft:sponge
	1252: 0.0,       // minecraft:spore_blossom
	500:  0.5,       // minecraft:spruce_button
	711:  3.0,       // minecraft:spruce_door
	701:  3.0,       // minecraft:spruce_fence
	691:  3.0,       // minecraft:spruce_fence_gate
	281:  1.0,       // minecraft:spruce_hanging_sign
	95:   0.2,       // minecraft:spruce_leaves
	52:   2.0,       // minecraft:spruce_log
	14:   3.0,       // minecraft:spruce_planks
	310:  0.5,       // minecraft:spruce_pressure_plate
	27:   0.0,       // minecraft:spruce_sapling
	234:  3.0,       // minecraft:spruce_shelf
	255:  1.0,       // minecraft:spruce_sign
	663:  3.0,       // minecraft:spruce_slab
	459:  3.0,       // minecraft:spruce_stairs
	370:  3.0,       // minecraft:spruce_trapdoor
	294:  1.0,       // minecraft:spruce_wall_hanging_sign
	270:  1.0,       // minecraft:spruce_wall_sign
	76:   2.0,       // minecraft:spruce_wood
	138:  1.5,       // minecraft:sticky_piston
	1:    6.0,       // minecraft:stone
	680:  6.0,       // minecraft:stone_brick_slab
	425:  6.0,       // minecraft:stone_brick_stairs
	929:  6.0,       // minecraft:stone_brick_wall
	380:  6.0,       // minecraft:stone_bricks
	324:  0.5,       // minecraft:stone_button
	307:  0.5,       // minecraft:stone_pressure_plate
	674:  6.0,       // minecraft:stone_slab
	903:  6.0,       // minecraft:stone_stairs
	947:  3.5,       // minecraft:stonecutter
	135:  0.2,       // minecraft:straw_bed
	67:   2.0,       // minecraft:stripped_acacia_log
	88:   2.0,       // minecraft:stripped_acacia_wood
	74:   2.0,       // minecraft:stripped_bamboo_block
	65:   2.0,       // minecraft:stripped_birch_log
	86:   2.0,       // minecraft:stripped_birch_wood
	68:   2.0,       // minecraft:stripped_cherry_log
	89:   2.0,       // minecraft:stripped_cherry_wood
	974:  2.0,       // minecraft:stripped_crimson_hyphae
	972:  2.0,       // minecraft:stripped_crimson_stem
	69:   2.0,       // minecraft:stripped_dark_oak_log
	90:   2.0,       // minecraft:stripped_dark_oak_wood
	66:   2.0,       // minecraft:stripped_jungle_log
	87:   2.0,       // minecraft:stripped_jungle_wood
	72:   2.0,       // minecraft:stripped_mangrove_log
	92:   2.0,       // minecraft:stripped_mangrove_wood
	71:   2.0,       // minecraft:stripped_oak_log
	84:   2.0,       // minecraft:stripped_oak_wood
	70:   2.0,       // minecraft:stripped_pale_oak_log
	91:   2.0,       // minecraft:stripped_pale_oak_wood
	73:   2.0,       // minecraft:stripped_poplar_log
	93:   2.0,       // minecraft:stripped_poplar_wood
	64:   2.0,       // minecraft:stripped_spruce_log
	85:   2.0,       // minecraft:stripped_spruce_wood
	965:  2.0,       // minecraft:stripped_warped_hyphae
	963:  2.0,       // minecraft:stripped_warped_stem
	1005: 3600000.0, // minecraft:structure_block
	743:  0.0,       // minecraft:structure_void
	335:  0.0,       // minecraft:sugar_cane
	1099: 6.0,       // minecraft:sulfur
	1109: 6.0,       // minecraft:sulfur_brick_slab
	1110: 6.0,       // minecraft:sulfur_brick_stairs
	1111: 6.0,       // minecraft:sulfur_brick_wall
	1108: 6.0,       // minecraft:sulfur_bricks
	1101: 6.0,       // minecraft:sulfur_slab
	1249: 3.0,       // minecraft:sulfur_spike
	1102: 6.0,       // minecraft:sulfur_stairs
	1103: 6.0,       // minecraft:sulfur_wall
	620:  0.0,       // minecraft:sunflower
	43:   0.25,      // minecraft:suspicious_gravel
	40:   0.25,      // minecraft:suspicious_sand
	961:  0.0,       // minecraft:sweet_berry_bush
	146:  0.0,       // minecraft:tall_dry_grass
	624:  0.0,       // minecraft:tall_grass
	148:  0.0,       // minecraft:tall_seagrass
	1010: 0.5,       // minecraft:target
	612:  4.2,       // minecraft:terracotta
	1007: 3600000.0, // minecraft:test_block
	1008: 3600000.0, // minecraft:test_instance_block
	1139: 0.3,       // minecraft:tinted_glass
	220:  0.0,       // minecraft:tnt
	238:  0.0,       // minecraft:torch
	202:  0.0,       // minecraft:torchflower
	729:  0.0,       // minecraft:torchflower_crop
	527:  2.5,       // minecraft:trapped_chest
	1300: 50.0,      // minecraft:trial_spawner
	457:  0.0,       // minecraft:tripwire
	456:  0.0,       // minecraft:tripwire_hook
	863:  0.0,       // minecraft:tube_coral
	853:  6.0,       // minecraft:tube_coral_block
	873:  0.0,       // minecraft:tube_coral_fan
	883:  0.0,       // minecraft:tube_coral_wall_fan
	1085: 6.0,       // minecraft:tuff
	1095: 6.0,       // minecraft:tuff_brick_slab
	1096: 6.0,       // minecraft:tuff_brick_stairs
	1097: 6.0,       // minecraft:tuff_brick_wall
	1094: 6.0,       // minecraft:tuff_bricks
	1086: 6.0,       // minecraft:tuff_slab
	1087: 6.0,       // minecraft:tuff_stairs
	1088: 6.0,       // minecraft:tuff_wall
	845:  0.5,       // minecraft:turtle_egg
	980:  0.0,       // minecraft:twisting_vines
	981:  0.0,       // minecraft:twisting_vines_plant
	1301: 50.0,      // minecraft:vault
	1294: 0.3,       // minecraft:verdant_froglight
	420:  0.2,       // minecraft:vine
	894:  0.0,       // minecraft:void_air
	239:  0.0,       // minecraft:wall_torch
	998:  0.5,       // minecraft:warped_button
	1000: 3.0,       // minecraft:warped_door
	990:  3.0,       // minecraft:warped_fence
	994:  3.0,       // minecraft:warped_fence_gate
	967:  0.0,       // minecraft:warped_fungus
	289:  1.0,       // minecraft:warped_hanging_sign
	964:  2.0,       // minecraft:warped_hyphae
	966:  0.4,       // minecraft:warped_nylium
	984:  3.0,       // minecraft:warped_planks
	988:  0.5,       // minecraft:warped_pressure_plate
	969:  0.0,       // minecraft:warped_roots
	235:  3.0,       // minecraft:warped_shelf
	1002: 1.0,       // minecraft:warped_sign
	986:  3.0,       // minecraft:warped_slab
	996:  3.0,       // minecraft:warped_stairs
	962:  2.0,       // minecraft:warped_stem
	992:  3.0,       // minecraft:warped_trapdoor
	304:  1.0,       // minecraft:warped_wall_hanging_sign
	1004: 1.0,       // minecraft:warped_wall_sign
	968:  1.0,       // minecraft:warped_wart_block
	37:   100.0,     // minecraft:water
	442:  2.0,       // minecraft:water_cauldron
	1170: 6.0,       // minecraft:waxed_chiseled_copper
	400:  6.0,       // minecraft:waxed_copper_bars
	1152: 6.0,       // minecraft:waxed_copper_block
	1218: 6.0,       // minecraft:waxed_copper_bulb
	409:  6.0,       // minecraft:waxed_copper_chain
	1226: 6.0,       // minecraft:waxed_copper_chest
	1194: 6.0,       // minecraft:waxed_copper_door
	1234: 6.0,       // minecraft:waxed_copper_golem_statue
	1210: 6.0,       // minecraft:waxed_copper_grate
	955:  3.5,       // minecraft:waxed_copper_lantern
	1202: 6.0,       // minecraft:waxed_copper_trapdoor
	1162: 6.0,       // minecraft:waxed_cut_copper
	1186: 6.0,       // minecraft:waxed_cut_copper_slab
	1178: 6.0,       // minecraft:waxed_cut_copper_stairs
	1171: 6.0,       // minecraft:waxed_exposed_chiseled_copper
	1153: 6.0,       // minecraft:waxed_exposed_copper
	401:  6.0,       // minecraft:waxed_exposed_copper_bars
	1219: 6.0,       // minecraft:waxed_exposed_copper_bulb
	410:  6.0,       // minecraft:waxed_exposed_copper_chain
	1227: 6.0,       // minecraft:waxed_exposed_copper_chest
	1195: 6.0,       // minecraft:waxed_exposed_copper_door
	1235: 6.0,       // minecraft:waxed_exposed_copper_golem_statue
	1211: 6.0,       // minecraft:waxed_exposed_copper_grate
	956:  3.5,       // minecraft:waxed_exposed_copper_lantern
	1203: 6.0,       // minecraft:waxed_exposed_copper_trapdoor
	1163: 6.0,       // minecraft:waxed_exposed_cut_copper
	1187: 6.0,       // minecraft:waxed_exposed_cut_copper_slab
	1179: 6.0,       // minecraft:waxed_exposed_cut_copper_stairs
	1243: 6.0,       // minecraft:waxed_exposed_lightning_rod
	1242: 6.0,       // minecraft:waxed_lightning_rod
	1173: 6.0,       // minecraft:waxed_oxidized_chiseled_copper
	1155: 6.0,       // minecraft:waxed_oxidized_copper
	403:  6.0,       // minecraft:waxed_oxidized_copper_bars
	1221: 6.0,       // minecraft:waxed_oxidized_copper_bulb
	412:  6.0,       // minecraft:waxed_oxidized_copper_chain
	1229: 6.0,       // minecraft:waxed_oxidized_copper_chest
	1197: 6.0,       // minecraft:waxed_oxidized_copper_door
	1237: 6.0,       // minecraft:waxed_oxidized_copper_golem_statue
	1213: 6.0,       // minecraft:waxed_oxidized_copper_grate
	958:  3.5,       // minecraft:waxed_oxidized_copper_lantern
	1205: 6.0,       // minecraft:waxed_oxidized_copper_trapdoor
	1165: 6.0,       // minecraft:waxed_oxidized_cut_copper
	1189: 6.0,       // minecraft:waxed_oxidized_cut_copper_slab
	1181: 6.0,       // minecraft:waxed_oxidized_cut_copper_stairs
	1245: 6.0,       // minecraft:waxed_oxidized_lightning_rod
	1172: 6.0,       // minecraft:waxed_weathered_chiseled_copper
	1154: 6.0,       // minecraft:waxed_weathered_copper
	402:  6.0,       // minecraft:waxed_weathered_copper_bars
	1220: 6.0,       // minecraft:waxed_weathered_copper_bulb
	411:  6.0,       // minecraft:waxed_weathered_copper_chain
	1228: 6.0,       // minecraft:waxed_weathered_copper_chest
	1196: 6.0,       // minecraft:waxed_weathered_copper_door
	1236: 6.0,       // minecraft:waxed_weathered_copper_golem_statue
	1212: 6.0,       // minecraft:waxed_weathered_copper_grate
	957:  3.5,       // minecraft:waxed_weathered_copper_lantern
	1204: 6.0,       // minecraft:waxed_weathered_copper_trapdoor
	1164: 6.0,       // minecraft:waxed_weathered_cut_copper
	1188: 6.0,       // minecraft:waxed_weathered_cut_copper_slab
	1180: 6.0,       // minecraft:waxed_weathered_cut_copper_stairs
	1244: 6.0,       // minecraft:waxed_weathered_lightning_rod
	1168: 6.0,       // minecraft:weathered_chiseled_copper
	1150: 6.0,       // minecraft:weathered_copper
	398:  6.0,       // minecraft:weathered_copper_bars
	1216: 6.0,       // minecraft:weathered_copper_bulb
	407:  6.0,       // minecraft:weathered_copper_chain
	1224: 6.0,       // minecraft:weathered_copper_chest
	1192: 6.0,       // minecraft:weathered_copper_door
	1232: 6.0,       // minecraft:weathered_copper_golem_statue
	1208: 6.0,       // minecraft:weathered_copper_grate
	953:  3.5,       // minecraft:weathered_copper_lantern
	1200: 6.0,       // minecraft:weathered_copper_trapdoor
	1160: 6.0,       // minecraft:weathered_cut_copper
	1184: 6.0,       // minecraft:weathered_cut_copper_slab
	1176: 6.0,       // minecraft:weathered_cut_copper_stairs
	1240: 6.0,       // minecraft:weathered_lightning_rod
	978:  0.0,       // minecraft:weeping_vines
	979:  0.0,       // minecraft:weeping_vines_plant
	109:  0.6,       // minecraft:wet_sponge
	251:  0.0,       // minecraft:wheat
	626:  1.0,       // minecraft:white_banner
	119:  0.2,       // minecraft:white_bed
	1045: 0.1,       // minecraft:white_candle
	1062: 0.5,       // minecraft:white_candle_cake
	596:  0.1,       // minecraft:white_carpet
	778:  1.8,       // minecraft:white_concrete
	826:  0.5,       // minecraft:white_concrete_powder
	810:  1.8,       // minecraft:white_concrete_slab
	794:  1.8,       // minecraft:white_concrete_stairs
	762:  1.4,       // minecraft:white_glazed_terracotta
	746:  2.0,       // minecraft:white_shulker_box
	353:  0.3,       // minecraft:white_stained_glass
	557:  0.3,       // minecraft:white_stained_glass_pane
	541:  4.2,       // minecraft:white_terracotta
	209:  0.0,       // minecraft:white_tulip
	642:  1.0,       // minecraft:white_wall_banner
	151:  0.8,       // minecraft:white_wool
	183:  0.8,       // minecraft:white_wool_slab
	167:  0.8,       // minecraft:white_wool_stairs
	1257: 0.0,       // minecraft:wildflowers
	213:  0.0,       // minecraft:wither_rose
	512:  1.0,       // minecraft:wither_skeleton_skull
	513:  1.0,       // minecraft:wither_skeleton_wall_skull
	630:  1.0,       // minecraft:yellow_banner
	123:  0.2,       // minecraft:yellow_bed
	1049: 0.1,       // minecraft:yellow_candle
	1066: 0.5,       // minecraft:yellow_candle_cake
	600:  0.1,       // minecraft:yellow_carpet
	782:  1.8,       // minecraft:yellow_concrete
	830:  0.5,       // minecraft:yellow_concrete_powder
	814:  1.8,       // minecraft:yellow_concrete_slab
	798:  1.8,       // minecraft:yellow_concrete_stairs
	766:  1.4,       // minecraft:yellow_glazed_terracotta
	105:  0.2,       // minecraft:yellow_poplar_leaves
	750:  2.0,       // minecraft:yellow_shulker_box
	357:  0.3,       // minecraft:yellow_stained_glass
	561:  0.3,       // minecraft:yellow_stained_glass_pane
	545:  4.2,       // minecraft:yellow_terracotta
	646:  1.0,       // minecraft:yellow_wall_banner
	155:  0.8,       // minecraft:yellow_wool
	187:  0.8,       // minecraft:yellow_wool_slab
	171:  0.8,       // minecraft:yellow_wool_stairs
	514:  1.0,       // minecraft:zombie_head
	515:  1.0,       // minecraft:zombie_wall_head
}

var blockRequiresCorrectTool = map[string]bool{
	"minecraft:amethyst_block":                     true,
	"minecraft:ancient_debris":                     true,
	"minecraft:andesite":                           true,
	"minecraft:andesite_slab":                      true,
	"minecraft:andesite_stairs":                    true,
	"minecraft:andesite_wall":                      true,
	"minecraft:anvil":                              true,
	"minecraft:basalt":                             true,
	"minecraft:black_concrete":                     true,
	"minecraft:black_concrete_slab":                true,
	"minecraft:black_concrete_stairs":              true,
	"minecraft:black_glazed_terracotta":            true,
	"minecraft:black_terracotta":                   true,
	"minecraft:blackstone":                         true,
	"minecraft:blackstone_slab":                    true,
	"minecraft:blackstone_stairs":                  true,
	"minecraft:blackstone_wall":                    true,
	"minecraft:blast_furnace":                      true,
	"minecraft:blue_concrete":                      true,
	"minecraft:blue_concrete_slab":                 true,
	"minecraft:blue_concrete_stairs":               true,
	"minecraft:blue_glazed_terracotta":             true,
	"minecraft:blue_terracotta":                    true,
	"minecraft:bone_block":                         true,
	"minecraft:brain_coral_block":                  true,
	"minecraft:brick_slab":                         true,
	"minecraft:brick_stairs":                       true,
	"minecraft:brick_wall":                         true,
	"minecraft:bricks":                             true,
	"minecraft:brown_concrete":                     true,
	"minecraft:brown_concrete_slab":                true,
	"minecraft:brown_concrete_stairs":              true,
	"minecraft:brown_glazed_terracotta":            true,
	"minecraft:brown_terracotta":                   true,
	"minecraft:bubble_coral_block":                 true,
	"minecraft:budding_amethyst":                   true,
	"minecraft:calcite":                            true,
	"minecraft:calcite_pillar":                     true,
	"minecraft:calcite_slab":                       true,
	"minecraft:calcite_stairs":                     true,
	"minecraft:calcite_wall":                       true,
	"minecraft:cauldron":                           true,
	"minecraft:chain_command_block":                true,
	"minecraft:chipped_anvil":                      true,
	"minecraft:chiseled_cinnabar":                  true,
	"minecraft:chiseled_copper":                    true,
	"minecraft:chiseled_deepslate":                 true,
	"minecraft:chiseled_nether_bricks":             true,
	"minecraft:chiseled_packed_ice":                true,
	"minecraft:chiseled_polished_blackstone":       true,
	"minecraft:chiseled_quartz_block":              true,
	"minecraft:chiseled_red_sandstone":             true,
	"minecraft:chiseled_resin_bricks":              true,
	"minecraft:chiseled_sandstone":                 true,
	"minecraft:chiseled_stone_bricks":              true,
	"minecraft:chiseled_sulfur":                    true,
	"minecraft:chiseled_tuff":                      true,
	"minecraft:chiseled_tuff_bricks":               true,
	"minecraft:cinnabar":                           true,
	"minecraft:cinnabar_brick_slab":                true,
	"minecraft:cinnabar_brick_stairs":              true,
	"minecraft:cinnabar_brick_wall":                true,
	"minecraft:cinnabar_bricks":                    true,
	"minecraft:cinnabar_slab":                      true,
	"minecraft:cinnabar_stairs":                    true,
	"minecraft:cinnabar_wall":                      true,
	"minecraft:coal_block":                         true,
	"minecraft:coal_ore":                           true,
	"minecraft:cobbled_deepslate":                  true,
	"minecraft:cobbled_deepslate_slab":             true,
	"minecraft:cobbled_deepslate_stairs":           true,
	"minecraft:cobbled_deepslate_wall":             true,
	"minecraft:cobblestone":                        true,
	"minecraft:cobblestone_slab":                   true,
	"minecraft:cobblestone_stairs":                 true,
	"minecraft:cobblestone_wall":                   true,
	"minecraft:cobweb":                             true,
	"minecraft:command_block":                      true,
	"minecraft:copper_bars":                        true,
	"minecraft:copper_block":                       true,
	"minecraft:copper_bulb":                        true,
	"minecraft:copper_chain":                       true,
	"minecraft:copper_chest":                       true,
	"minecraft:copper_grate":                       true,
	"minecraft:copper_ore":                         true,
	"minecraft:copper_trapdoor":                    true,
	"minecraft:cracked_deepslate_bricks":           true,
	"minecraft:cracked_deepslate_tiles":            true,
	"minecraft:cracked_nether_bricks":              true,
	"minecraft:cracked_polished_blackstone_bricks": true,
	"minecraft:cracked_stone_bricks":               true,
	"minecraft:crimson_nylium":                     true,
	"minecraft:crying_obsidian":                    true,
	"minecraft:cut_copper":                         true,
	"minecraft:cut_copper_slab":                    true,
	"minecraft:cut_copper_stairs":                  true,
	"minecraft:cut_red_sandstone":                  true,
	"minecraft:cut_red_sandstone_slab":             true,
	"minecraft:cut_sandstone":                      true,
	"minecraft:cut_sandstone_slab":                 true,
	"minecraft:cyan_concrete":                      true,
	"minecraft:cyan_concrete_slab":                 true,
	"minecraft:cyan_concrete_stairs":               true,
	"minecraft:cyan_glazed_terracotta":             true,
	"minecraft:cyan_terracotta":                    true,
	"minecraft:damaged_anvil":                      true,
	"minecraft:dark_prismarine":                    true,
	"minecraft:dark_prismarine_slab":               true,
	"minecraft:dark_prismarine_stairs":             true,
	"minecraft:dead_brain_coral":                   true,
	"minecraft:dead_brain_coral_block":             true,
	"minecraft:dead_brain_coral_fan":               true,
	"minecraft:dead_brain_coral_wall_fan":          true,
	"minecraft:dead_bubble_coral":                  true,
	"minecraft:dead_bubble_coral_block":            true,
	"minecraft:dead_bubble_coral_fan":              true,
	"minecraft:dead_bubble_coral_wall_fan":         true,
	"minecraft:dead_fire_coral":                    true,
	"minecraft:dead_fire_coral_block":              true,
	"minecraft:dead_fire_coral_fan":                true,
	"minecraft:dead_fire_coral_wall_fan":           true,
	"minecraft:dead_horn_coral":                    true,
	"minecraft:dead_horn_coral_block":              true,
	"minecraft:dead_horn_coral_fan":                true,
	"minecraft:dead_horn_coral_wall_fan":           true,
	"minecraft:dead_tube_coral":                    true,
	"minecraft:dead_tube_coral_block":              true,
	"minecraft:dead_tube_coral_fan":                true,
	"minecraft:dead_tube_coral_wall_fan":           true,
	"minecraft:deepslate":                          true,
	"minecraft:deepslate_brick_slab":               true,
	"minecraft:deepslate_brick_stairs":             true,
	"minecraft:deepslate_brick_wall":               true,
	"minecraft:deepslate_bricks":                   true,
	"minecraft:deepslate_coal_ore":                 true,
	"minecraft:deepslate_copper_ore":               true,
	"minecraft:deepslate_diamond_ore":              true,
	"minecraft:deepslate_emerald_ore":              true,
	"minecraft:deepslate_gold_ore":                 true,
	"minecraft:deepslate_iron_ore":                 true,
	"minecraft:deepslate_lapis_ore":                true,
	"minecraft:deepslate_redstone_ore":             true,
	"minecraft:deepslate_tile_slab":                true,
	"minecraft:deepslate_tile_stairs":              true,
	"minecraft:deepslate_tile_wall":                true,
	"minecraft:deepslate_tiles":                    true,
	"minecraft:diamond_block":                      true,
	"minecraft:diamond_ore":                        true,
	"minecraft:diorite":                            true,
	"minecraft:diorite_slab":                       true,
	"minecraft:diorite_stairs":                     true,
	"minecraft:diorite_wall":                       true,
	"minecraft:dispenser":                          true,
	"minecraft:dripstone_block":                    true,
	"minecraft:dropper":                            true,
	"minecraft:emerald_block":                      true,
	"minecraft:emerald_ore":                        true,
	"minecraft:enchanting_table":                   true,
	"minecraft:end_stone":                          true,
	"minecraft:end_stone_brick_slab":               true,
	"minecraft:end_stone_brick_stairs":             true,
	"minecraft:end_stone_brick_wall":               true,
	"minecraft:end_stone_bricks":                   true,
	"minecraft:exposed_chiseled_copper":            true,
	"minecraft:exposed_copper":                     true,
	"minecraft:exposed_copper_bars":                true,
	"minecraft:exposed_copper_bulb":                true,
	"minecraft:exposed_copper_chain":               true,
	"minecraft:exposed_copper_chest":               true,
	"minecraft:exposed_copper_grate":               true,
	"minecraft:exposed_copper_trapdoor":            true,
	"minecraft:exposed_cut_copper":                 true,
	"minecraft:exposed_cut_copper_slab":            true,
	"minecraft:exposed_cut_copper_stairs":          true,
	"minecraft:exposed_lightning_rod":              true,
	"minecraft:fire_coral_block":                   true,
	"minecraft:furnace":                            true,
	"minecraft:gilded_blackstone":                  true,
	"minecraft:gold_block":                         true,
	"minecraft:gold_ore":                           true,
	"minecraft:granite":                            true,
	"minecraft:granite_slab":                       true,
	"minecraft:granite_stairs":                     true,
	"minecraft:granite_wall":                       true,
	"minecraft:gray_concrete":                      true,
	"minecraft:gray_concrete_slab":                 true,
	"minecraft:gray_concrete_stairs":               true,
	"minecraft:gray_glazed_terracotta":             true,
	"minecraft:gray_terracotta":                    true,
	"minecraft:green_concrete":                     true,
	"minecraft:green_concrete_slab":                true,
	"minecraft:green_concrete_stairs":              true,
	"minecraft:green_glazed_terracotta":            true,
	"minecraft:green_terracotta":                   true,
	"minecraft:grindstone":                         true,
	"minecraft:hopper":                             true,
	"minecraft:horn_coral_block":                   true,
	"minecraft:iron_bars":                          true,
	"minecraft:iron_block":                         true,
	"minecraft:iron_chain":                         true,
	"minecraft:iron_ore":                           true,
	"minecraft:iron_trapdoor":                      true,
	"minecraft:jigsaw":                             true,
	"minecraft:lapis_block":                        true,
	"minecraft:lapis_ore":                          true,
	"minecraft:lava_cauldron":                      true,
	"minecraft:light_blue_concrete":                true,
	"minecraft:light_blue_concrete_slab":           true,
	"minecraft:light_blue_concrete_stairs":         true,
	"minecraft:light_blue_glazed_terracotta":       true,
	"minecraft:light_blue_terracotta":              true,
	"minecraft:light_gray_concrete":                true,
	"minecraft:light_gray_concrete_slab":           true,
	"minecraft:light_gray_concrete_stairs":         true,
	"minecraft:light_gray_glazed_terracotta":       true,
	"minecraft:light_gray_terracotta":              true,
	"minecraft:lightning_rod":                      true,
	"minecraft:lime_concrete":                      true,
	"minecraft:lime_concrete_slab":                 true,
	"minecraft:lime_concrete_stairs":               true,
	"minecraft:lime_glazed_terracotta":             true,
	"minecraft:lime_terracotta":                    true,
	"minecraft:lodestone":                          true,
	"minecraft:magenta_concrete":                   true,
	"minecraft:magenta_concrete_slab":              true,
	"minecraft:magenta_concrete_stairs":            true,
	"minecraft:magenta_glazed_terracotta":          true,
	"minecraft:magenta_terracotta":                 true,
	"minecraft:magma_block":                        true,
	"minecraft:mossy_cobblestone":                  true,
	"minecraft:mossy_cobblestone_slab":             true,
	"minecraft:mossy_cobblestone_stairs":           true,
	"minecraft:mossy_cobblestone_wall":             true,
	"minecraft:mossy_stone_brick_slab":             true,
	"minecraft:mossy_stone_brick_stairs":           true,
	"minecraft:mossy_stone_brick_wall":             true,
	"minecraft:mossy_stone_bricks":                 true,
	"minecraft:mud_brick_slab":                     true,
	"minecraft:mud_brick_stairs":                   true,
	"minecraft:mud_brick_wall":                     true,
	"minecraft:mud_bricks":                         true,
	"minecraft:nether_brick_fence":                 true,
	"minecraft:nether_brick_slab":                  true,
	"minecraft:nether_brick_stairs":                true,
	"minecraft:nether_brick_wall":                  true,
	"minecraft:nether_bricks":                      true,
	"minecraft:nether_gold_ore":                    true,
	"minecraft:nether_quartz_ore":                  true,
	"minecraft:netherite_block":                    true,
	"minecraft:netherrack":                         true,
	"minecraft:observer":                           true,
	"minecraft:obsidian":                           true,
	"minecraft:orange_concrete":                    true,
	"minecraft:orange_concrete_slab":               true,
	"minecraft:orange_concrete_stairs":             true,
	"minecraft:orange_glazed_terracotta":           true,
	"minecraft:orange_terracotta":                  true,
	"minecraft:oxidized_chiseled_copper":           true,
	"minecraft:oxidized_copper":                    true,
	"minecraft:oxidized_copper_bars":               true,
	"minecraft:oxidized_copper_bulb":               true,
	"minecraft:oxidized_copper_chain":              true,
	"minecraft:oxidized_copper_chest":              true,
	"minecraft:oxidized_copper_grate":              true,
	"minecraft:oxidized_copper_trapdoor":           true,
	"minecraft:oxidized_cut_copper":                true,
	"minecraft:oxidized_cut_copper_slab":           true,
	"minecraft:oxidized_cut_copper_stairs":         true,
	"minecraft:oxidized_lightning_rod":             true,
	"minecraft:packed_ice_brick_slab":              true,
	"minecraft:packed_ice_brick_stairs":            true,
	"minecraft:packed_ice_brick_wall":              true,
	"minecraft:packed_ice_bricks":                  true,
	"minecraft:petrified_oak_slab":                 true,
	"minecraft:pink_concrete":                      true,
	"minecraft:pink_concrete_slab":                 true,
	"minecraft:pink_concrete_stairs":               true,
	"minecraft:pink_glazed_terracotta":             true,
	"minecraft:pink_terracotta":                    true,
	"minecraft:polished_andesite":                  true,
	"minecraft:polished_andesite_slab":             true,
	"minecraft:polished_andesite_stairs":           true,
	"minecraft:polished_basalt":                    true,
	"minecraft:polished_blackstone":                true,
	"minecraft:polished_blackstone_brick_slab":     true,
	"minecraft:polished_blackstone_brick_stairs":   true,
	"minecraft:polished_blackstone_brick_wall":     true,
	"minecraft:polished_blackstone_bricks":         true,
	"minecraft:polished_blackstone_slab":           true,
	"minecraft:polished_blackstone_stairs":         true,
	"minecraft:polished_blackstone_wall":           true,
	"minecraft:polished_calcite":                   true,
	"minecraft:polished_calcite_brick_slab":        true,
	"minecraft:polished_calcite_brick_stairs":      true,
	"minecraft:polished_calcite_brick_wall":        true,
	"minecraft:polished_calcite_bricks":            true,
	"minecraft:polished_calcite_slab":              true,
	"minecraft:polished_calcite_stairs":            true,
	"minecraft:polished_calcite_wall":              true,
	"minecraft:polished_cinnabar":                  true,
	"minecraft:polished_cinnabar_slab":             true,
	"minecraft:polished_cinnabar_stairs":           true,
	"minecraft:polished_cinnabar_wall":             true,
	"minecraft:polished_deepslate":                 true,
	"minecraft:polished_deepslate_slab":            true,
	"minecraft:polished_deepslate_stairs":          true,
	"minecraft:polished_deepslate_wall":            true,
	"minecraft:polished_diorite":                   true,
	"minecraft:polished_diorite_slab":              true,
	"minecraft:polished_diorite_stairs":            true,
	"minecraft:polished_granite":                   true,
	"minecraft:polished_granite_slab":              true,
	"minecraft:polished_granite_stairs":            true,
	"minecraft:polished_sulfur":                    true,
	"minecraft:polished_sulfur_slab":               true,
	"minecraft:polished_sulfur_stairs":             true,
	"minecraft:polished_sulfur_wall":               true,
	"minecraft:polished_tuff":                      true,
	"minecraft:polished_tuff_slab":                 true,
	"minecraft:polished_tuff_stairs":               true,
	"minecraft:polished_tuff_wall":                 true,
	"minecraft:potent_sulfur":                      true,
	"minecraft:powder_snow_cauldron":               true,
	"minecraft:prismarine":                         true,
	"minecraft:prismarine_brick_slab":              true,
	"minecraft:prismarine_brick_stairs":            true,
	"minecraft:prismarine_bricks":                  true,
	"minecraft:prismarine_slab":                    true,
	"minecraft:prismarine_stairs":                  true,
	"minecraft:prismarine_wall":                    true,
	"minecraft:purple_concrete":                    true,
	"minecraft:purple_concrete_slab":               true,
	"minecraft:purple_concrete_stairs":             true,
	"minecraft:purple_glazed_terracotta":           true,
	"minecraft:purple_terracotta":                  true,
	"minecraft:purpur_block":                       true,
	"minecraft:purpur_pillar":                      true,
	"minecraft:purpur_slab":                        true,
	"minecraft:purpur_stairs":                      true,
	"minecraft:quartz_block":                       true,
	"minecraft:quartz_bricks":                      true,
	"minecraft:quartz_pillar":                      true,
	"minecraft:quartz_slab":                        true,
	"minecraft:quartz_stairs":                      true,
	"minecraft:raw_copper_block":                   true,
	"minecraft:raw_gold_block":                     true,
	"minecraft:raw_iron_block":                     true,
	"minecraft:red_concrete":                       true,
	"minecraft:red_concrete_slab":                  true,
	"minecraft:red_concrete_stairs":                true,
	"minecraft:red_glazed_terracotta":              true,
	"minecraft:red_nether_brick_slab":              true,
	"minecraft:red_nether_brick_stairs":            true,
	"minecraft:red_nether_brick_wall":              true,
	"minecraft:red_nether_bricks":                  true,
	"minecraft:red_sandstone":                      true,
	"minecraft:red_sandstone_slab":                 true,
	"minecraft:red_sandstone_stairs":               true,
	"minecraft:red_sandstone_wall":                 true,
	"minecraft:red_terracotta":                     true,
	"minecraft:redstone_block":                     true,
	"minecraft:redstone_ore":                       true,
	"minecraft:repeating_command_block":            true,
	"minecraft:resin_brick_slab":                   true,
	"minecraft:resin_brick_stairs":                 true,
	"minecraft:resin_brick_wall":                   true,
	"minecraft:resin_bricks":                       true,
	"minecraft:respawn_anchor":                     true,
	"minecraft:sandstone":                          true,
	"minecraft:sandstone_slab":                     true,
	"minecraft:sandstone_stairs":                   true,
	"minecraft:sandstone_wall":                     true,
	"minecraft:smoker":                             true,
	"minecraft:smooth_basalt":                      true,
	"minecraft:smooth_quartz":                      true,
	"minecraft:smooth_quartz_slab":                 true,
	"minecraft:smooth_quartz_stairs":               true,
	"minecraft:smooth_red_sandstone":               true,
	"minecraft:smooth_red_sandstone_slab":          true,
	"minecraft:smooth_red_sandstone_stairs":        true,
	"minecraft:smooth_sandstone":                   true,
	"minecraft:smooth_sandstone_slab":              true,
	"minecraft:smooth_sandstone_stairs":            true,
	"minecraft:smooth_stone":                       true,
	"minecraft:smooth_stone_slab":                  true,
	"minecraft:snow":                               true,
	"minecraft:snow_block":                         true,
	"minecraft:snow_brick_slab":                    true,
	"minecraft:snow_brick_stairs":                  true,
	"minecraft:snow_brick_wall":                    true,
	"minecraft:snow_bricks":                        true,
	"minecraft:spawner":                            true,
	"minecraft:stone":                              true,
	"minecraft:stone_brick_slab":                   true,
	"minecraft:stone_brick_stairs":                 true,
	"minecraft:stone_brick_wall":                   true,
	"minecraft:stone_bricks":                       true,
	"minecraft:stone_slab":                         true,
	"minecraft:stone_stairs":                       true,
	"minecraft:stonecutter":                        true,
	"minecraft:structure_block":                    true,
	"minecraft:sulfur":                             true,
	"minecraft:sulfur_brick_slab":                  true,
	"minecraft:sulfur_brick_stairs":                true,
	"minecraft:sulfur_brick_wall":                  true,
	"minecraft:sulfur_bricks":                      true,
	"minecraft:sulfur_slab":                        true,
	"minecraft:sulfur_stairs":                      true,
	"minecraft:sulfur_wall":                        true,
	"minecraft:terracotta":                         true,
	"minecraft:tube_coral_block":                   true,
	"minecraft:tuff":                               true,
	"minecraft:tuff_brick_slab":                    true,
	"minecraft:tuff_brick_stairs":                  true,
	"minecraft:tuff_brick_wall":                    true,
	"minecraft:tuff_bricks":                        true,
	"minecraft:tuff_slab":                          true,
	"minecraft:tuff_stairs":                        true,
	"minecraft:tuff_wall":                          true,
	"minecraft:warped_nylium":                      true,
	"minecraft:water_cauldron":                     true,
	"minecraft:waxed_chiseled_copper":              true,
	"minecraft:waxed_copper_bars":                  true,
	"minecraft:waxed_copper_block":                 true,
	"minecraft:waxed_copper_bulb":                  true,
	"minecraft:waxed_copper_chain":                 true,
	"minecraft:waxed_copper_chest":                 true,
	"minecraft:waxed_copper_grate":                 true,
	"minecraft:waxed_copper_trapdoor":              true,
	"minecraft:waxed_cut_copper":                   true,
	"minecraft:waxed_cut_copper_slab":              true,
	"minecraft:waxed_cut_copper_stairs":            true,
	"minecraft:waxed_exposed_chiseled_copper":      true,
	"minecraft:waxed_exposed_copper":               true,
	"minecraft:waxed_exposed_copper_bars":          true,
	"minecraft:waxed_exposed_copper_bulb":          true,
	"minecraft:waxed_exposed_copper_chain":         true,
	"minecraft:waxed_exposed_copper_chest":         true,
	"minecraft:waxed_exposed_copper_grate":         true,
	"minecraft:waxed_exposed_copper_trapdoor":      true,
	"minecraft:waxed_exposed_cut_copper":           true,
	"minecraft:waxed_exposed_cut_copper_slab":      true,
	"minecraft:waxed_exposed_cut_copper_stairs":    true,
	"minecraft:waxed_exposed_lightning_rod":        true,
	"minecraft:waxed_lightning_rod":                true,
	"minecraft:waxed_oxidized_chiseled_copper":     true,
	"minecraft:waxed_oxidized_copper":              true,
	"minecraft:waxed_oxidized_copper_bars":         true,
	"minecraft:waxed_oxidized_copper_bulb":         true,
	"minecraft:waxed_oxidized_copper_chain":        true,
	"minecraft:waxed_oxidized_copper_chest":        true,
	"minecraft:waxed_oxidized_copper_grate":        true,
	"minecraft:waxed_oxidized_copper_trapdoor":     true,
	"minecraft:waxed_oxidized_cut_copper":          true,
	"minecraft:waxed_oxidized_cut_copper_slab":     true,
	"minecraft:waxed_oxidized_cut_copper_stairs":   true,
	"minecraft:waxed_oxidized_lightning_rod":       true,
	"minecraft:waxed_weathered_chiseled_copper":    true,
	"minecraft:waxed_weathered_copper":             true,
	"minecraft:waxed_weathered_copper_bars":        true,
	"minecraft:waxed_weathered_copper_bulb":        true,
	"minecraft:waxed_weathered_copper_chain":       true,
	"minecraft:waxed_weathered_copper_chest":       true,
	"minecraft:waxed_weathered_copper_grate":       true,
	"minecraft:waxed_weathered_copper_trapdoor":    true,
	"minecraft:waxed_weathered_cut_copper":         true,
	"minecraft:waxed_weathered_cut_copper_slab":    true,
	"minecraft:waxed_weathered_cut_copper_stairs":  true,
	"minecraft:waxed_weathered_lightning_rod":      true,
	"minecraft:weathered_chiseled_copper":          true,
	"minecraft:weathered_copper":                   true,
	"minecraft:weathered_copper_bars":              true,
	"minecraft:weathered_copper_bulb":              true,
	"minecraft:weathered_copper_chain":             true,
	"minecraft:weathered_copper_chest":             true,
	"minecraft:weathered_copper_grate":             true,
	"minecraft:weathered_copper_trapdoor":          true,
	"minecraft:weathered_cut_copper":               true,
	"minecraft:weathered_cut_copper_slab":          true,
	"minecraft:weathered_cut_copper_stairs":        true,
	"minecraft:weathered_lightning_rod":            true,
	"minecraft:white_concrete":                     true,
	"minecraft:white_concrete_slab":                true,
	"minecraft:white_concrete_stairs":              true,
	"minecraft:white_glazed_terracotta":            true,
	"minecraft:white_terracotta":                   true,
	"minecraft:yellow_concrete":                    true,
	"minecraft:yellow_concrete_slab":               true,
	"minecraft:yellow_concrete_stairs":             true,
	"minecraft:yellow_glazed_terracotta":           true,
	"minecraft:yellow_terracotta":                  true,
}

// Code generated for Minecraft 26.4 (Protocol 778); DO NOT EDIT.

package blocks

var blockStates = map[int32]*blockStateData{
	503: { // minecraft:acacia_button
		BaseID:    12927,
		DefaultID: 12936,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	714: { // minecraft:acacia_door
		BaseID:    16988,
		DefaultID: 16999,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	704: { // minecraft:acacia_fence
		BaseID:    16572,
		DefaultID: 16603,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	694: { // minecraft:acacia_fence_gate
		BaseID:    16252,
		DefaultID: 16259,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	283: { // minecraft:acacia_hanging_sign
		BaseID:    7695,
		DefaultID: 7744,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	98: { // minecraft:acacia_leaves
		BaseID:    379,
		DefaultID: 406,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	55: { // minecraft:acacia_log
		BaseID:    151,
		DefaultID: 152,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	17: { // minecraft:acacia_planks
		BaseID:    19,
		DefaultID: 19,
	},
	313: { // minecraft:acacia_pressure_plate
		BaseID:    8537,
		DefaultID: 8538,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	30: { // minecraft:acacia_sapling
		BaseID:    38,
		DefaultID: 38,
		Properties: []Property{
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	223: { // minecraft:acacia_shelf
		BaseID:    4092,
		DefaultID: 4101,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	257: { // minecraft:acacia_sign
		BaseID:    6987,
		DefaultID: 7004,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	666: { // minecraft:acacia_slab
		BaseID:    16026,
		DefaultID: 16029,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	573: { // minecraft:acacia_stairs
		BaseID:    14152,
		DefaultID: 14163,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	373: { // minecraft:acacia_trapdoor
		BaseID:    9453,
		DefaultID: 9468,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	296: { // minecraft:acacia_wall_hanging_sign
		BaseID:    8359,
		DefaultID: 8360,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	272: { // minecraft:acacia_wall_sign
		BaseID:    7439,
		DefaultID: 7440,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	79: { // minecraft:acacia_wood
		BaseID:    222,
		DefaultID: 223,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	539: { // minecraft:activator_rail
		BaseID:    13588,
		DefaultID: 13601,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"shape", PropertyEnum, []string{"north_south", "east_west", "ascending_east", "ascending_west", "ascending_north", "ascending_south"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	0: { // minecraft:air
		BaseID:    0,
		DefaultID: 0,
	},
	205: { // minecraft:allium
		BaseID:    3818,
		DefaultID: 3818,
	},
	1078: { // minecraft:amethyst_block
		BaseID:    27588,
		DefaultID: 27588,
	},
	1081: { // minecraft:amethyst_cluster
		BaseID:    27602,
		DefaultID: 27611,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1016: { // minecraft:ancient_debris
		BaseID:    26005,
		DefaultID: 26005,
	},
	6: { // minecraft:andesite
		BaseID:    6,
		DefaultID: 6,
	},
	920: { // minecraft:andesite_slab
		BaseID:    20656,
		DefaultID: 20659,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	907: { // minecraft:andesite_stairs
		BaseID:    20282,
		DefaultID: 20293,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	932: { // minecraft:andesite_wall
		BaseID:    23272,
		DefaultID: 23275,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	524: { // minecraft:anvil
		BaseID:    13375,
		DefaultID: 13375,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	417: { // minecraft:attached_melon_stem
		BaseID:    10485,
		DefaultID: 10485,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	416: { // minecraft:attached_pumpkin_stem
		BaseID:    10481,
		DefaultID: 10481,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	1253: { // minecraft:azalea
		BaseID:    35778,
		DefaultID: 35778,
	},
	106: { // minecraft:azalea_leaves
		BaseID:    603,
		DefaultID: 630,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	206: { // minecraft:azure_bluet
		BaseID:    3819,
		DefaultID: 3819,
	},
	892: { // minecraft:bamboo
		BaseID:    19465,
		DefaultID: 19465,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1"}},
			{"leaves", PropertyEnum, []string{"none", "small", "large"}},
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	63: { // minecraft:bamboo_block
		BaseID:    174,
		DefaultID: 175,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	509: { // minecraft:bamboo_button
		BaseID:    13071,
		DefaultID: 13080,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	720: { // minecraft:bamboo_door
		BaseID:    17372,
		DefaultID: 17383,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	710: { // minecraft:bamboo_fence
		BaseID:    16764,
		DefaultID: 16795,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	700: { // minecraft:bamboo_fence_gate
		BaseID:    16444,
		DefaultID: 16451,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	292: { // minecraft:bamboo_hanging_sign
		BaseID:    8271,
		DefaultID: 8320,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	25: { // minecraft:bamboo_mosaic
		BaseID:    29,
		DefaultID: 29,
	},
	673: { // minecraft:bamboo_mosaic_slab
		BaseID:    16068,
		DefaultID: 16071,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	580: { // minecraft:bamboo_mosaic_stairs
		BaseID:    14712,
		DefaultID: 14723,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	24: { // minecraft:bamboo_planks
		BaseID:    28,
		DefaultID: 28,
	},
	319: { // minecraft:bamboo_pressure_plate
		BaseID:    8549,
		DefaultID: 8550,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	891: { // minecraft:bamboo_sapling
		BaseID:    19464,
		DefaultID: 19464,
	},
	224: { // minecraft:bamboo_shelf
		BaseID:    4156,
		DefaultID: 4165,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	264: { // minecraft:bamboo_sign
		BaseID:    7211,
		DefaultID: 7228,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	672: { // minecraft:bamboo_slab
		BaseID:    16062,
		DefaultID: 16065,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	579: { // minecraft:bamboo_stairs
		BaseID:    14632,
		DefaultID: 14643,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	379: { // minecraft:bamboo_trapdoor
		BaseID:    9837,
		DefaultID: 9852,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	305: { // minecraft:bamboo_wall_hanging_sign
		BaseID:    8431,
		DefaultID: 8432,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	279: { // minecraft:bamboo_wall_sign
		BaseID:    7495,
		DefaultID: 7496,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	939: { // minecraft:barrel
		BaseID:    24928,
		DefaultID: 24929,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"open", PropertyBool, []string{"true", "false"}},
		},
	},
	582: { // minecraft:barrier
		BaseID:    14793,
		DefaultID: 14794,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	341: { // minecraft:basalt
		BaseID:    9083,
		DefaultID: 9084,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	463: { // minecraft:beacon
		BaseID:    12135,
		DefaultID: 12135,
	},
	36: { // minecraft:bedrock
		BaseID:    88,
		DefaultID: 88,
	},
	1011: { // minecraft:bee_nest
		BaseID:    25954,
		DefaultID: 25954,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"honey_level", PropertyInt, []string{"0", "1", "2", "3", "4", "5"}},
		},
	},
	1012: { // minecraft:beehive
		BaseID:    25978,
		DefaultID: 25978,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"honey_level", PropertyInt, []string{"0", "1", "2", "3", "4", "5"}},
		},
	},
	732: { // minecraft:beetroots
		BaseID:    17617,
		DefaultID: 17617,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3"}},
		},
	},
	948: { // minecraft:bell
		BaseID:    24991,
		DefaultID: 24992,
		Properties: []Property{
			{"attachment", PropertyEnum, []string{"floor", "ceiling", "single_wall", "double_wall"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1260: { // minecraft:big_dripleaf
		BaseID:    35830,
		DefaultID: 35831,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"tilt", PropertyEnum, []string{"none", "unstable", "partial", "full"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1261: { // minecraft:big_dripleaf_stem
		BaseID:    35862,
		DefaultID: 35863,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	501: { // minecraft:birch_button
		BaseID:    12879,
		DefaultID: 12888,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	712: { // minecraft:birch_door
		BaseID:    16860,
		DefaultID: 16871,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	702: { // minecraft:birch_fence
		BaseID:    16508,
		DefaultID: 16539,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	692: { // minecraft:birch_fence_gate
		BaseID:    16188,
		DefaultID: 16195,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	282: { // minecraft:birch_hanging_sign
		BaseID:    7631,
		DefaultID: 7680,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	96: { // minecraft:birch_leaves
		BaseID:    323,
		DefaultID: 350,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	53: { // minecraft:birch_log
		BaseID:    145,
		DefaultID: 146,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	15: { // minecraft:birch_planks
		BaseID:    17,
		DefaultID: 17,
	},
	311: { // minecraft:birch_pressure_plate
		BaseID:    8533,
		DefaultID: 8534,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	28: { // minecraft:birch_sapling
		BaseID:    34,
		DefaultID: 34,
		Properties: []Property{
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	225: { // minecraft:birch_shelf
		BaseID:    4220,
		DefaultID: 4229,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	256: { // minecraft:birch_sign
		BaseID:    6955,
		DefaultID: 6972,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	664: { // minecraft:birch_slab
		BaseID:    16014,
		DefaultID: 16017,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	460: { // minecraft:birch_stairs
		BaseID:    11963,
		DefaultID: 11974,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	371: { // minecraft:birch_trapdoor
		BaseID:    9325,
		DefaultID: 9340,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	295: { // minecraft:birch_wall_hanging_sign
		BaseID:    8351,
		DefaultID: 8352,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	271: { // minecraft:birch_wall_sign
		BaseID:    7431,
		DefaultID: 7432,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	77: { // minecraft:birch_wood
		BaseID:    216,
		DefaultID: 217,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	641: { // minecraft:black_banner
		BaseID:    15839,
		DefaultID: 15847,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	134: { // minecraft:black_bed
		BaseID:    2270,
		DefaultID: 2273,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1060: { // minecraft:black_candle
		BaseID:    27538,
		DefaultID: 27541,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1077: { // minecraft:black_candle_cake
		BaseID:    27586,
		DefaultID: 27587,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	611: { // minecraft:black_carpet
		BaseID:    15171,
		DefaultID: 15171,
	},
	793: { // minecraft:black_concrete
		BaseID:    17855,
		DefaultID: 17855,
	},
	841: { // minecraft:black_concrete_powder
		BaseID:    19247,
		DefaultID: 19247,
	},
	825: { // minecraft:black_concrete_slab
		BaseID:    19226,
		DefaultID: 19229,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	809: { // minecraft:black_concrete_stairs
		BaseID:    19056,
		DefaultID: 19067,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	777: { // minecraft:black_glazed_terracotta
		BaseID:    17836,
		DefaultID: 17836,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	761: { // minecraft:black_shulker_box
		BaseID:    17770,
		DefaultID: 17774,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	368: { // minecraft:black_stained_glass
		BaseID:    9196,
		DefaultID: 9196,
	},
	572: { // minecraft:black_stained_glass_pane
		BaseID:    14120,
		DefaultID: 14151,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	556: { // minecraft:black_terracotta
		BaseID:    13639,
		DefaultID: 13639,
	},
	657: { // minecraft:black_wall_banner
		BaseID:    15915,
		DefaultID: 15915,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	166: { // minecraft:black_wool
		BaseID:    2424,
		DefaultID: 2424,
	},
	198: { // minecraft:black_wool_slab
		BaseID:    3795,
		DefaultID: 3798,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	182: { // minecraft:black_wool_stairs
		BaseID:    3625,
		DefaultID: 3636,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1024: { // minecraft:blackstone
		BaseID:    26017,
		DefaultID: 26017,
	},
	1027: { // minecraft:blackstone_slab
		BaseID:    26422,
		DefaultID: 26425,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1025: { // minecraft:blackstone_stairs
		BaseID:    26018,
		DefaultID: 26029,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1026: { // minecraft:blackstone_wall
		BaseID:    26098,
		DefaultID: 26101,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	941: { // minecraft:blast_furnace
		BaseID:    24948,
		DefaultID: 24949,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	637: { // minecraft:blue_banner
		BaseID:    15775,
		DefaultID: 15783,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	130: { // minecraft:blue_bed
		BaseID:    2206,
		DefaultID: 2209,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1056: { // minecraft:blue_candle
		BaseID:    27474,
		DefaultID: 27477,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1073: { // minecraft:blue_candle_cake
		BaseID:    27578,
		DefaultID: 27579,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	607: { // minecraft:blue_carpet
		BaseID:    15167,
		DefaultID: 15167,
	},
	789: { // minecraft:blue_concrete
		BaseID:    17851,
		DefaultID: 17851,
	},
	837: { // minecraft:blue_concrete_powder
		BaseID:    19243,
		DefaultID: 19243,
	},
	821: { // minecraft:blue_concrete_slab
		BaseID:    19202,
		DefaultID: 19205,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	805: { // minecraft:blue_concrete_stairs
		BaseID:    18736,
		DefaultID: 18747,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	773: { // minecraft:blue_glazed_terracotta
		BaseID:    17820,
		DefaultID: 17820,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	889: { // minecraft:blue_ice
		BaseID:    19461,
		DefaultID: 19461,
	},
	204: { // minecraft:blue_orchid
		BaseID:    3817,
		DefaultID: 3817,
	},
	757: { // minecraft:blue_shulker_box
		BaseID:    17746,
		DefaultID: 17750,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	364: { // minecraft:blue_stained_glass
		BaseID:    9192,
		DefaultID: 9192,
	},
	568: { // minecraft:blue_stained_glass_pane
		BaseID:    13992,
		DefaultID: 14023,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	552: { // minecraft:blue_terracotta
		BaseID:    13635,
		DefaultID: 13635,
	},
	653: { // minecraft:blue_wall_banner
		BaseID:    15899,
		DefaultID: 15899,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	162: { // minecraft:blue_wool
		BaseID:    2420,
		DefaultID: 2420,
	},
	194: { // minecraft:blue_wool_slab
		BaseID:    3771,
		DefaultID: 3774,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	178: { // minecraft:blue_wool_stairs
		BaseID:    3305,
		DefaultID: 3316,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	742: { // minecraft:bone_block
		BaseID:    17658,
		DefaultID: 17659,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	221: { // minecraft:bookshelf
		BaseID:    3835,
		DefaultID: 3835,
	},
	864: { // minecraft:brain_coral
		BaseID:    19345,
		DefaultID: 19345,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	854: { // minecraft:brain_coral_block
		BaseID:    19329,
		DefaultID: 19329,
	},
	874: { // minecraft:brain_coral_fan
		BaseID:    19365,
		DefaultID: 19365,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	884: { // minecraft:brain_coral_wall_fan
		BaseID:    19421,
		DefaultID: 19421,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	440: { // minecraft:brewing_stand
		BaseID:    11599,
		DefaultID: 11606,
		Properties: []Property{
			{"has_bottle_0", PropertyBool, []string{"true", "false"}},
			{"has_bottle_1", PropertyBool, []string{"true", "false"}},
			{"has_bottle_2", PropertyBool, []string{"true", "false"}},
		},
	},
	679: { // minecraft:brick_slab
		BaseID:    16104,
		DefaultID: 16107,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	424: { // minecraft:brick_stairs
		BaseID:    10825,
		DefaultID: 10836,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	924: { // minecraft:brick_wall
		BaseID:    20680,
		DefaultID: 20683,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	219: { // minecraft:bricks
		BaseID:    3832,
		DefaultID: 3832,
	},
	738: { // minecraft:brittle_ice
		BaseID:    17651,
		DefaultID: 17651,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3"}},
		},
	},
	638: { // minecraft:brown_banner
		BaseID:    15791,
		DefaultID: 15799,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	131: { // minecraft:brown_bed
		BaseID:    2222,
		DefaultID: 2225,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1057: { // minecraft:brown_candle
		BaseID:    27490,
		DefaultID: 27493,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1074: { // minecraft:brown_candle_cake
		BaseID:    27580,
		DefaultID: 27581,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	608: { // minecraft:brown_carpet
		BaseID:    15168,
		DefaultID: 15168,
	},
	790: { // minecraft:brown_concrete
		BaseID:    17852,
		DefaultID: 17852,
	},
	838: { // minecraft:brown_concrete_powder
		BaseID:    19244,
		DefaultID: 19244,
	},
	822: { // minecraft:brown_concrete_slab
		BaseID:    19208,
		DefaultID: 19211,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	806: { // minecraft:brown_concrete_stairs
		BaseID:    18816,
		DefaultID: 18827,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	774: { // minecraft:brown_glazed_terracotta
		BaseID:    17824,
		DefaultID: 17824,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	215: { // minecraft:brown_mushroom
		BaseID:    3828,
		DefaultID: 3828,
	},
	392: { // minecraft:brown_mushroom_block
		BaseID:    9913,
		DefaultID: 9913,
		Properties: []Property{
			{"down", PropertyBool, []string{"true", "false"}},
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	758: { // minecraft:brown_shulker_box
		BaseID:    17752,
		DefaultID: 17756,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	365: { // minecraft:brown_stained_glass
		BaseID:    9193,
		DefaultID: 9193,
	},
	569: { // minecraft:brown_stained_glass_pane
		BaseID:    14024,
		DefaultID: 14055,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	553: { // minecraft:brown_terracotta
		BaseID:    13636,
		DefaultID: 13636,
	},
	654: { // minecraft:brown_wall_banner
		BaseID:    15903,
		DefaultID: 15903,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	163: { // minecraft:brown_wool
		BaseID:    2421,
		DefaultID: 2421,
	},
	195: { // minecraft:brown_wool_slab
		BaseID:    3777,
		DefaultID: 3780,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	179: { // minecraft:brown_wool_stairs
		BaseID:    3385,
		DefaultID: 3396,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	896: { // minecraft:bubble_column
		BaseID:    19480,
		DefaultID: 19480,
		Properties: []Property{
			{"drag", PropertyBool, []string{"true", "false"}},
		},
	},
	865: { // minecraft:bubble_coral
		BaseID:    19347,
		DefaultID: 19347,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	855: { // minecraft:bubble_coral_block
		BaseID:    19330,
		DefaultID: 19330,
	},
	875: { // minecraft:bubble_coral_fan
		BaseID:    19367,
		DefaultID: 19367,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	885: { // minecraft:bubble_coral_wall_fan
		BaseID:    19429,
		DefaultID: 19429,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1080: { // minecraft:budding_amethyst
		BaseID:    27601,
		DefaultID: 27601,
	},
	143: { // minecraft:bush
		BaseID:    2366,
		DefaultID: 2366,
	},
	332: { // minecraft:cactus
		BaseID:    9010,
		DefaultID: 9010,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	333: { // minecraft:cactus_flower
		BaseID:    9026,
		DefaultID: 9026,
	},
	351: { // minecraft:cake
		BaseID:    9110,
		DefaultID: 9110,
		Properties: []Property{
			{"bites", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6"}},
		},
	},
	1126: { // minecraft:calcite
		BaseID:    31358,
		DefaultID: 31358,
	},
	1127: { // minecraft:calcite_pillar
		BaseID:    31359,
		DefaultID: 31360,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	1128: { // minecraft:calcite_slab
		BaseID:    31362,
		DefaultID: 31365,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1129: { // minecraft:calcite_stairs
		BaseID:    31368,
		DefaultID: 31379,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1130: { // minecraft:calcite_wall
		BaseID:    31448,
		DefaultID: 31451,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1142: { // minecraft:calibrated_sculk_sensor
		BaseID:    32692,
		DefaultID: 32693,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"power", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"sculk_sensor_phase", PropertyEnum, []string{"inactive", "active", "cooldown"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	959: { // minecraft:campfire
		BaseID:    25063,
		DefaultID: 25066,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"signal_fire", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1044: { // minecraft:candle
		BaseID:    27282,
		DefaultID: 27285,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1061: { // minecraft:candle_cake
		BaseID:    27554,
		DefaultID: 27555,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	497: { // minecraft:carrots
		BaseID:    12815,
		DefaultID: 12815,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7"}},
		},
	},
	942: { // minecraft:cartography_table
		BaseID:    24956,
		DefaultID: 24956,
	},
	349: { // minecraft:carved_pumpkin
		BaseID:    9102,
		DefaultID: 9102,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	441: { // minecraft:cauldron
		BaseID:    11607,
		DefaultID: 11607,
	},
	895: { // minecraft:cave_air
		BaseID:    19479,
		DefaultID: 19479,
	},
	1250: { // minecraft:cave_vines
		BaseID:    35723,
		DefaultID: 35724,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25"}},
			{"berries", PropertyBool, []string{"true", "false"}},
		},
	},
	1251: { // minecraft:cave_vines_plant
		BaseID:    35775,
		DefaultID: 35776,
		Properties: []Property{
			{"berries", PropertyBool, []string{"true", "false"}},
		},
	},
	736: { // minecraft:chain_command_block
		BaseID:    17635,
		DefaultID: 17641,
		Properties: []Property{
			{"conditional", PropertyBool, []string{"true", "false"}},
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	504: { // minecraft:cherry_button
		BaseID:    12951,
		DefaultID: 12960,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	715: { // minecraft:cherry_door
		BaseID:    17052,
		DefaultID: 17063,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	705: { // minecraft:cherry_fence
		BaseID:    16604,
		DefaultID: 16635,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	695: { // minecraft:cherry_fence_gate
		BaseID:    16284,
		DefaultID: 16291,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	284: { // minecraft:cherry_hanging_sign
		BaseID:    7759,
		DefaultID: 7808,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	99: { // minecraft:cherry_leaves
		BaseID:    407,
		DefaultID: 434,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	56: { // minecraft:cherry_log
		BaseID:    154,
		DefaultID: 155,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	18: { // minecraft:cherry_planks
		BaseID:    20,
		DefaultID: 20,
	},
	314: { // minecraft:cherry_pressure_plate
		BaseID:    8539,
		DefaultID: 8540,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	31: { // minecraft:cherry_sapling
		BaseID:    40,
		DefaultID: 40,
		Properties: []Property{
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	226: { // minecraft:cherry_shelf
		BaseID:    4284,
		DefaultID: 4293,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	258: { // minecraft:cherry_sign
		BaseID:    7019,
		DefaultID: 7036,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	667: { // minecraft:cherry_slab
		BaseID:    16032,
		DefaultID: 16035,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	574: { // minecraft:cherry_stairs
		BaseID:    14232,
		DefaultID: 14243,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	374: { // minecraft:cherry_trapdoor
		BaseID:    9517,
		DefaultID: 9532,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	297: { // minecraft:cherry_wall_hanging_sign
		BaseID:    8367,
		DefaultID: 8368,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	273: { // minecraft:cherry_wall_sign
		BaseID:    7447,
		DefaultID: 7448,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	80: { // minecraft:cherry_wood
		BaseID:    225,
		DefaultID: 226,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	245: { // minecraft:chest
		BaseID:    5543,
		DefaultID: 5544,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	525: { // minecraft:chipped_anvil
		BaseID:    13379,
		DefaultID: 13379,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	222: { // minecraft:chiseled_bookshelf
		BaseID:    3836,
		DefaultID: 3899,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"slot_0_occupied", PropertyBool, []string{"true", "false"}},
			{"slot_1_occupied", PropertyBool, []string{"true", "false"}},
			{"slot_2_occupied", PropertyBool, []string{"true", "false"}},
			{"slot_3_occupied", PropertyBool, []string{"true", "false"}},
			{"slot_4_occupied", PropertyBool, []string{"true", "false"}},
			{"slot_5_occupied", PropertyBool, []string{"true", "false"}},
		},
	},
	1125: { // minecraft:chiseled_cinnabar
		BaseID:    31357,
		DefaultID: 31357,
	},
	1166: { // minecraft:chiseled_copper
		BaseID:    33234,
		DefaultID: 33234,
	},
	1283: { // minecraft:chiseled_deepslate
		BaseID:    37537,
		DefaultID: 37537,
	},
	1041: { // minecraft:chiseled_nether_bricks
		BaseID:    27279,
		DefaultID: 27279,
	},
	619: { // minecraft:chiseled_packed_ice
		BaseID:    15586,
		DefaultID: 15586,
	},
	1031: { // minecraft:chiseled_polished_blackstone
		BaseID:    26431,
		DefaultID: 26431,
	},
	536: { // minecraft:chiseled_quartz_block
		BaseID:    13504,
		DefaultID: 13504,
	},
	659: { // minecraft:chiseled_red_sandstone
		BaseID:    15920,
		DefaultID: 15920,
	},
	434: { // minecraft:chiseled_resin_bricks
		BaseID:    11480,
		DefaultID: 11480,
	},
	116: { // minecraft:chiseled_sandstone
		BaseID:    678,
		DefaultID: 678,
	},
	1147: { // minecraft:chiseled_soulshale
		BaseID:    33215,
		DefaultID: 33215,
	},
	383: { // minecraft:chiseled_stone_bricks
		BaseID:    9904,
		DefaultID: 9904,
	},
	1112: { // minecraft:chiseled_sulfur
		BaseID:    30123,
		DefaultID: 30123,
	},
	1093: { // minecraft:chiseled_tuff
		BaseID:    28472,
		DefaultID: 28472,
	},
	1098: { // minecraft:chiseled_tuff_bricks
		BaseID:    28884,
		DefaultID: 28884,
	},
	723: { // minecraft:chorus_flower
		BaseID:    17506,
		DefaultID: 17506,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5"}},
		},
	},
	722: { // minecraft:chorus_plant
		BaseID:    17442,
		DefaultID: 17505,
		Properties: []Property{
			{"down", PropertyBool, []string{"true", "false"}},
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1113: { // minecraft:cinnabar
		BaseID:    30124,
		DefaultID: 30124,
	},
	1122: { // minecraft:cinnabar_brick_slab
		BaseID:    30947,
		DefaultID: 30950,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1123: { // minecraft:cinnabar_brick_stairs
		BaseID:    30953,
		DefaultID: 30964,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1124: { // minecraft:cinnabar_brick_wall
		BaseID:    31033,
		DefaultID: 31036,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1121: { // minecraft:cinnabar_bricks
		BaseID:    30946,
		DefaultID: 30946,
	},
	1114: { // minecraft:cinnabar_slab
		BaseID:    30125,
		DefaultID: 30128,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1115: { // minecraft:cinnabar_stairs
		BaseID:    30131,
		DefaultID: 30142,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1116: { // minecraft:cinnabar_wall
		BaseID:    30211,
		DefaultID: 30214,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	334: { // minecraft:clay
		BaseID:    9027,
		DefaultID: 9027,
	},
	1307: { // minecraft:closed_eyeblossom
		BaseID:    37836,
		DefaultID: 37836,
	},
	613: { // minecraft:coal_block
		BaseID:    15173,
		DefaultID: 15173,
	},
	48: { // minecraft:coal_ore
		BaseID:    136,
		DefaultID: 136,
	},
	10: { // minecraft:coarse_dirt
		BaseID:    11,
		DefaultID: 11,
	},
	1267: { // minecraft:cobbled_deepslate
		BaseID:    35893,
		DefaultID: 35893,
	},
	1269: { // minecraft:cobbled_deepslate_slab
		BaseID:    35974,
		DefaultID: 35977,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1268: { // minecraft:cobbled_deepslate_stairs
		BaseID:    35894,
		DefaultID: 35905,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1270: { // minecraft:cobbled_deepslate_wall
		BaseID:    35980,
		DefaultID: 35983,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	12: { // minecraft:cobblestone
		BaseID:    14,
		DefaultID: 14,
	},
	678: { // minecraft:cobblestone_slab
		BaseID:    16098,
		DefaultID: 16101,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	268: { // minecraft:cobblestone_stairs
		BaseID:    7335,
		DefaultID: 7346,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	464: { // minecraft:cobblestone_wall
		BaseID:    12136,
		DefaultID: 12139,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	139: { // minecraft:cobweb
		BaseID:    2362,
		DefaultID: 2362,
	},
	450: { // minecraft:cocoa
		BaseID:    11628,
		DefaultID: 11628,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	462: { // minecraft:command_block
		BaseID:    12123,
		DefaultID: 12129,
		Properties: []Property{
			{"conditional", PropertyBool, []string{"true", "false"}},
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	530: { // minecraft:comparator
		BaseID:    13443,
		DefaultID: 13444,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"mode", PropertyEnum, []string{"compare", "subtract"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1009: { // minecraft:composter
		BaseID:    25929,
		DefaultID: 25929,
		Properties: []Property{
			{"level", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8"}},
		},
	},
	890: { // minecraft:conduit
		BaseID:    19462,
		DefaultID: 19462,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	396: { // minecraft:copper_bars
		BaseID:    10137,
		DefaultID: 10168,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1148: { // minecraft:copper_block
		BaseID:    33216,
		DefaultID: 33216,
	},
	1214: { // minecraft:copper_bulb
		BaseID:    34970,
		DefaultID: 34973,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	405: { // minecraft:copper_chain
		BaseID:    10399,
		DefaultID: 10402,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1222: { // minecraft:copper_chest
		BaseID:    35002,
		DefaultID: 35003,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1190: { // minecraft:copper_door
		BaseID:    33930,
		DefaultID: 33941,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1230: { // minecraft:copper_golem_statue
		BaseID:    35194,
		DefaultID: 35195,
		Properties: []Property{
			{"copper_golem_pose", PropertyEnum, []string{"standing", "sitting", "running", "star"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1206: { // minecraft:copper_grate
		BaseID:    34954,
		DefaultID: 34955,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	951: { // minecraft:copper_lantern
		BaseID:    25031,
		DefaultID: 25034,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1156: { // minecraft:copper_ore
		BaseID:    33224,
		DefaultID: 33224,
	},
	345: { // minecraft:copper_torch
		BaseID:    9094,
		DefaultID: 9094,
	},
	1198: { // minecraft:copper_trapdoor
		BaseID:    34442,
		DefaultID: 34457,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	346: { // minecraft:copper_wall_torch
		BaseID:    9095,
		DefaultID: 9095,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	212: { // minecraft:cornflower
		BaseID:    3825,
		DefaultID: 3825,
	},
	1284: { // minecraft:cracked_deepslate_bricks
		BaseID:    37538,
		DefaultID: 37538,
	},
	1285: { // minecraft:cracked_deepslate_tiles
		BaseID:    37539,
		DefaultID: 37539,
	},
	1042: { // minecraft:cracked_nether_bricks
		BaseID:    27280,
		DefaultID: 27280,
	},
	1030: { // minecraft:cracked_polished_blackstone_bricks
		BaseID:    26430,
		DefaultID: 26430,
	},
	382: { // minecraft:cracked_stone_bricks
		BaseID:    9903,
		DefaultID: 9903,
	},
	1299: { // minecraft:crafter
		BaseID:    37576,
		DefaultID: 37621,
		Properties: []Property{
			{"crafting", PropertyBool, []string{"true", "false"}},
			{"orientation", PropertyEnum, []string{"down_east", "down_north", "down_south", "down_west", "up_east", "up_north", "up_south", "up_west", "west_up", "east_up", "north_up", "south_up"}},
			{"triggered", PropertyBool, []string{"true", "false"}},
		},
	},
	250: { // minecraft:crafting_table
		BaseID:    6866,
		DefaultID: 6866,
	},
	243: { // minecraft:creaking_heart
		BaseID:    5445,
		DefaultID: 5452,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"creaking_heart_state", PropertyEnum, []string{"uprooted", "dormant", "awake"}},
			{"natural", PropertyBool, []string{"true", "false"}},
		},
	},
	518: { // minecraft:creeper_head
		BaseID:    13255,
		DefaultID: 13271,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	519: { // minecraft:creeper_wall_head
		BaseID:    13287,
		DefaultID: 13288,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	997: { // minecraft:crimson_button
		BaseID:    25652,
		DefaultID: 25661,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	999: { // minecraft:crimson_door
		BaseID:    25700,
		DefaultID: 25711,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	989: { // minecraft:crimson_fence
		BaseID:    25236,
		DefaultID: 25267,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	993: { // minecraft:crimson_fence_gate
		BaseID:    25428,
		DefaultID: 25435,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	976: { // minecraft:crimson_fungus
		BaseID:    25161,
		DefaultID: 25161,
	},
	288: { // minecraft:crimson_hanging_sign
		BaseID:    8015,
		DefaultID: 8064,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	973: { // minecraft:crimson_hyphae
		BaseID:    25154,
		DefaultID: 25155,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	975: { // minecraft:crimson_nylium
		BaseID:    25160,
		DefaultID: 25160,
	},
	983: { // minecraft:crimson_planks
		BaseID:    25218,
		DefaultID: 25218,
	},
	987: { // minecraft:crimson_pressure_plate
		BaseID:    25232,
		DefaultID: 25233,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	982: { // minecraft:crimson_roots
		BaseID:    25217,
		DefaultID: 25217,
	},
	227: { // minecraft:crimson_shelf
		BaseID:    4348,
		DefaultID: 4357,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1001: { // minecraft:crimson_sign
		BaseID:    25828,
		DefaultID: 25845,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	985: { // minecraft:crimson_slab
		BaseID:    25220,
		DefaultID: 25223,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	995: { // minecraft:crimson_stairs
		BaseID:    25492,
		DefaultID: 25503,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	971: { // minecraft:crimson_stem
		BaseID:    25148,
		DefaultID: 25149,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	991: { // minecraft:crimson_trapdoor
		BaseID:    25300,
		DefaultID: 25315,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	303: { // minecraft:crimson_wall_hanging_sign
		BaseID:    8415,
		DefaultID: 8416,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1003: { // minecraft:crimson_wall_sign
		BaseID:    25892,
		DefaultID: 25893,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1017: { // minecraft:crying_obsidian
		BaseID:    26006,
		DefaultID: 26006,
	},
	1158: { // minecraft:cut_copper
		BaseID:    33226,
		DefaultID: 33226,
	},
	1182: { // minecraft:cut_copper_slab
		BaseID:    33882,
		DefaultID: 33885,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1174: { // minecraft:cut_copper_stairs
		BaseID:    33242,
		DefaultID: 33253,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	660: { // minecraft:cut_red_sandstone
		BaseID:    15921,
		DefaultID: 15921,
	},
	685: { // minecraft:cut_red_sandstone_slab
		BaseID:    16140,
		DefaultID: 16143,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	117: { // minecraft:cut_sandstone
		BaseID:    679,
		DefaultID: 679,
	},
	676: { // minecraft:cut_sandstone_slab
		BaseID:    16086,
		DefaultID: 16089,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	635: { // minecraft:cyan_banner
		BaseID:    15743,
		DefaultID: 15751,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	128: { // minecraft:cyan_bed
		BaseID:    2174,
		DefaultID: 2177,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1054: { // minecraft:cyan_candle
		BaseID:    27442,
		DefaultID: 27445,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1071: { // minecraft:cyan_candle_cake
		BaseID:    27574,
		DefaultID: 27575,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	605: { // minecraft:cyan_carpet
		BaseID:    15165,
		DefaultID: 15165,
	},
	787: { // minecraft:cyan_concrete
		BaseID:    17849,
		DefaultID: 17849,
	},
	835: { // minecraft:cyan_concrete_powder
		BaseID:    19241,
		DefaultID: 19241,
	},
	819: { // minecraft:cyan_concrete_slab
		BaseID:    19190,
		DefaultID: 19193,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	803: { // minecraft:cyan_concrete_stairs
		BaseID:    18576,
		DefaultID: 18587,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	771: { // minecraft:cyan_glazed_terracotta
		BaseID:    17812,
		DefaultID: 17812,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	755: { // minecraft:cyan_shulker_box
		BaseID:    17734,
		DefaultID: 17738,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	362: { // minecraft:cyan_stained_glass
		BaseID:    9190,
		DefaultID: 9190,
	},
	566: { // minecraft:cyan_stained_glass_pane
		BaseID:    13928,
		DefaultID: 13959,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	550: { // minecraft:cyan_terracotta
		BaseID:    13633,
		DefaultID: 13633,
	},
	651: { // minecraft:cyan_wall_banner
		BaseID:    15891,
		DefaultID: 15891,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	160: { // minecraft:cyan_wool
		BaseID:    2418,
		DefaultID: 2418,
	},
	192: { // minecraft:cyan_wool_slab
		BaseID:    3759,
		DefaultID: 3762,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	176: { // minecraft:cyan_wool_stairs
		BaseID:    3145,
		DefaultID: 3156,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	526: { // minecraft:damaged_anvil
		BaseID:    13383,
		DefaultID: 13383,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	200: { // minecraft:dandelion
		BaseID:    3813,
		DefaultID: 3813,
	},
	505: { // minecraft:dark_oak_button
		BaseID:    12975,
		DefaultID: 12984,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	716: { // minecraft:dark_oak_door
		BaseID:    17116,
		DefaultID: 17127,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	706: { // minecraft:dark_oak_fence
		BaseID:    16636,
		DefaultID: 16667,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	696: { // minecraft:dark_oak_fence_gate
		BaseID:    16316,
		DefaultID: 16323,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	286: { // minecraft:dark_oak_hanging_sign
		BaseID:    7887,
		DefaultID: 7936,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	100: { // minecraft:dark_oak_leaves
		BaseID:    435,
		DefaultID: 462,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	57: { // minecraft:dark_oak_log
		BaseID:    157,
		DefaultID: 158,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	19: { // minecraft:dark_oak_planks
		BaseID:    21,
		DefaultID: 21,
	},
	315: { // minecraft:dark_oak_pressure_plate
		BaseID:    8541,
		DefaultID: 8542,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	32: { // minecraft:dark_oak_sapling
		BaseID:    42,
		DefaultID: 42,
		Properties: []Property{
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	228: { // minecraft:dark_oak_shelf
		BaseID:    4412,
		DefaultID: 4421,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	260: { // minecraft:dark_oak_sign
		BaseID:    7083,
		DefaultID: 7100,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	668: { // minecraft:dark_oak_slab
		BaseID:    16038,
		DefaultID: 16041,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	575: { // minecraft:dark_oak_stairs
		BaseID:    14312,
		DefaultID: 14323,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	375: { // minecraft:dark_oak_trapdoor
		BaseID:    9581,
		DefaultID: 9596,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	299: { // minecraft:dark_oak_wall_hanging_sign
		BaseID:    8383,
		DefaultID: 8384,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	275: { // minecraft:dark_oak_wall_sign
		BaseID:    7463,
		DefaultID: 7464,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	81: { // minecraft:dark_oak_wood
		BaseID:    228,
		DefaultID: 229,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	587: { // minecraft:dark_prismarine
		BaseID:    14893,
		DefaultID: 14893,
	},
	593: { // minecraft:dark_prismarine_slab
		BaseID:    15146,
		DefaultID: 15149,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	590: { // minecraft:dark_prismarine_stairs
		BaseID:    15054,
		DefaultID: 15065,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	531: { // minecraft:daylight_detector
		BaseID:    13459,
		DefaultID: 13475,
		Properties: []Property{
			{"inverted", PropertyBool, []string{"true", "false"}},
			{"power", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	859: { // minecraft:dead_brain_coral
		BaseID:    19335,
		DefaultID: 19335,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	849: { // minecraft:dead_brain_coral_block
		BaseID:    19324,
		DefaultID: 19324,
	},
	869: { // minecraft:dead_brain_coral_fan
		BaseID:    19355,
		DefaultID: 19355,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	879: { // minecraft:dead_brain_coral_wall_fan
		BaseID:    19381,
		DefaultID: 19381,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	860: { // minecraft:dead_bubble_coral
		BaseID:    19337,
		DefaultID: 19337,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	850: { // minecraft:dead_bubble_coral_block
		BaseID:    19325,
		DefaultID: 19325,
	},
	870: { // minecraft:dead_bubble_coral_fan
		BaseID:    19357,
		DefaultID: 19357,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	880: { // minecraft:dead_bubble_coral_wall_fan
		BaseID:    19389,
		DefaultID: 19389,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	142: { // minecraft:dead_bush
		BaseID:    2365,
		DefaultID: 2365,
	},
	861: { // minecraft:dead_fire_coral
		BaseID:    19339,
		DefaultID: 19339,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	851: { // minecraft:dead_fire_coral_block
		BaseID:    19326,
		DefaultID: 19326,
	},
	871: { // minecraft:dead_fire_coral_fan
		BaseID:    19359,
		DefaultID: 19359,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	881: { // minecraft:dead_fire_coral_wall_fan
		BaseID:    19397,
		DefaultID: 19397,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	862: { // minecraft:dead_horn_coral
		BaseID:    19341,
		DefaultID: 19341,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	852: { // minecraft:dead_horn_coral_block
		BaseID:    19327,
		DefaultID: 19327,
	},
	872: { // minecraft:dead_horn_coral_fan
		BaseID:    19361,
		DefaultID: 19361,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	882: { // minecraft:dead_horn_coral_wall_fan
		BaseID:    19405,
		DefaultID: 19405,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	858: { // minecraft:dead_tube_coral
		BaseID:    19333,
		DefaultID: 19333,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	848: { // minecraft:dead_tube_coral_block
		BaseID:    19323,
		DefaultID: 19323,
	},
	868: { // minecraft:dead_tube_coral_fan
		BaseID:    19353,
		DefaultID: 19353,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	878: { // minecraft:dead_tube_coral_wall_fan
		BaseID:    19373,
		DefaultID: 19373,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1298: { // minecraft:decorated_pot
		BaseID:    37560,
		DefaultID: 37569,
		Properties: []Property{
			{"cracked", PropertyBool, []string{"true", "false"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1266: { // minecraft:deepslate
		BaseID:    35890,
		DefaultID: 35891,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	1281: { // minecraft:deepslate_brick_slab
		BaseID:    37207,
		DefaultID: 37210,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1280: { // minecraft:deepslate_brick_stairs
		BaseID:    37127,
		DefaultID: 37138,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1282: { // minecraft:deepslate_brick_wall
		BaseID:    37213,
		DefaultID: 37216,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1279: { // minecraft:deepslate_bricks
		BaseID:    37126,
		DefaultID: 37126,
	},
	49: { // minecraft:deepslate_coal_ore
		BaseID:    137,
		DefaultID: 137,
	},
	1157: { // minecraft:deepslate_copper_ore
		BaseID:    33225,
		DefaultID: 33225,
	},
	248: { // minecraft:deepslate_diamond_ore
		BaseID:    6864,
		DefaultID: 6864,
	},
	454: { // minecraft:deepslate_emerald_ore
		BaseID:    11729,
		DefaultID: 11729,
	},
	45: { // minecraft:deepslate_gold_ore
		BaseID:    133,
		DefaultID: 133,
	},
	47: { // minecraft:deepslate_iron_ore
		BaseID:    135,
		DefaultID: 135,
	},
	112: { // minecraft:deepslate_lapis_ore
		BaseID:    663,
		DefaultID: 663,
	},
	321: { // minecraft:deepslate_redstone_ore
		BaseID:    8553,
		DefaultID: 8554,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	1277: { // minecraft:deepslate_tile_slab
		BaseID:    36796,
		DefaultID: 36799,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1276: { // minecraft:deepslate_tile_stairs
		BaseID:    36716,
		DefaultID: 36727,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1278: { // minecraft:deepslate_tile_wall
		BaseID:    36802,
		DefaultID: 36805,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1275: { // minecraft:deepslate_tiles
		BaseID:    36715,
		DefaultID: 36715,
	},
	137: { // minecraft:detector_rail
		BaseID:    2326,
		DefaultID: 2339,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"shape", PropertyEnum, []string{"north_south", "east_west", "ascending_east", "ascending_west", "ascending_north", "ascending_south"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	249: { // minecraft:diamond_block
		BaseID:    6865,
		DefaultID: 6865,
	},
	247: { // minecraft:diamond_ore
		BaseID:    6863,
		DefaultID: 6863,
	},
	4: { // minecraft:diorite
		BaseID:    4,
		DefaultID: 4,
	},
	923: { // minecraft:diorite_slab
		BaseID:    20674,
		DefaultID: 20677,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	910: { // minecraft:diorite_stairs
		BaseID:    20522,
		DefaultID: 20533,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	936: { // minecraft:diorite_wall
		BaseID:    24568,
		DefaultID: 24571,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	9: { // minecraft:dirt
		BaseID:    10,
		DefaultID: 10,
	},
	733: { // minecraft:dirt_path
		BaseID:    17621,
		DefaultID: 17621,
	},
	114: { // minecraft:dispenser
		BaseID:    665,
		DefaultID: 666,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"triggered", PropertyBool, []string{"true", "false"}},
		},
	},
	448: { // minecraft:dragon_egg
		BaseID:    11625,
		DefaultID: 11625,
	},
	520: { // minecraft:dragon_head
		BaseID:    13295,
		DefaultID: 13311,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	521: { // minecraft:dragon_wall_head
		BaseID:    13327,
		DefaultID: 13328,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	847: { // minecraft:dried_ghast
		BaseID:    19291,
		DefaultID: 19292,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"hydration", PropertyInt, []string{"0", "1", "2", "3"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	844: { // minecraft:dried_kelp_block
		BaseID:    19275,
		DefaultID: 19275,
	},
	1246: { // minecraft:dripstone_block
		BaseID:    35642,
		DefaultID: 35642,
	},
	540: { // minecraft:dropper
		BaseID:    13612,
		DefaultID: 13613,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"triggered", PropertyBool, []string{"true", "false"}},
		},
	},
	458: { // minecraft:emerald_block
		BaseID:    11882,
		DefaultID: 11882,
	},
	453: { // minecraft:emerald_ore
		BaseID:    11728,
		DefaultID: 11728,
	},
	439: { // minecraft:enchanting_table
		BaseID:    11598,
		DefaultID: 11598,
	},
	734: { // minecraft:end_gateway
		BaseID:    17622,
		DefaultID: 17622,
	},
	445: { // minecraft:end_portal
		BaseID:    11615,
		DefaultID: 11615,
	},
	446: { // minecraft:end_portal_frame
		BaseID:    11616,
		DefaultID: 11620,
		Properties: []Property{
			{"eye", PropertyBool, []string{"true", "false"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	721: { // minecraft:end_rod
		BaseID:    17436,
		DefaultID: 17440,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	447: { // minecraft:end_stone
		BaseID:    11624,
		DefaultID: 11624,
	},
	916: { // minecraft:end_stone_brick_slab
		BaseID:    20632,
		DefaultID: 20635,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	902: { // minecraft:end_stone_brick_stairs
		BaseID:    19882,
		DefaultID: 19893,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	935: { // minecraft:end_stone_brick_wall
		BaseID:    24244,
		DefaultID: 24247,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	728: { // minecraft:end_stone_bricks
		BaseID:    17602,
		DefaultID: 17602,
	},
	455: { // minecraft:ender_chest
		BaseID:    11730,
		DefaultID: 11731,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1167: { // minecraft:exposed_chiseled_copper
		BaseID:    33235,
		DefaultID: 33235,
	},
	1149: { // minecraft:exposed_copper
		BaseID:    33217,
		DefaultID: 33217,
	},
	397: { // minecraft:exposed_copper_bars
		BaseID:    10169,
		DefaultID: 10200,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1215: { // minecraft:exposed_copper_bulb
		BaseID:    34974,
		DefaultID: 34977,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	406: { // minecraft:exposed_copper_chain
		BaseID:    10405,
		DefaultID: 10408,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1223: { // minecraft:exposed_copper_chest
		BaseID:    35026,
		DefaultID: 35027,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1191: { // minecraft:exposed_copper_door
		BaseID:    33994,
		DefaultID: 34005,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1231: { // minecraft:exposed_copper_golem_statue
		BaseID:    35226,
		DefaultID: 35227,
		Properties: []Property{
			{"copper_golem_pose", PropertyEnum, []string{"standing", "sitting", "running", "star"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1207: { // minecraft:exposed_copper_grate
		BaseID:    34956,
		DefaultID: 34957,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	952: { // minecraft:exposed_copper_lantern
		BaseID:    25035,
		DefaultID: 25038,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1199: { // minecraft:exposed_copper_trapdoor
		BaseID:    34506,
		DefaultID: 34521,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1159: { // minecraft:exposed_cut_copper
		BaseID:    33227,
		DefaultID: 33227,
	},
	1183: { // minecraft:exposed_cut_copper_slab
		BaseID:    33888,
		DefaultID: 33891,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1175: { // minecraft:exposed_cut_copper_stairs
		BaseID:    33322,
		DefaultID: 33333,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1239: { // minecraft:exposed_lightning_rod
		BaseID:    35474,
		DefaultID: 35493,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	252: { // minecraft:farmland
		BaseID:    6875,
		DefaultID: 6875,
		Properties: []Property{
			{"moisture", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7"}},
		},
	},
	141: { // minecraft:fern
		BaseID:    2364,
		DefaultID: 2364,
	},
	240: { // minecraft:fire
		BaseID:    4931,
		DefaultID: 4962,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	866: { // minecraft:fire_coral
		BaseID:    19349,
		DefaultID: 19349,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	856: { // minecraft:fire_coral_block
		BaseID:    19331,
		DefaultID: 19331,
	},
	876: { // minecraft:fire_coral_fan
		BaseID:    19369,
		DefaultID: 19369,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	886: { // minecraft:fire_coral_wall_fan
		BaseID:    19437,
		DefaultID: 19437,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1310: { // minecraft:firefly_bush
		BaseID:    37839,
		DefaultID: 37839,
	},
	943: { // minecraft:fletching_table
		BaseID:    24957,
		DefaultID: 24957,
	},
	466: { // minecraft:flower_pot
		BaseID:    12784,
		DefaultID: 12784,
	},
	1254: { // minecraft:flowering_azalea
		BaseID:    35779,
		DefaultID: 35779,
	},
	107: { // minecraft:flowering_azalea_leaves
		BaseID:    631,
		DefaultID: 658,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1296: { // minecraft:frogspawn
		BaseID:    37558,
		DefaultID: 37558,
	},
	737: { // minecraft:frosted_ice
		BaseID:    17647,
		DefaultID: 17647,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3"}},
		},
	},
	253: { // minecraft:furnace
		BaseID:    6883,
		DefaultID: 6884,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	1035: { // minecraft:gilded_blackstone
		BaseID:    26842,
		DefaultID: 26842,
	},
	110: { // minecraft:glass
		BaseID:    661,
		DefaultID: 661,
	},
	413: { // minecraft:glass_pane
		BaseID:    10447,
		DefaultID: 10478,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	421: { // minecraft:glow_lichen
		BaseID:    10537,
		DefaultID: 10664,
		Properties: []Property{
			{"down", PropertyBool, []string{"true", "false"}},
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	347: { // minecraft:glowstone
		BaseID:    9099,
		DefaultID: 9099,
	},
	217: { // minecraft:gold_block
		BaseID:    3830,
		DefaultID: 3830,
	},
	44: { // minecraft:gold_ore
		BaseID:    132,
		DefaultID: 132,
	},
	201: { // minecraft:golden_dandelion
		BaseID:    3814,
		DefaultID: 3814,
	},
	2: { // minecraft:granite
		BaseID:    2,
		DefaultID: 2,
	},
	919: { // minecraft:granite_slab
		BaseID:    20650,
		DefaultID: 20653,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	906: { // minecraft:granite_stairs
		BaseID:    20202,
		DefaultID: 20213,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	928: { // minecraft:granite_wall
		BaseID:    21976,
		DefaultID: 21979,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	8: { // minecraft:grass_block
		BaseID:    8,
		DefaultID: 9,
		Properties: []Property{
			{"snowy", PropertyBool, []string{"true", "false"}},
		},
	},
	42: { // minecraft:gravel
		BaseID:    127,
		DefaultID: 127,
	},
	633: { // minecraft:gray_banner
		BaseID:    15711,
		DefaultID: 15719,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	126: { // minecraft:gray_bed
		BaseID:    2142,
		DefaultID: 2145,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1052: { // minecraft:gray_candle
		BaseID:    27410,
		DefaultID: 27413,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1069: { // minecraft:gray_candle_cake
		BaseID:    27570,
		DefaultID: 27571,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	603: { // minecraft:gray_carpet
		BaseID:    15163,
		DefaultID: 15163,
	},
	785: { // minecraft:gray_concrete
		BaseID:    17847,
		DefaultID: 17847,
	},
	833: { // minecraft:gray_concrete_powder
		BaseID:    19239,
		DefaultID: 19239,
	},
	817: { // minecraft:gray_concrete_slab
		BaseID:    19178,
		DefaultID: 19181,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	801: { // minecraft:gray_concrete_stairs
		BaseID:    18416,
		DefaultID: 18427,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	769: { // minecraft:gray_glazed_terracotta
		BaseID:    17804,
		DefaultID: 17804,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	753: { // minecraft:gray_shulker_box
		BaseID:    17722,
		DefaultID: 17726,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	360: { // minecraft:gray_stained_glass
		BaseID:    9188,
		DefaultID: 9188,
	},
	564: { // minecraft:gray_stained_glass_pane
		BaseID:    13864,
		DefaultID: 13895,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	548: { // minecraft:gray_terracotta
		BaseID:    13631,
		DefaultID: 13631,
	},
	649: { // minecraft:gray_wall_banner
		BaseID:    15883,
		DefaultID: 15883,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	158: { // minecraft:gray_wool
		BaseID:    2416,
		DefaultID: 2416,
	},
	190: { // minecraft:gray_wool_slab
		BaseID:    3747,
		DefaultID: 3750,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	174: { // minecraft:gray_wool_stairs
		BaseID:    2985,
		DefaultID: 2996,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	639: { // minecraft:green_banner
		BaseID:    15807,
		DefaultID: 15815,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	132: { // minecraft:green_bed
		BaseID:    2238,
		DefaultID: 2241,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1058: { // minecraft:green_candle
		BaseID:    27506,
		DefaultID: 27509,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1075: { // minecraft:green_candle_cake
		BaseID:    27582,
		DefaultID: 27583,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	609: { // minecraft:green_carpet
		BaseID:    15169,
		DefaultID: 15169,
	},
	791: { // minecraft:green_concrete
		BaseID:    17853,
		DefaultID: 17853,
	},
	839: { // minecraft:green_concrete_powder
		BaseID:    19245,
		DefaultID: 19245,
	},
	823: { // minecraft:green_concrete_slab
		BaseID:    19214,
		DefaultID: 19217,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	807: { // minecraft:green_concrete_stairs
		BaseID:    18896,
		DefaultID: 18907,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	775: { // minecraft:green_glazed_terracotta
		BaseID:    17828,
		DefaultID: 17828,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	759: { // minecraft:green_shulker_box
		BaseID:    17758,
		DefaultID: 17762,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	366: { // minecraft:green_stained_glass
		BaseID:    9194,
		DefaultID: 9194,
	},
	570: { // minecraft:green_stained_glass_pane
		BaseID:    14056,
		DefaultID: 14087,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	554: { // minecraft:green_terracotta
		BaseID:    13637,
		DefaultID: 13637,
	},
	655: { // minecraft:green_wall_banner
		BaseID:    15907,
		DefaultID: 15907,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	164: { // minecraft:green_wool
		BaseID:    2422,
		DefaultID: 2422,
	},
	196: { // minecraft:green_wool_slab
		BaseID:    3783,
		DefaultID: 3786,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	180: { // minecraft:green_wool_stairs
		BaseID:    3465,
		DefaultID: 3476,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	944: { // minecraft:grindstone
		BaseID:    24958,
		DefaultID: 24962,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	1263: { // minecraft:hanging_roots
		BaseID:    35886,
		DefaultID: 35887,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	595: { // minecraft:hay_block
		BaseID:    15153,
		DefaultID: 15154,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	1302: { // minecraft:heavy_core
		BaseID:    37668,
		DefaultID: 37669,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	529: { // minecraft:heavy_weighted_pressure_plate
		BaseID:    13427,
		DefaultID: 13427,
		Properties: []Property{
			{"power", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	1013: { // minecraft:honey_block
		BaseID:    26002,
		DefaultID: 26002,
	},
	1014: { // minecraft:honeycomb_block
		BaseID:    26003,
		DefaultID: 26003,
	},
	534: { // minecraft:hopper
		BaseID:    13493,
		DefaultID: 13493,
		Properties: []Property{
			{"enabled", PropertyBool, []string{"true", "false"}},
			{"facing", PropertyEnum, []string{"down", "north", "south", "west", "east"}},
		},
	},
	867: { // minecraft:horn_coral
		BaseID:    19351,
		DefaultID: 19351,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	857: { // minecraft:horn_coral_block
		BaseID:    19332,
		DefaultID: 19332,
	},
	877: { // minecraft:horn_coral_fan
		BaseID:    19371,
		DefaultID: 19371,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	887: { // minecraft:horn_coral_wall_fan
		BaseID:    19445,
		DefaultID: 19445,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	326: { // minecraft:ice
		BaseID:    8597,
		DefaultID: 8597,
	},
	1079: { // minecraft:ice_crystal
		BaseID:    27589,
		DefaultID: 27598,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1247: { // minecraft:icicle
		BaseID:    35643,
		DefaultID: 35668,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"thickness", PropertyEnum, []string{"tip_merge", "tip", "frustum", "middle", "base"}},
			{"vertical_direction", PropertyEnum, []string{"up", "down"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	391: { // minecraft:infested_chiseled_stone_bricks
		BaseID:    9912,
		DefaultID: 9912,
	},
	387: { // minecraft:infested_cobblestone
		BaseID:    9908,
		DefaultID: 9908,
	},
	390: { // minecraft:infested_cracked_stone_bricks
		BaseID:    9911,
		DefaultID: 9911,
	},
	1286: { // minecraft:infested_deepslate
		BaseID:    37540,
		DefaultID: 37541,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	389: { // minecraft:infested_mossy_stone_bricks
		BaseID:    9910,
		DefaultID: 9910,
	},
	386: { // minecraft:infested_stone
		BaseID:    9907,
		DefaultID: 9907,
	},
	388: { // minecraft:infested_stone_bricks
		BaseID:    9909,
		DefaultID: 9909,
	},
	395: { // minecraft:iron_bars
		BaseID:    10105,
		DefaultID: 10136,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	218: { // minecraft:iron_block
		BaseID:    3831,
		DefaultID: 3831,
	},
	404: { // minecraft:iron_chain
		BaseID:    10393,
		DefaultID: 10396,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	308: { // minecraft:iron_door
		BaseID:    8465,
		DefaultID: 8476,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	46: { // minecraft:iron_ore
		BaseID:    134,
		DefaultID: 134,
	},
	584: { // minecraft:iron_trapdoor
		BaseID:    14827,
		DefaultID: 14842,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	350: { // minecraft:jack_o_lantern
		BaseID:    9106,
		DefaultID: 9106,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	1006: { // minecraft:jigsaw
		BaseID:    25912,
		DefaultID: 25922,
		Properties: []Property{
			{"orientation", PropertyEnum, []string{"down_east", "down_north", "down_south", "down_west", "up_east", "up_north", "up_south", "up_west", "west_up", "east_up", "north_up", "south_up"}},
		},
	},
	336: { // minecraft:jukebox
		BaseID:    9044,
		DefaultID: 9047,
		Properties: []Property{
			{"has_record", PropertyBool, []string{"true", "false"}},
			{"playlist_mode", PropertyBool, []string{"true", "false"}},
		},
	},
	502: { // minecraft:jungle_button
		BaseID:    12903,
		DefaultID: 12912,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	713: { // minecraft:jungle_door
		BaseID:    16924,
		DefaultID: 16935,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	703: { // minecraft:jungle_fence
		BaseID:    16540,
		DefaultID: 16571,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	693: { // minecraft:jungle_fence_gate
		BaseID:    16220,
		DefaultID: 16227,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	285: { // minecraft:jungle_hanging_sign
		BaseID:    7823,
		DefaultID: 7872,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	97: { // minecraft:jungle_leaves
		BaseID:    351,
		DefaultID: 378,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	54: { // minecraft:jungle_log
		BaseID:    148,
		DefaultID: 149,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	16: { // minecraft:jungle_planks
		BaseID:    18,
		DefaultID: 18,
	},
	312: { // minecraft:jungle_pressure_plate
		BaseID:    8535,
		DefaultID: 8536,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	29: { // minecraft:jungle_sapling
		BaseID:    36,
		DefaultID: 36,
		Properties: []Property{
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	229: { // minecraft:jungle_shelf
		BaseID:    4476,
		DefaultID: 4485,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	259: { // minecraft:jungle_sign
		BaseID:    7051,
		DefaultID: 7068,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	665: { // minecraft:jungle_slab
		BaseID:    16020,
		DefaultID: 16023,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	461: { // minecraft:jungle_stairs
		BaseID:    12043,
		DefaultID: 12054,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	372: { // minecraft:jungle_trapdoor
		BaseID:    9389,
		DefaultID: 9404,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	298: { // minecraft:jungle_wall_hanging_sign
		BaseID:    8375,
		DefaultID: 8376,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	274: { // minecraft:jungle_wall_sign
		BaseID:    7455,
		DefaultID: 7456,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	78: { // minecraft:jungle_wood
		BaseID:    219,
		DefaultID: 220,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	842: { // minecraft:kelp
		BaseID:    19248,
		DefaultID: 19248,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25"}},
		},
	},
	843: { // minecraft:kelp_plant
		BaseID:    19274,
		DefaultID: 19274,
	},
	266: { // minecraft:ladder
		BaseID:    7307,
		DefaultID: 7308,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	949: { // minecraft:lantern
		BaseID:    25023,
		DefaultID: 25026,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	113: { // minecraft:lapis_block
		BaseID:    664,
		DefaultID: 664,
	},
	111: { // minecraft:lapis_ore
		BaseID:    662,
		DefaultID: 662,
	},
	1082: { // minecraft:large_amethyst_bud
		BaseID:    27614,
		DefaultID: 27623,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	625: { // minecraft:large_fern
		BaseID:    15597,
		DefaultID: 15598,
		Properties: []Property{
			{"half", PropertyEnum, []string{"upper", "lower"}},
		},
	},
	38: { // minecraft:lava
		BaseID:    105,
		DefaultID: 105,
		Properties: []Property{
			{"level", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	443: { // minecraft:lava_cauldron
		BaseID:    11611,
		DefaultID: 11611,
	},
	1258: { // minecraft:leaf_litter
		BaseID:    35813,
		DefaultID: 35813,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"segment_amount", PropertyInt, []string{"1", "2", "3", "4"}},
		},
	},
	945: { // minecraft:lectern
		BaseID:    24970,
		DefaultID: 24973,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"has_book", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	306: { // minecraft:lever
		BaseID:    8439,
		DefaultID: 8448,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	583: { // minecraft:light
		BaseID:    14795,
		DefaultID: 14826,
		Properties: []Property{
			{"level", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	629: { // minecraft:light_blue_banner
		BaseID:    15647,
		DefaultID: 15655,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	122: { // minecraft:light_blue_bed
		BaseID:    2078,
		DefaultID: 2081,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1048: { // minecraft:light_blue_candle
		BaseID:    27346,
		DefaultID: 27349,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1065: { // minecraft:light_blue_candle_cake
		BaseID:    27562,
		DefaultID: 27563,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	599: { // minecraft:light_blue_carpet
		BaseID:    15159,
		DefaultID: 15159,
	},
	781: { // minecraft:light_blue_concrete
		BaseID:    17843,
		DefaultID: 17843,
	},
	829: { // minecraft:light_blue_concrete_powder
		BaseID:    19235,
		DefaultID: 19235,
	},
	813: { // minecraft:light_blue_concrete_slab
		BaseID:    19154,
		DefaultID: 19157,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	797: { // minecraft:light_blue_concrete_stairs
		BaseID:    18096,
		DefaultID: 18107,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	765: { // minecraft:light_blue_glazed_terracotta
		BaseID:    17788,
		DefaultID: 17788,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	749: { // minecraft:light_blue_shulker_box
		BaseID:    17698,
		DefaultID: 17702,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	356: { // minecraft:light_blue_stained_glass
		BaseID:    9184,
		DefaultID: 9184,
	},
	560: { // minecraft:light_blue_stained_glass_pane
		BaseID:    13736,
		DefaultID: 13767,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	544: { // minecraft:light_blue_terracotta
		BaseID:    13627,
		DefaultID: 13627,
	},
	645: { // minecraft:light_blue_wall_banner
		BaseID:    15867,
		DefaultID: 15867,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	154: { // minecraft:light_blue_wool
		BaseID:    2412,
		DefaultID: 2412,
	},
	186: { // minecraft:light_blue_wool_slab
		BaseID:    3723,
		DefaultID: 3726,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	170: { // minecraft:light_blue_wool_stairs
		BaseID:    2665,
		DefaultID: 2676,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	634: { // minecraft:light_gray_banner
		BaseID:    15727,
		DefaultID: 15735,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	127: { // minecraft:light_gray_bed
		BaseID:    2158,
		DefaultID: 2161,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1053: { // minecraft:light_gray_candle
		BaseID:    27426,
		DefaultID: 27429,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1070: { // minecraft:light_gray_candle_cake
		BaseID:    27572,
		DefaultID: 27573,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	604: { // minecraft:light_gray_carpet
		BaseID:    15164,
		DefaultID: 15164,
	},
	786: { // minecraft:light_gray_concrete
		BaseID:    17848,
		DefaultID: 17848,
	},
	834: { // minecraft:light_gray_concrete_powder
		BaseID:    19240,
		DefaultID: 19240,
	},
	818: { // minecraft:light_gray_concrete_slab
		BaseID:    19184,
		DefaultID: 19187,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	802: { // minecraft:light_gray_concrete_stairs
		BaseID:    18496,
		DefaultID: 18507,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	770: { // minecraft:light_gray_glazed_terracotta
		BaseID:    17808,
		DefaultID: 17808,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	754: { // minecraft:light_gray_shulker_box
		BaseID:    17728,
		DefaultID: 17732,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	361: { // minecraft:light_gray_stained_glass
		BaseID:    9189,
		DefaultID: 9189,
	},
	565: { // minecraft:light_gray_stained_glass_pane
		BaseID:    13896,
		DefaultID: 13927,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	549: { // minecraft:light_gray_terracotta
		BaseID:    13632,
		DefaultID: 13632,
	},
	650: { // minecraft:light_gray_wall_banner
		BaseID:    15887,
		DefaultID: 15887,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	159: { // minecraft:light_gray_wool
		BaseID:    2417,
		DefaultID: 2417,
	},
	191: { // minecraft:light_gray_wool_slab
		BaseID:    3753,
		DefaultID: 3756,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	175: { // minecraft:light_gray_wool_stairs
		BaseID:    3065,
		DefaultID: 3076,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	528: { // minecraft:light_weighted_pressure_plate
		BaseID:    13411,
		DefaultID: 13411,
		Properties: []Property{
			{"power", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	1238: { // minecraft:lightning_rod
		BaseID:    35450,
		DefaultID: 35469,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	621: { // minecraft:lilac
		BaseID:    15589,
		DefaultID: 15590,
		Properties: []Property{
			{"half", PropertyEnum, []string{"upper", "lower"}},
		},
	},
	214: { // minecraft:lily_of_the_valley
		BaseID:    3827,
		DefaultID: 3827,
	},
	428: { // minecraft:lily_pad
		BaseID:    11067,
		DefaultID: 11067,
	},
	631: { // minecraft:lime_banner
		BaseID:    15679,
		DefaultID: 15687,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	124: { // minecraft:lime_bed
		BaseID:    2110,
		DefaultID: 2113,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1050: { // minecraft:lime_candle
		BaseID:    27378,
		DefaultID: 27381,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1067: { // minecraft:lime_candle_cake
		BaseID:    27566,
		DefaultID: 27567,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	601: { // minecraft:lime_carpet
		BaseID:    15161,
		DefaultID: 15161,
	},
	783: { // minecraft:lime_concrete
		BaseID:    17845,
		DefaultID: 17845,
	},
	831: { // minecraft:lime_concrete_powder
		BaseID:    19237,
		DefaultID: 19237,
	},
	815: { // minecraft:lime_concrete_slab
		BaseID:    19166,
		DefaultID: 19169,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	799: { // minecraft:lime_concrete_stairs
		BaseID:    18256,
		DefaultID: 18267,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	767: { // minecraft:lime_glazed_terracotta
		BaseID:    17796,
		DefaultID: 17796,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	751: { // minecraft:lime_shulker_box
		BaseID:    17710,
		DefaultID: 17714,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	358: { // minecraft:lime_stained_glass
		BaseID:    9186,
		DefaultID: 9186,
	},
	562: { // minecraft:lime_stained_glass_pane
		BaseID:    13800,
		DefaultID: 13831,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	546: { // minecraft:lime_terracotta
		BaseID:    13629,
		DefaultID: 13629,
	},
	647: { // minecraft:lime_wall_banner
		BaseID:    15875,
		DefaultID: 15875,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	156: { // minecraft:lime_wool
		BaseID:    2414,
		DefaultID: 2414,
	},
	188: { // minecraft:lime_wool_slab
		BaseID:    3735,
		DefaultID: 3738,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	172: { // minecraft:lime_wool_stairs
		BaseID:    2825,
		DefaultID: 2836,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1023: { // minecraft:lodestone
		BaseID:    26016,
		DefaultID: 26016,
	},
	938: { // minecraft:loom
		BaseID:    24924,
		DefaultID: 24924,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	628: { // minecraft:magenta_banner
		BaseID:    15631,
		DefaultID: 15639,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	121: { // minecraft:magenta_bed
		BaseID:    2062,
		DefaultID: 2065,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1047: { // minecraft:magenta_candle
		BaseID:    27330,
		DefaultID: 27333,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1064: { // minecraft:magenta_candle_cake
		BaseID:    27560,
		DefaultID: 27561,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	598: { // minecraft:magenta_carpet
		BaseID:    15158,
		DefaultID: 15158,
	},
	780: { // minecraft:magenta_concrete
		BaseID:    17842,
		DefaultID: 17842,
	},
	828: { // minecraft:magenta_concrete_powder
		BaseID:    19234,
		DefaultID: 19234,
	},
	812: { // minecraft:magenta_concrete_slab
		BaseID:    19148,
		DefaultID: 19151,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	796: { // minecraft:magenta_concrete_stairs
		BaseID:    18016,
		DefaultID: 18027,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	764: { // minecraft:magenta_glazed_terracotta
		BaseID:    17784,
		DefaultID: 17784,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	748: { // minecraft:magenta_shulker_box
		BaseID:    17692,
		DefaultID: 17696,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	355: { // minecraft:magenta_stained_glass
		BaseID:    9183,
		DefaultID: 9183,
	},
	559: { // minecraft:magenta_stained_glass_pane
		BaseID:    13704,
		DefaultID: 13735,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	543: { // minecraft:magenta_terracotta
		BaseID:    13626,
		DefaultID: 13626,
	},
	644: { // minecraft:magenta_wall_banner
		BaseID:    15863,
		DefaultID: 15863,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	153: { // minecraft:magenta_wool
		BaseID:    2411,
		DefaultID: 2411,
	},
	185: { // minecraft:magenta_wool_slab
		BaseID:    3717,
		DefaultID: 3720,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	169: { // minecraft:magenta_wool_stairs
		BaseID:    2585,
		DefaultID: 2596,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	739: { // minecraft:magma_block
		BaseID:    17655,
		DefaultID: 17655,
	},
	507: { // minecraft:mangrove_button
		BaseID:    13023,
		DefaultID: 13032,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	718: { // minecraft:mangrove_door
		BaseID:    17244,
		DefaultID: 17255,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	708: { // minecraft:mangrove_fence
		BaseID:    16700,
		DefaultID: 16731,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	698: { // minecraft:mangrove_fence_gate
		BaseID:    16380,
		DefaultID: 16387,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	290: { // minecraft:mangrove_hanging_sign
		BaseID:    8143,
		DefaultID: 8192,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	102: { // minecraft:mangrove_leaves
		BaseID:    491,
		DefaultID: 518,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	59: { // minecraft:mangrove_log
		BaseID:    163,
		DefaultID: 164,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	22: { // minecraft:mangrove_planks
		BaseID:    26,
		DefaultID: 26,
	},
	317: { // minecraft:mangrove_pressure_plate
		BaseID:    8545,
		DefaultID: 8546,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	34: { // minecraft:mangrove_propagule
		BaseID:    46,
		DefaultID: 51,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4"}},
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"stage", PropertyInt, []string{"0", "1"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	61: { // minecraft:mangrove_roots
		BaseID:    169,
		DefaultID: 170,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	230: { // minecraft:mangrove_shelf
		BaseID:    4540,
		DefaultID: 4549,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	262: { // minecraft:mangrove_sign
		BaseID:    7147,
		DefaultID: 7164,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	670: { // minecraft:mangrove_slab
		BaseID:    16050,
		DefaultID: 16053,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	577: { // minecraft:mangrove_stairs
		BaseID:    14472,
		DefaultID: 14483,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	377: { // minecraft:mangrove_trapdoor
		BaseID:    9709,
		DefaultID: 9724,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	301: { // minecraft:mangrove_wall_hanging_sign
		BaseID:    8399,
		DefaultID: 8400,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	277: { // minecraft:mangrove_wall_sign
		BaseID:    7479,
		DefaultID: 7480,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	82: { // minecraft:mangrove_wood
		BaseID:    231,
		DefaultID: 232,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	1083: { // minecraft:medium_amethyst_bud
		BaseID:    27626,
		DefaultID: 27635,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	415: { // minecraft:melon
		BaseID:    10480,
		DefaultID: 10480,
	},
	419: { // minecraft:melon_stem
		BaseID:    10497,
		DefaultID: 10497,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7"}},
		},
	},
	1259: { // minecraft:moss_block
		BaseID:    35829,
		DefaultID: 35829,
	},
	1255: { // minecraft:moss_carpet
		BaseID:    35780,
		DefaultID: 35780,
	},
	236: { // minecraft:mossy_cobblestone
		BaseID:    4924,
		DefaultID: 4924,
	},
	915: { // minecraft:mossy_cobblestone_slab
		BaseID:    20626,
		DefaultID: 20629,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	901: { // minecraft:mossy_cobblestone_stairs
		BaseID:    19802,
		DefaultID: 19813,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	465: { // minecraft:mossy_cobblestone_wall
		BaseID:    12460,
		DefaultID: 12463,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	913: { // minecraft:mossy_stone_brick_slab
		BaseID:    20614,
		DefaultID: 20617,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	899: { // minecraft:mossy_stone_brick_stairs
		BaseID:    19642,
		DefaultID: 19653,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	927: { // minecraft:mossy_stone_brick_wall
		BaseID:    21652,
		DefaultID: 21655,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	381: { // minecraft:mossy_stone_bricks
		BaseID:    9902,
		DefaultID: 9902,
	},
	199: { // minecraft:moving_piston
		BaseID:    3801,
		DefaultID: 3801,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"type", PropertyEnum, []string{"normal", "sticky"}},
		},
	},
	1265: { // minecraft:mud
		BaseID:    35889,
		DefaultID: 35889,
	},
	681: { // minecraft:mud_brick_slab
		BaseID:    16116,
		DefaultID: 16119,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	426: { // minecraft:mud_brick_stairs
		BaseID:    10985,
		DefaultID: 10996,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	930: { // minecraft:mud_brick_wall
		BaseID:    22624,
		DefaultID: 22627,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	385: { // minecraft:mud_bricks
		BaseID:    9906,
		DefaultID: 9906,
	},
	62: { // minecraft:muddy_mangrove_roots
		BaseID:    171,
		DefaultID: 172,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	394: { // minecraft:mushroom_stem
		BaseID:    10041,
		DefaultID: 10041,
		Properties: []Property{
			{"down", PropertyBool, []string{"true", "false"}},
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	427: { // minecraft:mycelium
		BaseID:    11065,
		DefaultID: 11066,
		Properties: []Property{
			{"snowy", PropertyBool, []string{"true", "false"}},
		},
	},
	436: { // minecraft:nether_brick_fence
		BaseID:    11482,
		DefaultID: 11513,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	682: { // minecraft:nether_brick_slab
		BaseID:    16122,
		DefaultID: 16125,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	437: { // minecraft:nether_brick_stairs
		BaseID:    11514,
		DefaultID: 11525,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	931: { // minecraft:nether_brick_wall
		BaseID:    22948,
		DefaultID: 22951,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	435: { // minecraft:nether_bricks
		BaseID:    11481,
		DefaultID: 11481,
	},
	50: { // minecraft:nether_gold_ore
		BaseID:    138,
		DefaultID: 138,
	},
	348: { // minecraft:nether_portal
		BaseID:    9100,
		DefaultID: 9100,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "z"}},
		},
	},
	533: { // minecraft:nether_quartz_ore
		BaseID:    13492,
		DefaultID: 13492,
	},
	970: { // minecraft:nether_sprouts
		BaseID:    25147,
		DefaultID: 25147,
	},
	438: { // minecraft:nether_wart
		BaseID:    11594,
		DefaultID: 11594,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3"}},
		},
	},
	740: { // minecraft:nether_wart_block
		BaseID:    17656,
		DefaultID: 17656,
	},
	1015: { // minecraft:netherite_block
		BaseID:    26004,
		DefaultID: 26004,
	},
	338: { // minecraft:netherrack
		BaseID:    9080,
		DefaultID: 9080,
	},
	118: { // minecraft:note_block
		BaseID:    680,
		DefaultID: 681,
		Properties: []Property{
			{"instrument", PropertyEnum, []string{"harp", "basedrum", "snare", "hat", "bass", "flute", "bell", "guitar", "chime", "xylophone", "iron_xylophone", "cow_bell", "didgeridoo", "bit", "banjo", "pling", "trumpet", "trumpet_exposed", "trumpet_oxidized", "trumpet_weathered", "zombie", "skeleton", "creeper", "dragon", "wither_skeleton", "piglin", "custom_head"}},
			{"note", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	499: { // minecraft:oak_button
		BaseID:    12831,
		DefaultID: 12840,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	265: { // minecraft:oak_door
		BaseID:    7243,
		DefaultID: 7254,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	337: { // minecraft:oak_fence
		BaseID:    9048,
		DefaultID: 9079,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	423: { // minecraft:oak_fence_gate
		BaseID:    10793,
		DefaultID: 10800,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	280: { // minecraft:oak_hanging_sign
		BaseID:    7503,
		DefaultID: 7552,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	94: { // minecraft:oak_leaves
		BaseID:    267,
		DefaultID: 294,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	51: { // minecraft:oak_log
		BaseID:    139,
		DefaultID: 140,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	13: { // minecraft:oak_planks
		BaseID:    15,
		DefaultID: 15,
	},
	309: { // minecraft:oak_pressure_plate
		BaseID:    8529,
		DefaultID: 8530,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	26: { // minecraft:oak_sapling
		BaseID:    30,
		DefaultID: 30,
		Properties: []Property{
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	231: { // minecraft:oak_shelf
		BaseID:    4604,
		DefaultID: 4613,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	254: { // minecraft:oak_sign
		BaseID:    6891,
		DefaultID: 6908,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	662: { // minecraft:oak_slab
		BaseID:    16002,
		DefaultID: 16005,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	244: { // minecraft:oak_stairs
		BaseID:    5463,
		DefaultID: 5474,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	369: { // minecraft:oak_trapdoor
		BaseID:    9197,
		DefaultID: 9212,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	293: { // minecraft:oak_wall_hanging_sign
		BaseID:    8335,
		DefaultID: 8336,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	269: { // minecraft:oak_wall_sign
		BaseID:    7415,
		DefaultID: 7416,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	75: { // minecraft:oak_wood
		BaseID:    210,
		DefaultID: 211,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	744: { // minecraft:observer
		BaseID:    17662,
		DefaultID: 17667,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	237: { // minecraft:obsidian
		BaseID:    4925,
		DefaultID: 4925,
	},
	1293: { // minecraft:ochre_froglight
		BaseID:    37549,
		DefaultID: 37550,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	1306: { // minecraft:open_eyeblossom
		BaseID:    37835,
		DefaultID: 37835,
	},
	627: { // minecraft:orange_banner
		BaseID:    15615,
		DefaultID: 15623,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	120: { // minecraft:orange_bed
		BaseID:    2046,
		DefaultID: 2049,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1046: { // minecraft:orange_candle
		BaseID:    27314,
		DefaultID: 27317,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1063: { // minecraft:orange_candle_cake
		BaseID:    27558,
		DefaultID: 27559,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	597: { // minecraft:orange_carpet
		BaseID:    15157,
		DefaultID: 15157,
	},
	779: { // minecraft:orange_concrete
		BaseID:    17841,
		DefaultID: 17841,
	},
	827: { // minecraft:orange_concrete_powder
		BaseID:    19233,
		DefaultID: 19233,
	},
	811: { // minecraft:orange_concrete_slab
		BaseID:    19142,
		DefaultID: 19145,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	795: { // minecraft:orange_concrete_stairs
		BaseID:    17936,
		DefaultID: 17947,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	763: { // minecraft:orange_glazed_terracotta
		BaseID:    17780,
		DefaultID: 17780,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	104: { // minecraft:orange_poplar_leaves
		BaseID:    547,
		DefaultID: 574,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	747: { // minecraft:orange_shulker_box
		BaseID:    17686,
		DefaultID: 17690,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	354: { // minecraft:orange_stained_glass
		BaseID:    9182,
		DefaultID: 9182,
	},
	558: { // minecraft:orange_stained_glass_pane
		BaseID:    13672,
		DefaultID: 13703,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	542: { // minecraft:orange_terracotta
		BaseID:    13625,
		DefaultID: 13625,
	},
	208: { // minecraft:orange_tulip
		BaseID:    3821,
		DefaultID: 3821,
	},
	643: { // minecraft:orange_wall_banner
		BaseID:    15859,
		DefaultID: 15859,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	152: { // minecraft:orange_wool
		BaseID:    2410,
		DefaultID: 2410,
	},
	184: { // minecraft:orange_wool_slab
		BaseID:    3711,
		DefaultID: 3714,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	168: { // minecraft:orange_wool_stairs
		BaseID:    2505,
		DefaultID: 2516,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	211: { // minecraft:oxeye_daisy
		BaseID:    3824,
		DefaultID: 3824,
	},
	1169: { // minecraft:oxidized_chiseled_copper
		BaseID:    33237,
		DefaultID: 33237,
	},
	1151: { // minecraft:oxidized_copper
		BaseID:    33219,
		DefaultID: 33219,
	},
	399: { // minecraft:oxidized_copper_bars
		BaseID:    10233,
		DefaultID: 10264,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1217: { // minecraft:oxidized_copper_bulb
		BaseID:    34982,
		DefaultID: 34985,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	408: { // minecraft:oxidized_copper_chain
		BaseID:    10417,
		DefaultID: 10420,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1225: { // minecraft:oxidized_copper_chest
		BaseID:    35074,
		DefaultID: 35075,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1193: { // minecraft:oxidized_copper_door
		BaseID:    34122,
		DefaultID: 34133,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1233: { // minecraft:oxidized_copper_golem_statue
		BaseID:    35290,
		DefaultID: 35291,
		Properties: []Property{
			{"copper_golem_pose", PropertyEnum, []string{"standing", "sitting", "running", "star"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1209: { // minecraft:oxidized_copper_grate
		BaseID:    34960,
		DefaultID: 34961,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	954: { // minecraft:oxidized_copper_lantern
		BaseID:    25043,
		DefaultID: 25046,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1201: { // minecraft:oxidized_copper_trapdoor
		BaseID:    34634,
		DefaultID: 34649,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1161: { // minecraft:oxidized_cut_copper
		BaseID:    33229,
		DefaultID: 33229,
	},
	1185: { // minecraft:oxidized_cut_copper_slab
		BaseID:    33900,
		DefaultID: 33903,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1177: { // minecraft:oxidized_cut_copper_stairs
		BaseID:    33482,
		DefaultID: 33493,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1241: { // minecraft:oxidized_lightning_rod
		BaseID:    35522,
		DefaultID: 35541,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	614: { // minecraft:packed_ice
		BaseID:    15174,
		DefaultID: 15174,
	},
	616: { // minecraft:packed_ice_brick_slab
		BaseID:    15176,
		DefaultID: 15179,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	617: { // minecraft:packed_ice_brick_stairs
		BaseID:    15182,
		DefaultID: 15193,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	618: { // minecraft:packed_ice_brick_wall
		BaseID:    15262,
		DefaultID: 15265,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	615: { // minecraft:packed_ice_bricks
		BaseID:    15175,
		DefaultID: 15175,
	},
	384: { // minecraft:packed_mud
		BaseID:    9905,
		DefaultID: 9905,
	},
	1305: { // minecraft:pale_hanging_moss
		BaseID:    37833,
		DefaultID: 37833,
		Properties: []Property{
			{"tip", PropertyBool, []string{"true", "false"}},
		},
	},
	1303: { // minecraft:pale_moss_block
		BaseID:    37670,
		DefaultID: 37670,
	},
	1304: { // minecraft:pale_moss_carpet
		BaseID:    37671,
		DefaultID: 37671,
		Properties: []Property{
			{"bottom", PropertyBool, []string{"true", "false"}},
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	506: { // minecraft:pale_oak_button
		BaseID:    12999,
		DefaultID: 13008,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	717: { // minecraft:pale_oak_door
		BaseID:    17180,
		DefaultID: 17191,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	707: { // minecraft:pale_oak_fence
		BaseID:    16668,
		DefaultID: 16699,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	697: { // minecraft:pale_oak_fence_gate
		BaseID:    16348,
		DefaultID: 16355,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	287: { // minecraft:pale_oak_hanging_sign
		BaseID:    7951,
		DefaultID: 8000,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	101: { // minecraft:pale_oak_leaves
		BaseID:    463,
		DefaultID: 490,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	58: { // minecraft:pale_oak_log
		BaseID:    160,
		DefaultID: 161,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	21: { // minecraft:pale_oak_planks
		BaseID:    25,
		DefaultID: 25,
	},
	316: { // minecraft:pale_oak_pressure_plate
		BaseID:    8543,
		DefaultID: 8544,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	33: { // minecraft:pale_oak_sapling
		BaseID:    44,
		DefaultID: 44,
		Properties: []Property{
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	232: { // minecraft:pale_oak_shelf
		BaseID:    4668,
		DefaultID: 4677,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	261: { // minecraft:pale_oak_sign
		BaseID:    7115,
		DefaultID: 7132,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	669: { // minecraft:pale_oak_slab
		BaseID:    16044,
		DefaultID: 16047,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	576: { // minecraft:pale_oak_stairs
		BaseID:    14392,
		DefaultID: 14403,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	376: { // minecraft:pale_oak_trapdoor
		BaseID:    9645,
		DefaultID: 9660,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	300: { // minecraft:pale_oak_wall_hanging_sign
		BaseID:    8391,
		DefaultID: 8392,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	276: { // minecraft:pale_oak_wall_sign
		BaseID:    7471,
		DefaultID: 7472,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	20: { // minecraft:pale_oak_wood
		BaseID:    22,
		DefaultID: 23,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	1295: { // minecraft:pearlescent_froglight
		BaseID:    37555,
		DefaultID: 37556,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	623: { // minecraft:peony
		BaseID:    15593,
		DefaultID: 15594,
		Properties: []Property{
			{"half", PropertyEnum, []string{"upper", "lower"}},
		},
	},
	677: { // minecraft:petrified_oak_slab
		BaseID:    16092,
		DefaultID: 16095,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	522: { // minecraft:piglin_head
		BaseID:    13335,
		DefaultID: 13351,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	523: { // minecraft:piglin_wall_head
		BaseID:    13367,
		DefaultID: 13368,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	632: { // minecraft:pink_banner
		BaseID:    15695,
		DefaultID: 15703,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	125: { // minecraft:pink_bed
		BaseID:    2126,
		DefaultID: 2129,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1051: { // minecraft:pink_candle
		BaseID:    27394,
		DefaultID: 27397,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1068: { // minecraft:pink_candle_cake
		BaseID:    27568,
		DefaultID: 27569,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	602: { // minecraft:pink_carpet
		BaseID:    15162,
		DefaultID: 15162,
	},
	784: { // minecraft:pink_concrete
		BaseID:    17846,
		DefaultID: 17846,
	},
	832: { // minecraft:pink_concrete_powder
		BaseID:    19238,
		DefaultID: 19238,
	},
	816: { // minecraft:pink_concrete_slab
		BaseID:    19172,
		DefaultID: 19175,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	800: { // minecraft:pink_concrete_stairs
		BaseID:    18336,
		DefaultID: 18347,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	768: { // minecraft:pink_glazed_terracotta
		BaseID:    17800,
		DefaultID: 17800,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	1256: { // minecraft:pink_petals
		BaseID:    35781,
		DefaultID: 35781,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"flower_amount", PropertyInt, []string{"1", "2", "3", "4"}},
		},
	},
	752: { // minecraft:pink_shulker_box
		BaseID:    17716,
		DefaultID: 17720,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	359: { // minecraft:pink_stained_glass
		BaseID:    9187,
		DefaultID: 9187,
	},
	563: { // minecraft:pink_stained_glass_pane
		BaseID:    13832,
		DefaultID: 13863,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	547: { // minecraft:pink_terracotta
		BaseID:    13630,
		DefaultID: 13630,
	},
	210: { // minecraft:pink_tulip
		BaseID:    3823,
		DefaultID: 3823,
	},
	648: { // minecraft:pink_wall_banner
		BaseID:    15879,
		DefaultID: 15879,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	157: { // minecraft:pink_wool
		BaseID:    2415,
		DefaultID: 2415,
	},
	189: { // minecraft:pink_wool_slab
		BaseID:    3741,
		DefaultID: 3744,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	173: { // minecraft:pink_wool_stairs
		BaseID:    2905,
		DefaultID: 2916,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	149: { // minecraft:piston
		BaseID:    2373,
		DefaultID: 2379,
		Properties: []Property{
			{"extended", PropertyBool, []string{"true", "false"}},
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	150: { // minecraft:piston_head
		BaseID:    2385,
		DefaultID: 2387,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"short", PropertyBool, []string{"true", "false"}},
			{"type", PropertyEnum, []string{"normal", "sticky"}},
		},
	},
	730: { // minecraft:pitcher_crop
		BaseID:    17605,
		DefaultID: 17606,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
		},
	},
	731: { // minecraft:pitcher_plant
		BaseID:    17615,
		DefaultID: 17616,
		Properties: []Property{
			{"half", PropertyEnum, []string{"upper", "lower"}},
		},
	},
	516: { // minecraft:player_head
		BaseID:    13215,
		DefaultID: 13231,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	517: { // minecraft:player_wall_head
		BaseID:    13247,
		DefaultID: 13248,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	11: { // minecraft:podzol
		BaseID:    12,
		DefaultID: 13,
		Properties: []Property{
			{"snowy", PropertyBool, []string{"true", "false"}},
		},
	},
	1248: { // minecraft:pointed_dripstone
		BaseID:    35683,
		DefaultID: 35688,
		Properties: []Property{
			{"thickness", PropertyEnum, []string{"tip_merge", "tip", "frustum", "middle", "base"}},
			{"vertical_direction", PropertyEnum, []string{"up", "down"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	7: { // minecraft:polished_andesite
		BaseID:    7,
		DefaultID: 7,
	},
	922: { // minecraft:polished_andesite_slab
		BaseID:    20668,
		DefaultID: 20671,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	909: { // minecraft:polished_andesite_stairs
		BaseID:    20442,
		DefaultID: 20453,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	342: { // minecraft:polished_basalt
		BaseID:    9086,
		DefaultID: 9087,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	1028: { // minecraft:polished_blackstone
		BaseID:    26428,
		DefaultID: 26428,
	},
	1032: { // minecraft:polished_blackstone_brick_slab
		BaseID:    26432,
		DefaultID: 26435,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1033: { // minecraft:polished_blackstone_brick_stairs
		BaseID:    26438,
		DefaultID: 26449,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1034: { // minecraft:polished_blackstone_brick_wall
		BaseID:    26518,
		DefaultID: 26521,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1029: { // minecraft:polished_blackstone_bricks
		BaseID:    26429,
		DefaultID: 26429,
	},
	1039: { // minecraft:polished_blackstone_button
		BaseID:    26931,
		DefaultID: 26940,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1038: { // minecraft:polished_blackstone_pressure_plate
		BaseID:    26929,
		DefaultID: 26930,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1037: { // minecraft:polished_blackstone_slab
		BaseID:    26923,
		DefaultID: 26926,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1036: { // minecraft:polished_blackstone_stairs
		BaseID:    26843,
		DefaultID: 26854,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1040: { // minecraft:polished_blackstone_wall
		BaseID:    26955,
		DefaultID: 26958,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1131: { // minecraft:polished_calcite
		BaseID:    31772,
		DefaultID: 31772,
	},
	1136: { // minecraft:polished_calcite_brick_slab
		BaseID:    32184,
		DefaultID: 32187,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1137: { // minecraft:polished_calcite_brick_stairs
		BaseID:    32190,
		DefaultID: 32201,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1138: { // minecraft:polished_calcite_brick_wall
		BaseID:    32270,
		DefaultID: 32273,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1135: { // minecraft:polished_calcite_bricks
		BaseID:    32183,
		DefaultID: 32183,
	},
	1132: { // minecraft:polished_calcite_slab
		BaseID:    31773,
		DefaultID: 31776,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1133: { // minecraft:polished_calcite_stairs
		BaseID:    31779,
		DefaultID: 31790,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1134: { // minecraft:polished_calcite_wall
		BaseID:    31859,
		DefaultID: 31862,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1117: { // minecraft:polished_cinnabar
		BaseID:    30535,
		DefaultID: 30535,
	},
	1118: { // minecraft:polished_cinnabar_slab
		BaseID:    30536,
		DefaultID: 30539,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1119: { // minecraft:polished_cinnabar_stairs
		BaseID:    30542,
		DefaultID: 30553,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1120: { // minecraft:polished_cinnabar_wall
		BaseID:    30622,
		DefaultID: 30625,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1271: { // minecraft:polished_deepslate
		BaseID:    36304,
		DefaultID: 36304,
	},
	1273: { // minecraft:polished_deepslate_slab
		BaseID:    36385,
		DefaultID: 36388,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1272: { // minecraft:polished_deepslate_stairs
		BaseID:    36305,
		DefaultID: 36316,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1274: { // minecraft:polished_deepslate_wall
		BaseID:    36391,
		DefaultID: 36394,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	5: { // minecraft:polished_diorite
		BaseID:    5,
		DefaultID: 5,
	},
	914: { // minecraft:polished_diorite_slab
		BaseID:    20620,
		DefaultID: 20623,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	900: { // minecraft:polished_diorite_stairs
		BaseID:    19722,
		DefaultID: 19733,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	3: { // minecraft:polished_granite
		BaseID:    3,
		DefaultID: 3,
	},
	911: { // minecraft:polished_granite_slab
		BaseID:    20602,
		DefaultID: 20605,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	897: { // minecraft:polished_granite_stairs
		BaseID:    19482,
		DefaultID: 19493,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1104: { // minecraft:polished_sulfur
		BaseID:    29301,
		DefaultID: 29301,
	},
	1105: { // minecraft:polished_sulfur_slab
		BaseID:    29302,
		DefaultID: 29305,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1106: { // minecraft:polished_sulfur_stairs
		BaseID:    29308,
		DefaultID: 29319,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1107: { // minecraft:polished_sulfur_wall
		BaseID:    29388,
		DefaultID: 29391,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1089: { // minecraft:polished_tuff
		BaseID:    28061,
		DefaultID: 28061,
	},
	1090: { // minecraft:polished_tuff_slab
		BaseID:    28062,
		DefaultID: 28065,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1091: { // minecraft:polished_tuff_stairs
		BaseID:    28068,
		DefaultID: 28079,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1092: { // minecraft:polished_tuff_wall
		BaseID:    28148,
		DefaultID: 28151,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	508: { // minecraft:poplar_button
		BaseID:    13047,
		DefaultID: 13056,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	719: { // minecraft:poplar_door
		BaseID:    17308,
		DefaultID: 17319,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	709: { // minecraft:poplar_fence
		BaseID:    16732,
		DefaultID: 16763,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	699: { // minecraft:poplar_fence_gate
		BaseID:    16412,
		DefaultID: 16419,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	291: { // minecraft:poplar_hanging_sign
		BaseID:    8207,
		DefaultID: 8256,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	60: { // minecraft:poplar_log
		BaseID:    166,
		DefaultID: 167,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	23: { // minecraft:poplar_planks
		BaseID:    27,
		DefaultID: 27,
	},
	318: { // minecraft:poplar_pressure_plate
		BaseID:    8547,
		DefaultID: 8548,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	35: { // minecraft:poplar_sapling
		BaseID:    86,
		DefaultID: 86,
		Properties: []Property{
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	233: { // minecraft:poplar_shelf
		BaseID:    4732,
		DefaultID: 4741,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	263: { // minecraft:poplar_sign
		BaseID:    7179,
		DefaultID: 7196,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	671: { // minecraft:poplar_slab
		BaseID:    16056,
		DefaultID: 16059,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	578: { // minecraft:poplar_stairs
		BaseID:    14552,
		DefaultID: 14563,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	378: { // minecraft:poplar_trapdoor
		BaseID:    9773,
		DefaultID: 9788,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	302: { // minecraft:poplar_wall_hanging_sign
		BaseID:    8407,
		DefaultID: 8408,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	278: { // minecraft:poplar_wall_sign
		BaseID:    7487,
		DefaultID: 7488,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	83: { // minecraft:poplar_wood
		BaseID:    234,
		DefaultID: 235,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	203: { // minecraft:poppy
		BaseID:    3816,
		DefaultID: 3816,
	},
	498: { // minecraft:potatoes
		BaseID:    12823,
		DefaultID: 12823,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7"}},
		},
	},
	1100: { // minecraft:potent_sulfur
		BaseID:    28886,
		DefaultID: 28886,
		Properties: []Property{
			{"potent_sulfur_state", PropertyEnum, []string{"dry", "wet", "dormant", "erupting", "continuous"}},
		},
	},
	472: { // minecraft:potted_acacia_sapling
		BaseID:    12790,
		DefaultID: 12790,
	},
	483: { // minecraft:potted_allium
		BaseID:    12801,
		DefaultID: 12801,
	},
	1291: { // minecraft:potted_azalea_bush
		BaseID:    37547,
		DefaultID: 37547,
	},
	484: { // minecraft:potted_azure_bluet
		BaseID:    12802,
		DefaultID: 12802,
	},
	893: { // minecraft:potted_bamboo
		BaseID:    19477,
		DefaultID: 19477,
	},
	470: { // minecraft:potted_birch_sapling
		BaseID:    12788,
		DefaultID: 12788,
	},
	482: { // minecraft:potted_blue_orchid
		BaseID:    12800,
		DefaultID: 12800,
	},
	494: { // minecraft:potted_brown_mushroom
		BaseID:    12812,
		DefaultID: 12812,
	},
	496: { // minecraft:potted_cactus
		BaseID:    12814,
		DefaultID: 12814,
	},
	473: { // minecraft:potted_cherry_sapling
		BaseID:    12791,
		DefaultID: 12791,
	},
	1309: { // minecraft:potted_closed_eyeblossom
		BaseID:    37838,
		DefaultID: 37838,
	},
	490: { // minecraft:potted_cornflower
		BaseID:    12808,
		DefaultID: 12808,
	},
	1019: { // minecraft:potted_crimson_fungus
		BaseID:    26012,
		DefaultID: 26012,
	},
	1021: { // minecraft:potted_crimson_roots
		BaseID:    26014,
		DefaultID: 26014,
	},
	479: { // minecraft:potted_dandelion
		BaseID:    12797,
		DefaultID: 12797,
	},
	474: { // minecraft:potted_dark_oak_sapling
		BaseID:    12792,
		DefaultID: 12792,
	},
	495: { // minecraft:potted_dead_bush
		BaseID:    12813,
		DefaultID: 12813,
	},
	478: { // minecraft:potted_fern
		BaseID:    12796,
		DefaultID: 12796,
	},
	1292: { // minecraft:potted_flowering_azalea_bush
		BaseID:    37548,
		DefaultID: 37548,
	},
	480: { // minecraft:potted_golden_dandelion
		BaseID:    12798,
		DefaultID: 12798,
	},
	471: { // minecraft:potted_jungle_sapling
		BaseID:    12789,
		DefaultID: 12789,
	},
	491: { // minecraft:potted_lily_of_the_valley
		BaseID:    12809,
		DefaultID: 12809,
	},
	477: { // minecraft:potted_mangrove_propagule
		BaseID:    12795,
		DefaultID: 12795,
	},
	468: { // minecraft:potted_oak_sapling
		BaseID:    12786,
		DefaultID: 12786,
	},
	1308: { // minecraft:potted_open_eyeblossom
		BaseID:    37837,
		DefaultID: 37837,
	},
	486: { // minecraft:potted_orange_tulip
		BaseID:    12804,
		DefaultID: 12804,
	},
	489: { // minecraft:potted_oxeye_daisy
		BaseID:    12807,
		DefaultID: 12807,
	},
	475: { // minecraft:potted_pale_oak_sapling
		BaseID:    12793,
		DefaultID: 12793,
	},
	488: { // minecraft:potted_pink_tulip
		BaseID:    12806,
		DefaultID: 12806,
	},
	476: { // minecraft:potted_poplar_sapling
		BaseID:    12794,
		DefaultID: 12794,
	},
	481: { // minecraft:potted_poppy
		BaseID:    12799,
		DefaultID: 12799,
	},
	493: { // minecraft:potted_red_mushroom
		BaseID:    12811,
		DefaultID: 12811,
	},
	485: { // minecraft:potted_red_tulip
		BaseID:    12803,
		DefaultID: 12803,
	},
	469: { // minecraft:potted_spruce_sapling
		BaseID:    12787,
		DefaultID: 12787,
	},
	467: { // minecraft:potted_torchflower
		BaseID:    12785,
		DefaultID: 12785,
	},
	1020: { // minecraft:potted_warped_fungus
		BaseID:    26013,
		DefaultID: 26013,
	},
	1022: { // minecraft:potted_warped_roots
		BaseID:    26015,
		DefaultID: 26015,
	},
	487: { // minecraft:potted_white_tulip
		BaseID:    12805,
		DefaultID: 12805,
	},
	492: { // minecraft:potted_wither_rose
		BaseID:    12810,
		DefaultID: 12810,
	},
	1140: { // minecraft:powder_snow
		BaseID:    32595,
		DefaultID: 32595,
	},
	444: { // minecraft:powder_snow_cauldron
		BaseID:    11612,
		DefaultID: 11612,
		Properties: []Property{
			{"level", PropertyInt, []string{"1", "2", "3"}},
		},
	},
	136: { // minecraft:powered_rail
		BaseID:    2302,
		DefaultID: 2315,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"shape", PropertyEnum, []string{"north_south", "east_west", "ascending_east", "ascending_west", "ascending_north", "ascending_south"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	585: { // minecraft:prismarine
		BaseID:    14891,
		DefaultID: 14891,
	},
	592: { // minecraft:prismarine_brick_slab
		BaseID:    15140,
		DefaultID: 15143,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	589: { // minecraft:prismarine_brick_stairs
		BaseID:    14974,
		DefaultID: 14985,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	586: { // minecraft:prismarine_bricks
		BaseID:    14892,
		DefaultID: 14892,
	},
	591: { // minecraft:prismarine_slab
		BaseID:    15134,
		DefaultID: 15137,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	588: { // minecraft:prismarine_stairs
		BaseID:    14894,
		DefaultID: 14905,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	925: { // minecraft:prismarine_wall
		BaseID:    21004,
		DefaultID: 21007,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	414: { // minecraft:pumpkin
		BaseID:    10479,
		DefaultID: 10479,
	},
	418: { // minecraft:pumpkin_stem
		BaseID:    10489,
		DefaultID: 10489,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7"}},
		},
	},
	636: { // minecraft:purple_banner
		BaseID:    15759,
		DefaultID: 15767,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	129: { // minecraft:purple_bed
		BaseID:    2190,
		DefaultID: 2193,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1055: { // minecraft:purple_candle
		BaseID:    27458,
		DefaultID: 27461,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1072: { // minecraft:purple_candle_cake
		BaseID:    27576,
		DefaultID: 27577,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	606: { // minecraft:purple_carpet
		BaseID:    15166,
		DefaultID: 15166,
	},
	788: { // minecraft:purple_concrete
		BaseID:    17850,
		DefaultID: 17850,
	},
	836: { // minecraft:purple_concrete_powder
		BaseID:    19242,
		DefaultID: 19242,
	},
	820: { // minecraft:purple_concrete_slab
		BaseID:    19196,
		DefaultID: 19199,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	804: { // minecraft:purple_concrete_stairs
		BaseID:    18656,
		DefaultID: 18667,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	772: { // minecraft:purple_glazed_terracotta
		BaseID:    17816,
		DefaultID: 17816,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	756: { // minecraft:purple_shulker_box
		BaseID:    17740,
		DefaultID: 17744,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	363: { // minecraft:purple_stained_glass
		BaseID:    9191,
		DefaultID: 9191,
	},
	567: { // minecraft:purple_stained_glass_pane
		BaseID:    13960,
		DefaultID: 13991,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	551: { // minecraft:purple_terracotta
		BaseID:    13634,
		DefaultID: 13634,
	},
	652: { // minecraft:purple_wall_banner
		BaseID:    15895,
		DefaultID: 15895,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	161: { // minecraft:purple_wool
		BaseID:    2419,
		DefaultID: 2419,
	},
	193: { // minecraft:purple_wool_slab
		BaseID:    3765,
		DefaultID: 3768,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	177: { // minecraft:purple_wool_stairs
		BaseID:    3225,
		DefaultID: 3236,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	724: { // minecraft:purpur_block
		BaseID:    17512,
		DefaultID: 17512,
	},
	726: { // minecraft:purpur_pillar
		BaseID:    17519,
		DefaultID: 17520,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	725: { // minecraft:purpur_slab
		BaseID:    17513,
		DefaultID: 17516,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	727: { // minecraft:purpur_stairs
		BaseID:    17522,
		DefaultID: 17533,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	535: { // minecraft:quartz_block
		BaseID:    13503,
		DefaultID: 13503,
	},
	1043: { // minecraft:quartz_bricks
		BaseID:    27281,
		DefaultID: 27281,
	},
	537: { // minecraft:quartz_pillar
		BaseID:    13505,
		DefaultID: 13506,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	683: { // minecraft:quartz_slab
		BaseID:    16128,
		DefaultID: 16131,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	538: { // minecraft:quartz_stairs
		BaseID:    13508,
		DefaultID: 13519,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	267: { // minecraft:rail
		BaseID:    7315,
		DefaultID: 7316,
		Properties: []Property{
			{"shape", PropertyEnum, []string{"north_south", "east_west", "ascending_east", "ascending_west", "ascending_north", "ascending_south", "south_east", "south_west", "north_west", "north_east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1289: { // minecraft:raw_copper_block
		BaseID:    37545,
		DefaultID: 37545,
	},
	1290: { // minecraft:raw_gold_block
		BaseID:    37546,
		DefaultID: 37546,
	},
	1288: { // minecraft:raw_iron_block
		BaseID:    37544,
		DefaultID: 37544,
	},
	640: { // minecraft:red_banner
		BaseID:    15823,
		DefaultID: 15831,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	133: { // minecraft:red_bed
		BaseID:    2254,
		DefaultID: 2257,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1059: { // minecraft:red_candle
		BaseID:    27522,
		DefaultID: 27525,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1076: { // minecraft:red_candle_cake
		BaseID:    27584,
		DefaultID: 27585,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	610: { // minecraft:red_carpet
		BaseID:    15170,
		DefaultID: 15170,
	},
	792: { // minecraft:red_concrete
		BaseID:    17854,
		DefaultID: 17854,
	},
	840: { // minecraft:red_concrete_powder
		BaseID:    19246,
		DefaultID: 19246,
	},
	824: { // minecraft:red_concrete_slab
		BaseID:    19220,
		DefaultID: 19223,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	808: { // minecraft:red_concrete_stairs
		BaseID:    18976,
		DefaultID: 18987,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	776: { // minecraft:red_glazed_terracotta
		BaseID:    17832,
		DefaultID: 17832,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	216: { // minecraft:red_mushroom
		BaseID:    3829,
		DefaultID: 3829,
	},
	393: { // minecraft:red_mushroom_block
		BaseID:    9977,
		DefaultID: 9977,
		Properties: []Property{
			{"down", PropertyBool, []string{"true", "false"}},
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	921: { // minecraft:red_nether_brick_slab
		BaseID:    20662,
		DefaultID: 20665,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	908: { // minecraft:red_nether_brick_stairs
		BaseID:    20362,
		DefaultID: 20373,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	933: { // minecraft:red_nether_brick_wall
		BaseID:    23596,
		DefaultID: 23599,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	741: { // minecraft:red_nether_bricks
		BaseID:    17657,
		DefaultID: 17657,
	},
	103: { // minecraft:red_poplar_leaves
		BaseID:    519,
		DefaultID: 546,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	41: { // minecraft:red_sand
		BaseID:    126,
		DefaultID: 126,
	},
	658: { // minecraft:red_sandstone
		BaseID:    15919,
		DefaultID: 15919,
	},
	684: { // minecraft:red_sandstone_slab
		BaseID:    16134,
		DefaultID: 16137,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	661: { // minecraft:red_sandstone_stairs
		BaseID:    15922,
		DefaultID: 15933,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	926: { // minecraft:red_sandstone_wall
		BaseID:    21328,
		DefaultID: 21331,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	144: { // minecraft:red_shrub
		BaseID:    2367,
		DefaultID: 2367,
	},
	760: { // minecraft:red_shulker_box
		BaseID:    17764,
		DefaultID: 17768,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	367: { // minecraft:red_stained_glass
		BaseID:    9195,
		DefaultID: 9195,
	},
	571: { // minecraft:red_stained_glass_pane
		BaseID:    14088,
		DefaultID: 14119,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	555: { // minecraft:red_terracotta
		BaseID:    13638,
		DefaultID: 13638,
	},
	207: { // minecraft:red_tulip
		BaseID:    3820,
		DefaultID: 3820,
	},
	656: { // minecraft:red_wall_banner
		BaseID:    15911,
		DefaultID: 15911,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	165: { // minecraft:red_wool
		BaseID:    2423,
		DefaultID: 2423,
	},
	197: { // minecraft:red_wool_slab
		BaseID:    3789,
		DefaultID: 3792,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	181: { // minecraft:red_wool_stairs
		BaseID:    3545,
		DefaultID: 3556,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	532: { // minecraft:redstone_block
		BaseID:    13491,
		DefaultID: 13491,
	},
	449: { // minecraft:redstone_lamp
		BaseID:    11626,
		DefaultID: 11627,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	320: { // minecraft:redstone_ore
		BaseID:    8551,
		DefaultID: 8552,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	322: { // minecraft:redstone_torch
		BaseID:    8555,
		DefaultID: 8555,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	323: { // minecraft:redstone_wall_torch
		BaseID:    8557,
		DefaultID: 8557,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	246: { // minecraft:redstone_wire
		BaseID:    5567,
		DefaultID: 6727,
		Properties: []Property{
			{"east", PropertyEnum, []string{"up", "side", "none"}},
			{"north", PropertyEnum, []string{"up", "side", "none"}},
			{"power", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"south", PropertyEnum, []string{"up", "side", "none"}},
			{"west", PropertyEnum, []string{"up", "side", "none"}},
		},
	},
	1297: { // minecraft:reinforced_deepslate
		BaseID:    37559,
		DefaultID: 37559,
	},
	352: { // minecraft:repeater
		BaseID:    9117,
		DefaultID: 9120,
		Properties: []Property{
			{"delay", PropertyInt, []string{"1", "2", "3", "4"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"locked", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	735: { // minecraft:repeating_command_block
		BaseID:    17623,
		DefaultID: 17629,
		Properties: []Property{
			{"conditional", PropertyBool, []string{"true", "false"}},
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	429: { // minecraft:resin_block
		BaseID:    11068,
		DefaultID: 11068,
	},
	432: { // minecraft:resin_brick_slab
		BaseID:    11150,
		DefaultID: 11153,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	431: { // minecraft:resin_brick_stairs
		BaseID:    11070,
		DefaultID: 11081,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	433: { // minecraft:resin_brick_wall
		BaseID:    11156,
		DefaultID: 11159,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	430: { // minecraft:resin_bricks
		BaseID:    11069,
		DefaultID: 11069,
	},
	422: { // minecraft:resin_clump
		BaseID:    10665,
		DefaultID: 10792,
		Properties: []Property{
			{"down", PropertyBool, []string{"true", "false"}},
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1018: { // minecraft:respawn_anchor
		BaseID:    26007,
		DefaultID: 26007,
		Properties: []Property{
			{"charges", PropertyInt, []string{"0", "1", "2", "3", "4"}},
		},
	},
	1264: { // minecraft:rooted_dirt
		BaseID:    35888,
		DefaultID: 35888,
	},
	622: { // minecraft:rose_bush
		BaseID:    15591,
		DefaultID: 15592,
		Properties: []Property{
			{"half", PropertyEnum, []string{"upper", "lower"}},
		},
	},
	39: { // minecraft:sand
		BaseID:    121,
		DefaultID: 121,
	},
	115: { // minecraft:sandstone
		BaseID:    677,
		DefaultID: 677,
	},
	675: { // minecraft:sandstone_slab
		BaseID:    16080,
		DefaultID: 16083,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	452: { // minecraft:sandstone_stairs
		BaseID:    11648,
		DefaultID: 11659,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	934: { // minecraft:sandstone_wall
		BaseID:    23920,
		DefaultID: 23923,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	937: { // minecraft:scaffolding
		BaseID:    24892,
		DefaultID: 24923,
		Properties: []Property{
			{"bottom", PropertyBool, []string{"true", "false"}},
			{"distance", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1143: { // minecraft:sculk
		BaseID:    33076,
		DefaultID: 33076,
	},
	1145: { // minecraft:sculk_catalyst
		BaseID:    33205,
		DefaultID: 33206,
		Properties: []Property{
			{"bloom", PropertyBool, []string{"true", "false"}},
		},
	},
	1141: { // minecraft:sculk_sensor
		BaseID:    32596,
		DefaultID: 32597,
		Properties: []Property{
			{"power", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"sculk_sensor_phase", PropertyEnum, []string{"inactive", "active", "cooldown"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1146: { // minecraft:sculk_shrieker
		BaseID:    33207,
		DefaultID: 33214,
		Properties: []Property{
			{"can_summon", PropertyBool, []string{"true", "false"}},
			{"shrieking", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1144: { // minecraft:sculk_vein
		BaseID:    33077,
		DefaultID: 33204,
		Properties: []Property{
			{"down", PropertyBool, []string{"true", "false"}},
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	594: { // minecraft:sea_lantern
		BaseID:    15152,
		DefaultID: 15152,
	},
	888: { // minecraft:sea_pickle
		BaseID:    19453,
		DefaultID: 19453,
		Properties: []Property{
			{"pickles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	147: { // minecraft:seagrass
		BaseID:    2370,
		DefaultID: 2370,
	},
	451: { // minecraft:shelf_mushroom
		BaseID:    11640,
		DefaultID: 11640,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	145: { // minecraft:short_dry_grass
		BaseID:    2368,
		DefaultID: 2368,
	},
	140: { // minecraft:short_grass
		BaseID:    2363,
		DefaultID: 2363,
	},
	977: { // minecraft:shroomlight
		BaseID:    25162,
		DefaultID: 25162,
	},
	745: { // minecraft:shulker_box
		BaseID:    17674,
		DefaultID: 17678,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	510: { // minecraft:skeleton_skull
		BaseID:    13095,
		DefaultID: 13111,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	511: { // minecraft:skeleton_wall_skull
		BaseID:    13127,
		DefaultID: 13128,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	581: { // minecraft:slime_block
		BaseID:    14792,
		DefaultID: 14792,
	},
	1084: { // minecraft:small_amethyst_bud
		BaseID:    27638,
		DefaultID: 27647,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1262: { // minecraft:small_dripleaf
		BaseID:    35870,
		DefaultID: 35873,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	946: { // minecraft:smithing_table
		BaseID:    24986,
		DefaultID: 24986,
	},
	940: { // minecraft:smoker
		BaseID:    24940,
		DefaultID: 24941,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	1287: { // minecraft:smooth_basalt
		BaseID:    37543,
		DefaultID: 37543,
	},
	689: { // minecraft:smooth_quartz
		BaseID:    16154,
		DefaultID: 16154,
	},
	918: { // minecraft:smooth_quartz_slab
		BaseID:    20644,
		DefaultID: 20647,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	905: { // minecraft:smooth_quartz_stairs
		BaseID:    20122,
		DefaultID: 20133,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	690: { // minecraft:smooth_red_sandstone
		BaseID:    16155,
		DefaultID: 16155,
	},
	912: { // minecraft:smooth_red_sandstone_slab
		BaseID:    20608,
		DefaultID: 20611,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	898: { // minecraft:smooth_red_sandstone_stairs
		BaseID:    19562,
		DefaultID: 19573,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	688: { // minecraft:smooth_sandstone
		BaseID:    16153,
		DefaultID: 16153,
	},
	917: { // minecraft:smooth_sandstone_slab
		BaseID:    20638,
		DefaultID: 20641,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	904: { // minecraft:smooth_sandstone_stairs
		BaseID:    20042,
		DefaultID: 20053,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	686: { // minecraft:smooth_stone
		BaseID:    16146,
		DefaultID: 16146,
	},
	687: { // minecraft:smooth_stone_slab
		BaseID:    16147,
		DefaultID: 16150,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	846: { // minecraft:sniffer_egg
		BaseID:    19288,
		DefaultID: 19288,
		Properties: []Property{
			{"hatch", PropertyInt, []string{"0", "1", "2"}},
		},
	},
	325: { // minecraft:snow
		BaseID:    8589,
		DefaultID: 8589,
		Properties: []Property{
			{"layers", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7", "8"}},
		},
	},
	327: { // minecraft:snow_block
		BaseID:    8598,
		DefaultID: 8598,
	},
	329: { // minecraft:snow_brick_slab
		BaseID:    8600,
		DefaultID: 8603,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	330: { // minecraft:snow_brick_stairs
		BaseID:    8606,
		DefaultID: 8617,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	331: { // minecraft:snow_brick_wall
		BaseID:    8686,
		DefaultID: 8689,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	328: { // minecraft:snow_bricks
		BaseID:    8599,
		DefaultID: 8599,
	},
	960: { // minecraft:soul_campfire
		BaseID:    25095,
		DefaultID: 25098,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"signal_fire", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	241: { // minecraft:soul_fire
		BaseID:    5443,
		DefaultID: 5443,
	},
	950: { // minecraft:soul_lantern
		BaseID:    25027,
		DefaultID: 25030,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	339: { // minecraft:soul_sand
		BaseID:    9081,
		DefaultID: 9081,
	},
	340: { // minecraft:soul_soil
		BaseID:    9082,
		DefaultID: 9082,
	},
	343: { // minecraft:soul_torch
		BaseID:    9089,
		DefaultID: 9089,
	},
	344: { // minecraft:soul_wall_torch
		BaseID:    9090,
		DefaultID: 9090,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	242: { // minecraft:spawner
		BaseID:    5444,
		DefaultID: 5444,
	},
	108: { // minecraft:sponge
		BaseID:    659,
		DefaultID: 659,
	},
	1252: { // minecraft:spore_blossom
		BaseID:    35777,
		DefaultID: 35777,
	},
	500: { // minecraft:spruce_button
		BaseID:    12855,
		DefaultID: 12864,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	711: { // minecraft:spruce_door
		BaseID:    16796,
		DefaultID: 16807,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	701: { // minecraft:spruce_fence
		BaseID:    16476,
		DefaultID: 16507,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	691: { // minecraft:spruce_fence_gate
		BaseID:    16156,
		DefaultID: 16163,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	281: { // minecraft:spruce_hanging_sign
		BaseID:    7567,
		DefaultID: 7616,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	95: { // minecraft:spruce_leaves
		BaseID:    295,
		DefaultID: 322,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	52: { // minecraft:spruce_log
		BaseID:    142,
		DefaultID: 143,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	14: { // minecraft:spruce_planks
		BaseID:    16,
		DefaultID: 16,
	},
	310: { // minecraft:spruce_pressure_plate
		BaseID:    8531,
		DefaultID: 8532,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	27: { // minecraft:spruce_sapling
		BaseID:    32,
		DefaultID: 32,
		Properties: []Property{
			{"stage", PropertyInt, []string{"0", "1"}},
		},
	},
	234: { // minecraft:spruce_shelf
		BaseID:    4796,
		DefaultID: 4805,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	255: { // minecraft:spruce_sign
		BaseID:    6923,
		DefaultID: 6940,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	663: { // minecraft:spruce_slab
		BaseID:    16008,
		DefaultID: 16011,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	459: { // minecraft:spruce_stairs
		BaseID:    11883,
		DefaultID: 11894,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	370: { // minecraft:spruce_trapdoor
		BaseID:    9261,
		DefaultID: 9276,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	294: { // minecraft:spruce_wall_hanging_sign
		BaseID:    8343,
		DefaultID: 8344,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	270: { // minecraft:spruce_wall_sign
		BaseID:    7423,
		DefaultID: 7424,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	76: { // minecraft:spruce_wood
		BaseID:    213,
		DefaultID: 214,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	138: { // minecraft:sticky_piston
		BaseID:    2350,
		DefaultID: 2356,
		Properties: []Property{
			{"extended", PropertyBool, []string{"true", "false"}},
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	1: { // minecraft:stone
		BaseID:    1,
		DefaultID: 1,
	},
	680: { // minecraft:stone_brick_slab
		BaseID:    16110,
		DefaultID: 16113,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	425: { // minecraft:stone_brick_stairs
		BaseID:    10905,
		DefaultID: 10916,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	929: { // minecraft:stone_brick_wall
		BaseID:    22300,
		DefaultID: 22303,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	380: { // minecraft:stone_bricks
		BaseID:    9901,
		DefaultID: 9901,
	},
	324: { // minecraft:stone_button
		BaseID:    8565,
		DefaultID: 8574,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	307: { // minecraft:stone_pressure_plate
		BaseID:    8463,
		DefaultID: 8464,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	674: { // minecraft:stone_slab
		BaseID:    16074,
		DefaultID: 16077,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	903: { // minecraft:stone_stairs
		BaseID:    19962,
		DefaultID: 19973,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	947: { // minecraft:stonecutter
		BaseID:    24987,
		DefaultID: 24987,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	135: { // minecraft:straw_bed
		BaseID:    2286,
		DefaultID: 2289,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	67: { // minecraft:stripped_acacia_log
		BaseID:    186,
		DefaultID: 187,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	88: { // minecraft:stripped_acacia_wood
		BaseID:    249,
		DefaultID: 250,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	74: { // minecraft:stripped_bamboo_block
		BaseID:    207,
		DefaultID: 208,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	65: { // minecraft:stripped_birch_log
		BaseID:    180,
		DefaultID: 181,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	86: { // minecraft:stripped_birch_wood
		BaseID:    243,
		DefaultID: 244,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	68: { // minecraft:stripped_cherry_log
		BaseID:    189,
		DefaultID: 190,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	89: { // minecraft:stripped_cherry_wood
		BaseID:    252,
		DefaultID: 253,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	974: { // minecraft:stripped_crimson_hyphae
		BaseID:    25157,
		DefaultID: 25158,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	972: { // minecraft:stripped_crimson_stem
		BaseID:    25151,
		DefaultID: 25152,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	69: { // minecraft:stripped_dark_oak_log
		BaseID:    192,
		DefaultID: 193,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	90: { // minecraft:stripped_dark_oak_wood
		BaseID:    255,
		DefaultID: 256,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	66: { // minecraft:stripped_jungle_log
		BaseID:    183,
		DefaultID: 184,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	87: { // minecraft:stripped_jungle_wood
		BaseID:    246,
		DefaultID: 247,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	72: { // minecraft:stripped_mangrove_log
		BaseID:    201,
		DefaultID: 202,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	92: { // minecraft:stripped_mangrove_wood
		BaseID:    261,
		DefaultID: 262,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	71: { // minecraft:stripped_oak_log
		BaseID:    198,
		DefaultID: 199,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	84: { // minecraft:stripped_oak_wood
		BaseID:    237,
		DefaultID: 238,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	70: { // minecraft:stripped_pale_oak_log
		BaseID:    195,
		DefaultID: 196,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	91: { // minecraft:stripped_pale_oak_wood
		BaseID:    258,
		DefaultID: 259,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	73: { // minecraft:stripped_poplar_log
		BaseID:    204,
		DefaultID: 205,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	93: { // minecraft:stripped_poplar_wood
		BaseID:    264,
		DefaultID: 265,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	64: { // minecraft:stripped_spruce_log
		BaseID:    177,
		DefaultID: 178,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	85: { // minecraft:stripped_spruce_wood
		BaseID:    240,
		DefaultID: 241,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	965: { // minecraft:stripped_warped_hyphae
		BaseID:    25140,
		DefaultID: 25141,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	963: { // minecraft:stripped_warped_stem
		BaseID:    25134,
		DefaultID: 25135,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	1005: { // minecraft:structure_block
		BaseID:    25908,
		DefaultID: 25909,
		Properties: []Property{
			{"mode", PropertyEnum, []string{"save", "load", "corner", "data"}},
		},
	},
	743: { // minecraft:structure_void
		BaseID:    17661,
		DefaultID: 17661,
	},
	335: { // minecraft:sugar_cane
		BaseID:    9028,
		DefaultID: 9028,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	1099: { // minecraft:sulfur
		BaseID:    28885,
		DefaultID: 28885,
	},
	1109: { // minecraft:sulfur_brick_slab
		BaseID:    29713,
		DefaultID: 29716,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1110: { // minecraft:sulfur_brick_stairs
		BaseID:    29719,
		DefaultID: 29730,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1111: { // minecraft:sulfur_brick_wall
		BaseID:    29799,
		DefaultID: 29802,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1108: { // minecraft:sulfur_bricks
		BaseID:    29712,
		DefaultID: 29712,
	},
	1101: { // minecraft:sulfur_slab
		BaseID:    28891,
		DefaultID: 28894,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1249: { // minecraft:sulfur_spike
		BaseID:    35703,
		DefaultID: 35708,
		Properties: []Property{
			{"thickness", PropertyEnum, []string{"tip_merge", "tip", "frustum", "middle", "base"}},
			{"vertical_direction", PropertyEnum, []string{"up", "down"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1102: { // minecraft:sulfur_stairs
		BaseID:    28897,
		DefaultID: 28908,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1103: { // minecraft:sulfur_wall
		BaseID:    28977,
		DefaultID: 28980,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	620: { // minecraft:sunflower
		BaseID:    15587,
		DefaultID: 15588,
		Properties: []Property{
			{"half", PropertyEnum, []string{"upper", "lower"}},
		},
	},
	43: { // minecraft:suspicious_gravel
		BaseID:    128,
		DefaultID: 128,
		Properties: []Property{
			{"dusted", PropertyInt, []string{"0", "1", "2", "3"}},
		},
	},
	40: { // minecraft:suspicious_sand
		BaseID:    122,
		DefaultID: 122,
		Properties: []Property{
			{"dusted", PropertyInt, []string{"0", "1", "2", "3"}},
		},
	},
	961: { // minecraft:sweet_berry_bush
		BaseID:    25127,
		DefaultID: 25127,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3"}},
		},
	},
	146: { // minecraft:tall_dry_grass
		BaseID:    2369,
		DefaultID: 2369,
	},
	624: { // minecraft:tall_grass
		BaseID:    15595,
		DefaultID: 15596,
		Properties: []Property{
			{"half", PropertyEnum, []string{"upper", "lower"}},
		},
	},
	148: { // minecraft:tall_seagrass
		BaseID:    2371,
		DefaultID: 2372,
		Properties: []Property{
			{"half", PropertyEnum, []string{"upper", "lower"}},
		},
	},
	1010: { // minecraft:target
		BaseID:    25938,
		DefaultID: 25938,
		Properties: []Property{
			{"power", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	612: { // minecraft:terracotta
		BaseID:    15172,
		DefaultID: 15172,
	},
	1007: { // minecraft:test_block
		BaseID:    25924,
		DefaultID: 25924,
		Properties: []Property{
			{"mode", PropertyEnum, []string{"start", "log", "fail", "accept"}},
		},
	},
	1008: { // minecraft:test_instance_block
		BaseID:    25928,
		DefaultID: 25928,
	},
	1139: { // minecraft:tinted_glass
		BaseID:    32594,
		DefaultID: 32594,
	},
	220: { // minecraft:tnt
		BaseID:    3833,
		DefaultID: 3834,
		Properties: []Property{
			{"unstable", PropertyBool, []string{"true", "false"}},
		},
	},
	238: { // minecraft:torch
		BaseID:    4926,
		DefaultID: 4926,
	},
	202: { // minecraft:torchflower
		BaseID:    3815,
		DefaultID: 3815,
	},
	729: { // minecraft:torchflower_crop
		BaseID:    17603,
		DefaultID: 17603,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1"}},
		},
	},
	527: { // minecraft:trapped_chest
		BaseID:    13387,
		DefaultID: 13388,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1300: { // minecraft:trial_spawner
		BaseID:    37624,
		DefaultID: 37630,
		Properties: []Property{
			{"ominous", PropertyBool, []string{"true", "false"}},
			{"trial_spawner_state", PropertyEnum, []string{"inactive", "waiting_for_players", "active", "waiting_for_reward_ejection", "ejecting_reward", "cooldown"}},
		},
	},
	457: { // minecraft:tripwire
		BaseID:    11754,
		DefaultID: 11881,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"disarmed", PropertyBool, []string{"true", "false"}},
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	456: { // minecraft:tripwire_hook
		BaseID:    11738,
		DefaultID: 11747,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	863: { // minecraft:tube_coral
		BaseID:    19343,
		DefaultID: 19343,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	853: { // minecraft:tube_coral_block
		BaseID:    19328,
		DefaultID: 19328,
	},
	873: { // minecraft:tube_coral_fan
		BaseID:    19363,
		DefaultID: 19363,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	883: { // minecraft:tube_coral_wall_fan
		BaseID:    19413,
		DefaultID: 19413,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1085: { // minecraft:tuff
		BaseID:    27650,
		DefaultID: 27650,
	},
	1095: { // minecraft:tuff_brick_slab
		BaseID:    28474,
		DefaultID: 28477,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1096: { // minecraft:tuff_brick_stairs
		BaseID:    28480,
		DefaultID: 28491,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1097: { // minecraft:tuff_brick_wall
		BaseID:    28560,
		DefaultID: 28563,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	1094: { // minecraft:tuff_bricks
		BaseID:    28473,
		DefaultID: 28473,
	},
	1086: { // minecraft:tuff_slab
		BaseID:    27651,
		DefaultID: 27654,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1087: { // minecraft:tuff_stairs
		BaseID:    27657,
		DefaultID: 27668,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1088: { // minecraft:tuff_wall
		BaseID:    27737,
		DefaultID: 27740,
		Properties: []Property{
			{"east", PropertyEnum, []string{"none", "low", "tall"}},
			{"north", PropertyEnum, []string{"none", "low", "tall"}},
			{"south", PropertyEnum, []string{"none", "low", "tall"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyEnum, []string{"none", "low", "tall"}},
		},
	},
	845: { // minecraft:turtle_egg
		BaseID:    19276,
		DefaultID: 19276,
		Properties: []Property{
			{"eggs", PropertyInt, []string{"1", "2", "3", "4"}},
			{"hatch", PropertyInt, []string{"0", "1", "2"}},
		},
	},
	980: { // minecraft:twisting_vines
		BaseID:    25190,
		DefaultID: 25190,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25"}},
		},
	},
	981: { // minecraft:twisting_vines_plant
		BaseID:    25216,
		DefaultID: 25216,
	},
	1301: { // minecraft:vault
		BaseID:    37636,
		DefaultID: 37640,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"ominous", PropertyBool, []string{"true", "false"}},
			{"vault_state", PropertyEnum, []string{"inactive", "active", "unlocking", "ejecting"}},
		},
	},
	1294: { // minecraft:verdant_froglight
		BaseID:    37552,
		DefaultID: 37553,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	420: { // minecraft:vine
		BaseID:    10505,
		DefaultID: 10536,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"up", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	894: { // minecraft:void_air
		BaseID:    19478,
		DefaultID: 19478,
	},
	239: { // minecraft:wall_torch
		BaseID:    4927,
		DefaultID: 4927,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	998: { // minecraft:warped_button
		BaseID:    25676,
		DefaultID: 25685,
		Properties: []Property{
			{"face", PropertyEnum, []string{"floor", "wall", "ceiling"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1000: { // minecraft:warped_door
		BaseID:    25764,
		DefaultID: 25775,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	990: { // minecraft:warped_fence
		BaseID:    25268,
		DefaultID: 25299,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	994: { // minecraft:warped_fence_gate
		BaseID:    25460,
		DefaultID: 25467,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"in_wall", PropertyBool, []string{"true", "false"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	967: { // minecraft:warped_fungus
		BaseID:    25144,
		DefaultID: 25144,
	},
	289: { // minecraft:warped_hanging_sign
		BaseID:    8079,
		DefaultID: 8128,
		Properties: []Property{
			{"attached", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	964: { // minecraft:warped_hyphae
		BaseID:    25137,
		DefaultID: 25138,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	966: { // minecraft:warped_nylium
		BaseID:    25143,
		DefaultID: 25143,
	},
	984: { // minecraft:warped_planks
		BaseID:    25219,
		DefaultID: 25219,
	},
	988: { // minecraft:warped_pressure_plate
		BaseID:    25234,
		DefaultID: 25235,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	969: { // minecraft:warped_roots
		BaseID:    25146,
		DefaultID: 25146,
	},
	235: { // minecraft:warped_shelf
		BaseID:    4860,
		DefaultID: 4869,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"side_chain", PropertyEnum, []string{"unconnected", "right", "center", "left"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1002: { // minecraft:warped_sign
		BaseID:    25860,
		DefaultID: 25877,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	986: { // minecraft:warped_slab
		BaseID:    25226,
		DefaultID: 25229,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	996: { // minecraft:warped_stairs
		BaseID:    25572,
		DefaultID: 25583,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	962: { // minecraft:warped_stem
		BaseID:    25131,
		DefaultID: 25132,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
		},
	},
	992: { // minecraft:warped_trapdoor
		BaseID:    25364,
		DefaultID: 25379,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	304: { // minecraft:warped_wall_hanging_sign
		BaseID:    8423,
		DefaultID: 8424,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1004: { // minecraft:warped_wall_sign
		BaseID:    25900,
		DefaultID: 25901,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	968: { // minecraft:warped_wart_block
		BaseID:    25145,
		DefaultID: 25145,
	},
	37: { // minecraft:water
		BaseID:    89,
		DefaultID: 89,
		Properties: []Property{
			{"level", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	442: { // minecraft:water_cauldron
		BaseID:    11608,
		DefaultID: 11608,
		Properties: []Property{
			{"level", PropertyInt, []string{"1", "2", "3"}},
		},
	},
	1170: { // minecraft:waxed_chiseled_copper
		BaseID:    33238,
		DefaultID: 33238,
	},
	400: { // minecraft:waxed_copper_bars
		BaseID:    10265,
		DefaultID: 10296,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1152: { // minecraft:waxed_copper_block
		BaseID:    33220,
		DefaultID: 33220,
	},
	1218: { // minecraft:waxed_copper_bulb
		BaseID:    34986,
		DefaultID: 34989,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	409: { // minecraft:waxed_copper_chain
		BaseID:    10423,
		DefaultID: 10426,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1226: { // minecraft:waxed_copper_chest
		BaseID:    35098,
		DefaultID: 35099,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1194: { // minecraft:waxed_copper_door
		BaseID:    34186,
		DefaultID: 34197,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1234: { // minecraft:waxed_copper_golem_statue
		BaseID:    35322,
		DefaultID: 35323,
		Properties: []Property{
			{"copper_golem_pose", PropertyEnum, []string{"standing", "sitting", "running", "star"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1210: { // minecraft:waxed_copper_grate
		BaseID:    34962,
		DefaultID: 34963,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	955: { // minecraft:waxed_copper_lantern
		BaseID:    25047,
		DefaultID: 25050,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1202: { // minecraft:waxed_copper_trapdoor
		BaseID:    34698,
		DefaultID: 34713,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1162: { // minecraft:waxed_cut_copper
		BaseID:    33230,
		DefaultID: 33230,
	},
	1186: { // minecraft:waxed_cut_copper_slab
		BaseID:    33906,
		DefaultID: 33909,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1178: { // minecraft:waxed_cut_copper_stairs
		BaseID:    33562,
		DefaultID: 33573,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1171: { // minecraft:waxed_exposed_chiseled_copper
		BaseID:    33239,
		DefaultID: 33239,
	},
	1153: { // minecraft:waxed_exposed_copper
		BaseID:    33221,
		DefaultID: 33221,
	},
	401: { // minecraft:waxed_exposed_copper_bars
		BaseID:    10297,
		DefaultID: 10328,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1219: { // minecraft:waxed_exposed_copper_bulb
		BaseID:    34990,
		DefaultID: 34993,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	410: { // minecraft:waxed_exposed_copper_chain
		BaseID:    10429,
		DefaultID: 10432,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1227: { // minecraft:waxed_exposed_copper_chest
		BaseID:    35122,
		DefaultID: 35123,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1195: { // minecraft:waxed_exposed_copper_door
		BaseID:    34250,
		DefaultID: 34261,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1235: { // minecraft:waxed_exposed_copper_golem_statue
		BaseID:    35354,
		DefaultID: 35355,
		Properties: []Property{
			{"copper_golem_pose", PropertyEnum, []string{"standing", "sitting", "running", "star"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1211: { // minecraft:waxed_exposed_copper_grate
		BaseID:    34964,
		DefaultID: 34965,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	956: { // minecraft:waxed_exposed_copper_lantern
		BaseID:    25051,
		DefaultID: 25054,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1203: { // minecraft:waxed_exposed_copper_trapdoor
		BaseID:    34762,
		DefaultID: 34777,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1163: { // minecraft:waxed_exposed_cut_copper
		BaseID:    33231,
		DefaultID: 33231,
	},
	1187: { // minecraft:waxed_exposed_cut_copper_slab
		BaseID:    33912,
		DefaultID: 33915,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1179: { // minecraft:waxed_exposed_cut_copper_stairs
		BaseID:    33642,
		DefaultID: 33653,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1243: { // minecraft:waxed_exposed_lightning_rod
		BaseID:    35570,
		DefaultID: 35589,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1242: { // minecraft:waxed_lightning_rod
		BaseID:    35546,
		DefaultID: 35565,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1173: { // minecraft:waxed_oxidized_chiseled_copper
		BaseID:    33241,
		DefaultID: 33241,
	},
	1155: { // minecraft:waxed_oxidized_copper
		BaseID:    33223,
		DefaultID: 33223,
	},
	403: { // minecraft:waxed_oxidized_copper_bars
		BaseID:    10361,
		DefaultID: 10392,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1221: { // minecraft:waxed_oxidized_copper_bulb
		BaseID:    34998,
		DefaultID: 35001,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	412: { // minecraft:waxed_oxidized_copper_chain
		BaseID:    10441,
		DefaultID: 10444,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1229: { // minecraft:waxed_oxidized_copper_chest
		BaseID:    35170,
		DefaultID: 35171,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1197: { // minecraft:waxed_oxidized_copper_door
		BaseID:    34378,
		DefaultID: 34389,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1237: { // minecraft:waxed_oxidized_copper_golem_statue
		BaseID:    35418,
		DefaultID: 35419,
		Properties: []Property{
			{"copper_golem_pose", PropertyEnum, []string{"standing", "sitting", "running", "star"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1213: { // minecraft:waxed_oxidized_copper_grate
		BaseID:    34968,
		DefaultID: 34969,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	958: { // minecraft:waxed_oxidized_copper_lantern
		BaseID:    25059,
		DefaultID: 25062,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1205: { // minecraft:waxed_oxidized_copper_trapdoor
		BaseID:    34890,
		DefaultID: 34905,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1165: { // minecraft:waxed_oxidized_cut_copper
		BaseID:    33233,
		DefaultID: 33233,
	},
	1189: { // minecraft:waxed_oxidized_cut_copper_slab
		BaseID:    33924,
		DefaultID: 33927,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1181: { // minecraft:waxed_oxidized_cut_copper_stairs
		BaseID:    33802,
		DefaultID: 33813,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1245: { // minecraft:waxed_oxidized_lightning_rod
		BaseID:    35618,
		DefaultID: 35637,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1172: { // minecraft:waxed_weathered_chiseled_copper
		BaseID:    33240,
		DefaultID: 33240,
	},
	1154: { // minecraft:waxed_weathered_copper
		BaseID:    33222,
		DefaultID: 33222,
	},
	402: { // minecraft:waxed_weathered_copper_bars
		BaseID:    10329,
		DefaultID: 10360,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1220: { // minecraft:waxed_weathered_copper_bulb
		BaseID:    34994,
		DefaultID: 34997,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	411: { // minecraft:waxed_weathered_copper_chain
		BaseID:    10435,
		DefaultID: 10438,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1228: { // minecraft:waxed_weathered_copper_chest
		BaseID:    35146,
		DefaultID: 35147,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1196: { // minecraft:waxed_weathered_copper_door
		BaseID:    34314,
		DefaultID: 34325,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1236: { // minecraft:waxed_weathered_copper_golem_statue
		BaseID:    35386,
		DefaultID: 35387,
		Properties: []Property{
			{"copper_golem_pose", PropertyEnum, []string{"standing", "sitting", "running", "star"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1212: { // minecraft:waxed_weathered_copper_grate
		BaseID:    34966,
		DefaultID: 34967,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	957: { // minecraft:waxed_weathered_copper_lantern
		BaseID:    25055,
		DefaultID: 25058,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1204: { // minecraft:waxed_weathered_copper_trapdoor
		BaseID:    34826,
		DefaultID: 34841,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1164: { // minecraft:waxed_weathered_cut_copper
		BaseID:    33232,
		DefaultID: 33232,
	},
	1188: { // minecraft:waxed_weathered_cut_copper_slab
		BaseID:    33918,
		DefaultID: 33921,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1180: { // minecraft:waxed_weathered_cut_copper_stairs
		BaseID:    33722,
		DefaultID: 33733,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1244: { // minecraft:waxed_weathered_lightning_rod
		BaseID:    35594,
		DefaultID: 35613,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1168: { // minecraft:weathered_chiseled_copper
		BaseID:    33236,
		DefaultID: 33236,
	},
	1150: { // minecraft:weathered_copper
		BaseID:    33218,
		DefaultID: 33218,
	},
	398: { // minecraft:weathered_copper_bars
		BaseID:    10201,
		DefaultID: 10232,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	1216: { // minecraft:weathered_copper_bulb
		BaseID:    34978,
		DefaultID: 34981,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	407: { // minecraft:weathered_copper_chain
		BaseID:    10411,
		DefaultID: 10414,
		Properties: []Property{
			{"axis", PropertyEnum, []string{"x", "y", "z"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1224: { // minecraft:weathered_copper_chest
		BaseID:    35050,
		DefaultID: 35051,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"type", PropertyEnum, []string{"single", "left", "right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1192: { // minecraft:weathered_copper_door
		BaseID:    34058,
		DefaultID: 34069,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"upper", "lower"}},
			{"hinge", PropertyEnum, []string{"left", "right"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	1232: { // minecraft:weathered_copper_golem_statue
		BaseID:    35258,
		DefaultID: 35259,
		Properties: []Property{
			{"copper_golem_pose", PropertyEnum, []string{"standing", "sitting", "running", "star"}},
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1208: { // minecraft:weathered_copper_grate
		BaseID:    34958,
		DefaultID: 34959,
		Properties: []Property{
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	953: { // minecraft:weathered_copper_lantern
		BaseID:    25039,
		DefaultID: 25042,
		Properties: []Property{
			{"hanging", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1200: { // minecraft:weathered_copper_trapdoor
		BaseID:    34570,
		DefaultID: 34585,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"open", PropertyBool, []string{"true", "false"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1160: { // minecraft:weathered_cut_copper
		BaseID:    33228,
		DefaultID: 33228,
	},
	1184: { // minecraft:weathered_cut_copper_slab
		BaseID:    33894,
		DefaultID: 33897,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1176: { // minecraft:weathered_cut_copper_stairs
		BaseID:    33402,
		DefaultID: 33413,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1240: { // minecraft:weathered_lightning_rod
		BaseID:    35498,
		DefaultID: 35517,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
			{"powered", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	978: { // minecraft:weeping_vines
		BaseID:    25163,
		DefaultID: 25163,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25"}},
		},
	},
	979: { // minecraft:weeping_vines_plant
		BaseID:    25189,
		DefaultID: 25189,
	},
	109: { // minecraft:wet_sponge
		BaseID:    660,
		DefaultID: 660,
	},
	251: { // minecraft:wheat
		BaseID:    6867,
		DefaultID: 6867,
		Properties: []Property{
			{"age", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7"}},
		},
	},
	626: { // minecraft:white_banner
		BaseID:    15599,
		DefaultID: 15607,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	119: { // minecraft:white_bed
		BaseID:    2030,
		DefaultID: 2033,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1045: { // minecraft:white_candle
		BaseID:    27298,
		DefaultID: 27301,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1062: { // minecraft:white_candle_cake
		BaseID:    27556,
		DefaultID: 27557,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	596: { // minecraft:white_carpet
		BaseID:    15156,
		DefaultID: 15156,
	},
	778: { // minecraft:white_concrete
		BaseID:    17840,
		DefaultID: 17840,
	},
	826: { // minecraft:white_concrete_powder
		BaseID:    19232,
		DefaultID: 19232,
	},
	810: { // minecraft:white_concrete_slab
		BaseID:    19136,
		DefaultID: 19139,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	794: { // minecraft:white_concrete_stairs
		BaseID:    17856,
		DefaultID: 17867,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	762: { // minecraft:white_glazed_terracotta
		BaseID:    17776,
		DefaultID: 17776,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	746: { // minecraft:white_shulker_box
		BaseID:    17680,
		DefaultID: 17684,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	353: { // minecraft:white_stained_glass
		BaseID:    9181,
		DefaultID: 9181,
	},
	557: { // minecraft:white_stained_glass_pane
		BaseID:    13640,
		DefaultID: 13671,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	541: { // minecraft:white_terracotta
		BaseID:    13624,
		DefaultID: 13624,
	},
	209: { // minecraft:white_tulip
		BaseID:    3822,
		DefaultID: 3822,
	},
	642: { // minecraft:white_wall_banner
		BaseID:    15855,
		DefaultID: 15855,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	151: { // minecraft:white_wool
		BaseID:    2409,
		DefaultID: 2409,
	},
	183: { // minecraft:white_wool_slab
		BaseID:    3705,
		DefaultID: 3708,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	167: { // minecraft:white_wool_stairs
		BaseID:    2425,
		DefaultID: 2436,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1257: { // minecraft:wildflowers
		BaseID:    35797,
		DefaultID: 35797,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"flower_amount", PropertyInt, []string{"1", "2", "3", "4"}},
		},
	},
	213: { // minecraft:wither_rose
		BaseID:    3826,
		DefaultID: 3826,
	},
	512: { // minecraft:wither_skeleton_skull
		BaseID:    13135,
		DefaultID: 13151,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	513: { // minecraft:wither_skeleton_wall_skull
		BaseID:    13167,
		DefaultID: 13168,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
	630: { // minecraft:yellow_banner
		BaseID:    15663,
		DefaultID: 15671,
		Properties: []Property{
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	123: { // minecraft:yellow_bed
		BaseID:    2094,
		DefaultID: 2097,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"occupied", PropertyBool, []string{"true", "false"}},
			{"part", PropertyEnum, []string{"head", "foot"}},
		},
	},
	1049: { // minecraft:yellow_candle
		BaseID:    27362,
		DefaultID: 27365,
		Properties: []Property{
			{"candles", PropertyInt, []string{"1", "2", "3", "4"}},
			{"lit", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	1066: { // minecraft:yellow_candle_cake
		BaseID:    27564,
		DefaultID: 27565,
		Properties: []Property{
			{"lit", PropertyBool, []string{"true", "false"}},
		},
	},
	600: { // minecraft:yellow_carpet
		BaseID:    15160,
		DefaultID: 15160,
	},
	782: { // minecraft:yellow_concrete
		BaseID:    17844,
		DefaultID: 17844,
	},
	830: { // minecraft:yellow_concrete_powder
		BaseID:    19236,
		DefaultID: 19236,
	},
	814: { // minecraft:yellow_concrete_slab
		BaseID:    19160,
		DefaultID: 19163,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	798: { // minecraft:yellow_concrete_stairs
		BaseID:    18176,
		DefaultID: 18187,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	766: { // minecraft:yellow_glazed_terracotta
		BaseID:    17792,
		DefaultID: 17792,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	105: { // minecraft:yellow_poplar_leaves
		BaseID:    575,
		DefaultID: 602,
		Properties: []Property{
			{"distance", PropertyInt, []string{"1", "2", "3", "4", "5", "6", "7"}},
			{"persistent", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	750: { // minecraft:yellow_shulker_box
		BaseID:    17704,
		DefaultID: 17708,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "east", "south", "west", "up", "down"}},
		},
	},
	357: { // minecraft:yellow_stained_glass
		BaseID:    9185,
		DefaultID: 9185,
	},
	561: { // minecraft:yellow_stained_glass_pane
		BaseID:    13768,
		DefaultID: 13799,
		Properties: []Property{
			{"east", PropertyBool, []string{"true", "false"}},
			{"north", PropertyBool, []string{"true", "false"}},
			{"south", PropertyBool, []string{"true", "false"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
			{"west", PropertyBool, []string{"true", "false"}},
		},
	},
	545: { // minecraft:yellow_terracotta
		BaseID:    13628,
		DefaultID: 13628,
	},
	646: { // minecraft:yellow_wall_banner
		BaseID:    15871,
		DefaultID: 15871,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
		},
	},
	155: { // minecraft:yellow_wool
		BaseID:    2413,
		DefaultID: 2413,
	},
	187: { // minecraft:yellow_wool_slab
		BaseID:    3729,
		DefaultID: 3732,
		Properties: []Property{
			{"type", PropertyEnum, []string{"top", "bottom", "double"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	171: { // minecraft:yellow_wool_stairs
		BaseID:    2745,
		DefaultID: 2756,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"half", PropertyEnum, []string{"top", "bottom"}},
			{"shape", PropertyEnum, []string{"straight", "inner_left", "inner_right", "outer_left", "outer_right"}},
			{"waterlogged", PropertyBool, []string{"true", "false"}},
		},
	},
	514: { // minecraft:zombie_head
		BaseID:    13175,
		DefaultID: 13191,
		Properties: []Property{
			{"powered", PropertyBool, []string{"true", "false"}},
			{"rotation", PropertyInt, []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"}},
		},
	},
	515: { // minecraft:zombie_wall_head
		BaseID:    13207,
		DefaultID: 13208,
		Properties: []Property{
			{"facing", PropertyEnum, []string{"north", "south", "west", "east"}},
			{"powered", PropertyBool, []string{"true", "false"}},
		},
	},
}

// stateRanges is sorted by BaseID for binary search.
var stateRanges = []stateRangeEntry{
	{0, 1, 0},
	{1, 2, 1},
	{2, 3, 2},
	{3, 4, 3},
	{4, 5, 4},
	{5, 6, 5},
	{6, 7, 6},
	{7, 8, 7},
	{8, 10, 8},
	{10, 11, 9},
	{11, 12, 10},
	{12, 14, 11},
	{14, 15, 12},
	{15, 16, 13},
	{16, 17, 14},
	{17, 18, 15},
	{18, 19, 16},
	{19, 20, 17},
	{20, 21, 18},
	{21, 22, 19},
	{22, 25, 20},
	{25, 26, 21},
	{26, 27, 22},
	{27, 28, 23},
	{28, 29, 24},
	{29, 30, 25},
	{30, 32, 26},
	{32, 34, 27},
	{34, 36, 28},
	{36, 38, 29},
	{38, 40, 30},
	{40, 42, 31},
	{42, 44, 32},
	{44, 46, 33},
	{46, 86, 34},
	{86, 88, 35},
	{88, 89, 36},
	{89, 105, 37},
	{105, 121, 38},
	{121, 122, 39},
	{122, 126, 40},
	{126, 127, 41},
	{127, 128, 42},
	{128, 132, 43},
	{132, 133, 44},
	{133, 134, 45},
	{134, 135, 46},
	{135, 136, 47},
	{136, 137, 48},
	{137, 138, 49},
	{138, 139, 50},
	{139, 142, 51},
	{142, 145, 52},
	{145, 148, 53},
	{148, 151, 54},
	{151, 154, 55},
	{154, 157, 56},
	{157, 160, 57},
	{160, 163, 58},
	{163, 166, 59},
	{166, 169, 60},
	{169, 171, 61},
	{171, 174, 62},
	{174, 177, 63},
	{177, 180, 64},
	{180, 183, 65},
	{183, 186, 66},
	{186, 189, 67},
	{189, 192, 68},
	{192, 195, 69},
	{195, 198, 70},
	{198, 201, 71},
	{201, 204, 72},
	{204, 207, 73},
	{207, 210, 74},
	{210, 213, 75},
	{213, 216, 76},
	{216, 219, 77},
	{219, 222, 78},
	{222, 225, 79},
	{225, 228, 80},
	{228, 231, 81},
	{231, 234, 82},
	{234, 237, 83},
	{237, 240, 84},
	{240, 243, 85},
	{243, 246, 86},
	{246, 249, 87},
	{249, 252, 88},
	{252, 255, 89},
	{255, 258, 90},
	{258, 261, 91},
	{261, 264, 92},
	{264, 267, 93},
	{267, 295, 94},
	{295, 323, 95},
	{323, 351, 96},
	{351, 379, 97},
	{379, 407, 98},
	{407, 435, 99},
	{435, 463, 100},
	{463, 491, 101},
	{491, 519, 102},
	{519, 547, 103},
	{547, 575, 104},
	{575, 603, 105},
	{603, 631, 106},
	{631, 659, 107},
	{659, 660, 108},
	{660, 661, 109},
	{661, 662, 110},
	{662, 663, 111},
	{663, 664, 112},
	{664, 665, 113},
	{665, 677, 114},
	{677, 678, 115},
	{678, 679, 116},
	{679, 680, 117},
	{680, 2030, 118},
	{2030, 2046, 119},
	{2046, 2062, 120},
	{2062, 2078, 121},
	{2078, 2094, 122},
	{2094, 2110, 123},
	{2110, 2126, 124},
	{2126, 2142, 125},
	{2142, 2158, 126},
	{2158, 2174, 127},
	{2174, 2190, 128},
	{2190, 2206, 129},
	{2206, 2222, 130},
	{2222, 2238, 131},
	{2238, 2254, 132},
	{2254, 2270, 133},
	{2270, 2286, 134},
	{2286, 2302, 135},
	{2302, 2326, 136},
	{2326, 2350, 137},
	{2350, 2362, 138},
	{2362, 2363, 139},
	{2363, 2364, 140},
	{2364, 2365, 141},
	{2365, 2366, 142},
	{2366, 2367, 143},
	{2367, 2368, 144},
	{2368, 2369, 145},
	{2369, 2370, 146},
	{2370, 2371, 147},
	{2371, 2373, 148},
	{2373, 2385, 149},
	{2385, 2409, 150},
	{2409, 2410, 151},
	{2410, 2411, 152},
	{2411, 2412, 153},
	{2412, 2413, 154},
	{2413, 2414, 155},
	{2414, 2415, 156},
	{2415, 2416, 157},
	{2416, 2417, 158},
	{2417, 2418, 159},
	{2418, 2419, 160},
	{2419, 2420, 161},
	{2420, 2421, 162},
	{2421, 2422, 163},
	{2422, 2423, 164},
	{2423, 2424, 165},
	{2424, 2425, 166},
	{2425, 2505, 167},
	{2505, 2585, 168},
	{2585, 2665, 169},
	{2665, 2745, 170},
	{2745, 2825, 171},
	{2825, 2905, 172},
	{2905, 2985, 173},
	{2985, 3065, 174},
	{3065, 3145, 175},
	{3145, 3225, 176},
	{3225, 3305, 177},
	{3305, 3385, 178},
	{3385, 3465, 179},
	{3465, 3545, 180},
	{3545, 3625, 181},
	{3625, 3705, 182},
	{3705, 3711, 183},
	{3711, 3717, 184},
	{3717, 3723, 185},
	{3723, 3729, 186},
	{3729, 3735, 187},
	{3735, 3741, 188},
	{3741, 3747, 189},
	{3747, 3753, 190},
	{3753, 3759, 191},
	{3759, 3765, 192},
	{3765, 3771, 193},
	{3771, 3777, 194},
	{3777, 3783, 195},
	{3783, 3789, 196},
	{3789, 3795, 197},
	{3795, 3801, 198},
	{3801, 3813, 199},
	{3813, 3814, 200},
	{3814, 3815, 201},
	{3815, 3816, 202},
	{3816, 3817, 203},
	{3817, 3818, 204},
	{3818, 3819, 205},
	{3819, 3820, 206},
	{3820, 3821, 207},
	{3821, 3822, 208},
	{3822, 3823, 209},
	{3823, 3824, 210},
	{3824, 3825, 211},
	{3825, 3826, 212},
	{3826, 3827, 213},
	{3827, 3828, 214},
	{3828, 3829, 215},
	{3829, 3830, 216},
	{3830, 3831, 217},
	{3831, 3832, 218},
	{3832, 3833, 219},
	{3833, 3835, 220},
	{3835, 3836, 221},
	{3836, 4092, 222},
	{4092, 4156, 223},
	{4156, 4220, 224},
	{4220, 4284, 225},
	{4284, 4348, 226},
	{4348, 4412, 227},
	{4412, 4476, 228},
	{4476, 4540, 229},
	{4540, 4604, 230},
	{4604, 4668, 231},
	{4668, 4732, 232},
	{4732, 4796, 233},
	{4796, 4860, 234},
	{4860, 4924, 235},
	{4924, 4925, 236},
	{4925, 4926, 237},
	{4926, 4927, 238},
	{4927, 4931, 239},
	{4931, 5443, 240},
	{5443, 5444, 241},
	{5444, 5445, 242},
	{5445, 5463, 243},
	{5463, 5543, 244},
	{5543, 5567, 245},
	{5567, 6863, 246},
	{6863, 6864, 247},
	{6864, 6865, 248},
	{6865, 6866, 249},
	{6866, 6867, 250},
	{6867, 6875, 251},
	{6875, 6883, 252},
	{6883, 6891, 253},
	{6891, 6923, 254},
	{6923, 6955, 255},
	{6955, 6987, 256},
	{6987, 7019, 257},
	{7019, 7051, 258},
	{7051, 7083, 259},
	{7083, 7115, 260},
	{7115, 7147, 261},
	{7147, 7179, 262},
	{7179, 7211, 263},
	{7211, 7243, 264},
	{7243, 7307, 265},
	{7307, 7315, 266},
	{7315, 7335, 267},
	{7335, 7415, 268},
	{7415, 7423, 269},
	{7423, 7431, 270},
	{7431, 7439, 271},
	{7439, 7447, 272},
	{7447, 7455, 273},
	{7455, 7463, 274},
	{7463, 7471, 275},
	{7471, 7479, 276},
	{7479, 7487, 277},
	{7487, 7495, 278},
	{7495, 7503, 279},
	{7503, 7567, 280},
	{7567, 7631, 281},
	{7631, 7695, 282},
	{7695, 7759, 283},
	{7759, 7823, 284},
	{7823, 7887, 285},
	{7887, 7951, 286},
	{7951, 8015, 287},
	{8015, 8079, 288},
	{8079, 8143, 289},
	{8143, 8207, 290},
	{8207, 8271, 291},
	{8271, 8335, 292},
	{8335, 8343, 293},
	{8343, 8351, 294},
	{8351, 8359, 295},
	{8359, 8367, 296},
	{8367, 8375, 297},
	{8375, 8383, 298},
	{8383, 8391, 299},
	{8391, 8399, 300},
	{8399, 8407, 301},
	{8407, 8415, 302},
	{8415, 8423, 303},
	{8423, 8431, 304},
	{8431, 8439, 305},
	{8439, 8463, 306},
	{8463, 8465, 307},
	{8465, 8529, 308},
	{8529, 8531, 309},
	{8531, 8533, 310},
	{8533, 8535, 311},
	{8535, 8537, 312},
	{8537, 8539, 313},
	{8539, 8541, 314},
	{8541, 8543, 315},
	{8543, 8545, 316},
	{8545, 8547, 317},
	{8547, 8549, 318},
	{8549, 8551, 319},
	{8551, 8553, 320},
	{8553, 8555, 321},
	{8555, 8557, 322},
	{8557, 8565, 323},
	{8565, 8589, 324},
	{8589, 8597, 325},
	{8597, 8598, 326},
	{8598, 8599, 327},
	{8599, 8600, 328},
	{8600, 8606, 329},
	{8606, 8686, 330},
	{8686, 9010, 331},
	{9010, 9026, 332},
	{9026, 9027, 333},
	{9027, 9028, 334},
	{9028, 9044, 335},
	{9044, 9048, 336},
	{9048, 9080, 337},
	{9080, 9081, 338},
	{9081, 9082, 339},
	{9082, 9083, 340},
	{9083, 9086, 341},
	{9086, 9089, 342},
	{9089, 9090, 343},
	{9090, 9094, 344},
	{9094, 9095, 345},
	{9095, 9099, 346},
	{9099, 9100, 347},
	{9100, 9102, 348},
	{9102, 9106, 349},
	{9106, 9110, 350},
	{9110, 9117, 351},
	{9117, 9181, 352},
	{9181, 9182, 353},
	{9182, 9183, 354},
	{9183, 9184, 355},
	{9184, 9185, 356},
	{9185, 9186, 357},
	{9186, 9187, 358},
	{9187, 9188, 359},
	{9188, 9189, 360},
	{9189, 9190, 361},
	{9190, 9191, 362},
	{9191, 9192, 363},
	{9192, 9193, 364},
	{9193, 9194, 365},
	{9194, 9195, 366},
	{9195, 9196, 367},
	{9196, 9197, 368},
	{9197, 9261, 369},
	{9261, 9325, 370},
	{9325, 9389, 371},
	{9389, 9453, 372},
	{9453, 9517, 373},
	{9517, 9581, 374},
	{9581, 9645, 375},
	{9645, 9709, 376},
	{9709, 9773, 377},
	{9773, 9837, 378},
	{9837, 9901, 379},
	{9901, 9902, 380},
	{9902, 9903, 381},
	{9903, 9904, 382},
	{9904, 9905, 383},
	{9905, 9906, 384},
	{9906, 9907, 385},
	{9907, 9908, 386},
	{9908, 9909, 387},
	{9909, 9910, 388},
	{9910, 9911, 389},
	{9911, 9912, 390},
	{9912, 9913, 391},
	{9913, 9977, 392},
	{9977, 10041, 393},
	{10041, 10105, 394},
	{10105, 10137, 395},
	{10137, 10169, 396},
	{10169, 10201, 397},
	{10201, 10233, 398},
	{10233, 10265, 399},
	{10265, 10297, 400},
	{10297, 10329, 401},
	{10329, 10361, 402},
	{10361, 10393, 403},
	{10393, 10399, 404},
	{10399, 10405, 405},
	{10405, 10411, 406},
	{10411, 10417, 407},
	{10417, 10423, 408},
	{10423, 10429, 409},
	{10429, 10435, 410},
	{10435, 10441, 411},
	{10441, 10447, 412},
	{10447, 10479, 413},
	{10479, 10480, 414},
	{10480, 10481, 415},
	{10481, 10485, 416},
	{10485, 10489, 417},
	{10489, 10497, 418},
	{10497, 10505, 419},
	{10505, 10537, 420},
	{10537, 10665, 421},
	{10665, 10793, 422},
	{10793, 10825, 423},
	{10825, 10905, 424},
	{10905, 10985, 425},
	{10985, 11065, 426},
	{11065, 11067, 427},
	{11067, 11068, 428},
	{11068, 11069, 429},
	{11069, 11070, 430},
	{11070, 11150, 431},
	{11150, 11156, 432},
	{11156, 11480, 433},
	{11480, 11481, 434},
	{11481, 11482, 435},
	{11482, 11514, 436},
	{11514, 11594, 437},
	{11594, 11598, 438},
	{11598, 11599, 439},
	{11599, 11607, 440},
	{11607, 11608, 441},
	{11608, 11611, 442},
	{11611, 11612, 443},
	{11612, 11615, 444},
	{11615, 11616, 445},
	{11616, 11624, 446},
	{11624, 11625, 447},
	{11625, 11626, 448},
	{11626, 11628, 449},
	{11628, 11640, 450},
	{11640, 11648, 451},
	{11648, 11728, 452},
	{11728, 11729, 453},
	{11729, 11730, 454},
	{11730, 11738, 455},
	{11738, 11754, 456},
	{11754, 11882, 457},
	{11882, 11883, 458},
	{11883, 11963, 459},
	{11963, 12043, 460},
	{12043, 12123, 461},
	{12123, 12135, 462},
	{12135, 12136, 463},
	{12136, 12460, 464},
	{12460, 12784, 465},
	{12784, 12785, 466},
	{12785, 12786, 467},
	{12786, 12787, 468},
	{12787, 12788, 469},
	{12788, 12789, 470},
	{12789, 12790, 471},
	{12790, 12791, 472},
	{12791, 12792, 473},
	{12792, 12793, 474},
	{12793, 12794, 475},
	{12794, 12795, 476},
	{12795, 12796, 477},
	{12796, 12797, 478},
	{12797, 12798, 479},
	{12798, 12799, 480},
	{12799, 12800, 481},
	{12800, 12801, 482},
	{12801, 12802, 483},
	{12802, 12803, 484},
	{12803, 12804, 485},
	{12804, 12805, 486},
	{12805, 12806, 487},
	{12806, 12807, 488},
	{12807, 12808, 489},
	{12808, 12809, 490},
	{12809, 12810, 491},
	{12810, 12811, 492},
	{12811, 12812, 493},
	{12812, 12813, 494},
	{12813, 12814, 495},
	{12814, 12815, 496},
	{12815, 12823, 497},
	{12823, 12831, 498},
	{12831, 12855, 499},
	{12855, 12879, 500},
	{12879, 12903, 501},
	{12903, 12927, 502},
	{12927, 12951, 503},
	{12951, 12975, 504},
	{12975, 12999, 505},
	{12999, 13023, 506},
	{13023, 13047, 507},
	{13047, 13071, 508},
	{13071, 13095, 509},
	{13095, 13127, 510},
	{13127, 13135, 511},
	{13135, 13167, 512},
	{13167, 13175, 513},
	{13175, 13207, 514},
	{13207, 13215, 515},
	{13215, 13247, 516},
	{13247, 13255, 517},
	{13255, 13287, 518},
	{13287, 13295, 519},
	{13295, 13327, 520},
	{13327, 13335, 521},
	{13335, 13367, 522},
	{13367, 13375, 523},
	{13375, 13379, 524},
	{13379, 13383, 525},
	{13383, 13387, 526},
	{13387, 13411, 527},
	{13411, 13427, 528},
	{13427, 13443, 529},
	{13443, 13459, 530},
	{13459, 13491, 531},
	{13491, 13492, 532},
	{13492, 13493, 533},
	{13493, 13503, 534},
	{13503, 13504, 535},
	{13504, 13505, 536},
	{13505, 13508, 537},
	{13508, 13588, 538},
	{13588, 13612, 539},
	{13612, 13624, 540},
	{13624, 13625, 541},
	{13625, 13626, 542},
	{13626, 13627, 543},
	{13627, 13628, 544},
	{13628, 13629, 545},
	{13629, 13630, 546},
	{13630, 13631, 547},
	{13631, 13632, 548},
	{13632, 13633, 549},
	{13633, 13634, 550},
	{13634, 13635, 551},
	{13635, 13636, 552},
	{13636, 13637, 553},
	{13637, 13638, 554},
	{13638, 13639, 555},
	{13639, 13640, 556},
	{13640, 13672, 557},
	{13672, 13704, 558},
	{13704, 13736, 559},
	{13736, 13768, 560},
	{13768, 13800, 561},
	{13800, 13832, 562},
	{13832, 13864, 563},
	{13864, 13896, 564},
	{13896, 13928, 565},
	{13928, 13960, 566},
	{13960, 13992, 567},
	{13992, 14024, 568},
	{14024, 14056, 569},
	{14056, 14088, 570},
	{14088, 14120, 571},
	{14120, 14152, 572},
	{14152, 14232, 573},
	{14232, 14312, 574},
	{14312, 14392, 575},
	{14392, 14472, 576},
	{14472, 14552, 577},
	{14552, 14632, 578},
	{14632, 14712, 579},
	{14712, 14792, 580},
	{14792, 14793, 581},
	{14793, 14795, 582},
	{14795, 14827, 583},
	{14827, 14891, 584},
	{14891, 14892, 585},
	{14892, 14893, 586},
	{14893, 14894, 587},
	{14894, 14974, 588},
	{14974, 15054, 589},
	{15054, 15134, 590},
	{15134, 15140, 591},
	{15140, 15146, 592},
	{15146, 15152, 593},
	{15152, 15153, 594},
	{15153, 15156, 595},
	{15156, 15157, 596},
	{15157, 15158, 597},
	{15158, 15159, 598},
	{15159, 15160, 599},
	{15160, 15161, 600},
	{15161, 15162, 601},
	{15162, 15163, 602},
	{15163, 15164, 603},
	{15164, 15165, 604},
	{15165, 15166, 605},
	{15166, 15167, 606},
	{15167, 15168, 607},
	{15168, 15169, 608},
	{15169, 15170, 609},
	{15170, 15171, 610},
	{15171, 15172, 611},
	{15172, 15173, 612},
	{15173, 15174, 613},
	{15174, 15175, 614},
	{15175, 15176, 615},
	{15176, 15182, 616},
	{15182, 15262, 617},
	{15262, 15586, 618},
	{15586, 15587, 619},
	{15587, 15589, 620},
	{15589, 15591, 621},
	{15591, 15593, 622},
	{15593, 15595, 623},
	{15595, 15597, 624},
	{15597, 15599, 625},
	{15599, 15615, 626},
	{15615, 15631, 627},
	{15631, 15647, 628},
	{15647, 15663, 629},
	{15663, 15679, 630},
	{15679, 15695, 631},
	{15695, 15711, 632},
	{15711, 15727, 633},
	{15727, 15743, 634},
	{15743, 15759, 635},
	{15759, 15775, 636},
	{15775, 15791, 637},
	{15791, 15807, 638},
	{15807, 15823, 639},
	{15823, 15839, 640},
	{15839, 15855, 641},
	{15855, 15859, 642},
	{15859, 15863, 643},
	{15863, 15867, 644},
	{15867, 15871, 645},
	{15871, 15875, 646},
	{15875, 15879, 647},
	{15879, 15883, 648},
	{15883, 15887, 649},
	{15887, 15891, 650},
	{15891, 15895, 651},
	{15895, 15899, 652},
	{15899, 15903, 653},
	{15903, 15907, 654},
	{15907, 15911, 655},
	{15911, 15915, 656},
	{15915, 15919, 657},
	{15919, 15920, 658},
	{15920, 15921, 659},
	{15921, 15922, 660},
	{15922, 16002, 661},
	{16002, 16008, 662},
	{16008, 16014, 663},
	{16014, 16020, 664},
	{16020, 16026, 665},
	{16026, 16032, 666},
	{16032, 16038, 667},
	{16038, 16044, 668},
	{16044, 16050, 669},
	{16050, 16056, 670},
	{16056, 16062, 671},
	{16062, 16068, 672},
	{16068, 16074, 673},
	{16074, 16080, 674},
	{16080, 16086, 675},
	{16086, 16092, 676},
	{16092, 16098, 677},
	{16098, 16104, 678},
	{16104, 16110, 679},
	{16110, 16116, 680},
	{16116, 16122, 681},
	{16122, 16128, 682},
	{16128, 16134, 683},
	{16134, 16140, 684},
	{16140, 16146, 685},
	{16146, 16147, 686},
	{16147, 16153, 687},
	{16153, 16154, 688},
	{16154, 16155, 689},
	{16155, 16156, 690},
	{16156, 16188, 691},
	{16188, 16220, 692},
	{16220, 16252, 693},
	{16252, 16284, 694},
	{16284, 16316, 695},
	{16316, 16348, 696},
	{16348, 16380, 697},
	{16380, 16412, 698},
	{16412, 16444, 699},
	{16444, 16476, 700},
	{16476, 16508, 701},
	{16508, 16540, 702},
	{16540, 16572, 703},
	{16572, 16604, 704},
	{16604, 16636, 705},
	{16636, 16668, 706},
	{16668, 16700, 707},
	{16700, 16732, 708},
	{16732, 16764, 709},
	{16764, 16796, 710},
	{16796, 16860, 711},
	{16860, 16924, 712},
	{16924, 16988, 713},
	{16988, 17052, 714},
	{17052, 17116, 715},
	{17116, 17180, 716},
	{17180, 17244, 717},
	{17244, 17308, 718},
	{17308, 17372, 719},
	{17372, 17436, 720},
	{17436, 17442, 721},
	{17442, 17506, 722},
	{17506, 17512, 723},
	{17512, 17513, 724},
	{17513, 17519, 725},
	{17519, 17522, 726},
	{17522, 17602, 727},
	{17602, 17603, 728},
	{17603, 17605, 729},
	{17605, 17615, 730},
	{17615, 17617, 731},
	{17617, 17621, 732},
	{17621, 17622, 733},
	{17622, 17623, 734},
	{17623, 17635, 735},
	{17635, 17647, 736},
	{17647, 17651, 737},
	{17651, 17655, 738},
	{17655, 17656, 739},
	{17656, 17657, 740},
	{17657, 17658, 741},
	{17658, 17661, 742},
	{17661, 17662, 743},
	{17662, 17674, 744},
	{17674, 17680, 745},
	{17680, 17686, 746},
	{17686, 17692, 747},
	{17692, 17698, 748},
	{17698, 17704, 749},
	{17704, 17710, 750},
	{17710, 17716, 751},
	{17716, 17722, 752},
	{17722, 17728, 753},
	{17728, 17734, 754},
	{17734, 17740, 755},
	{17740, 17746, 756},
	{17746, 17752, 757},
	{17752, 17758, 758},
	{17758, 17764, 759},
	{17764, 17770, 760},
	{17770, 17776, 761},
	{17776, 17780, 762},
	{17780, 17784, 763},
	{17784, 17788, 764},
	{17788, 17792, 765},
	{17792, 17796, 766},
	{17796, 17800, 767},
	{17800, 17804, 768},
	{17804, 17808, 769},
	{17808, 17812, 770},
	{17812, 17816, 771},
	{17816, 17820, 772},
	{17820, 17824, 773},
	{17824, 17828, 774},
	{17828, 17832, 775},
	{17832, 17836, 776},
	{17836, 17840, 777},
	{17840, 17841, 778},
	{17841, 17842, 779},
	{17842, 17843, 780},
	{17843, 17844, 781},
	{17844, 17845, 782},
	{17845, 17846, 783},
	{17846, 17847, 784},
	{17847, 17848, 785},
	{17848, 17849, 786},
	{17849, 17850, 787},
	{17850, 17851, 788},
	{17851, 17852, 789},
	{17852, 17853, 790},
	{17853, 17854, 791},
	{17854, 17855, 792},
	{17855, 17856, 793},
	{17856, 17936, 794},
	{17936, 18016, 795},
	{18016, 18096, 796},
	{18096, 18176, 797},
	{18176, 18256, 798},
	{18256, 18336, 799},
	{18336, 18416, 800},
	{18416, 18496, 801},
	{18496, 18576, 802},
	{18576, 18656, 803},
	{18656, 18736, 804},
	{18736, 18816, 805},
	{18816, 18896, 806},
	{18896, 18976, 807},
	{18976, 19056, 808},
	{19056, 19136, 809},
	{19136, 19142, 810},
	{19142, 19148, 811},
	{19148, 19154, 812},
	{19154, 19160, 813},
	{19160, 19166, 814},
	{19166, 19172, 815},
	{19172, 19178, 816},
	{19178, 19184, 817},
	{19184, 19190, 818},
	{19190, 19196, 819},
	{19196, 19202, 820},
	{19202, 19208, 821},
	{19208, 19214, 822},
	{19214, 19220, 823},
	{19220, 19226, 824},
	{19226, 19232, 825},
	{19232, 19233, 826},
	{19233, 19234, 827},
	{19234, 19235, 828},
	{19235, 19236, 829},
	{19236, 19237, 830},
	{19237, 19238, 831},
	{19238, 19239, 832},
	{19239, 19240, 833},
	{19240, 19241, 834},
	{19241, 19242, 835},
	{19242, 19243, 836},
	{19243, 19244, 837},
	{19244, 19245, 838},
	{19245, 19246, 839},
	{19246, 19247, 840},
	{19247, 19248, 841},
	{19248, 19274, 842},
	{19274, 19275, 843},
	{19275, 19276, 844},
	{19276, 19288, 845},
	{19288, 19291, 846},
	{19291, 19323, 847},
	{19323, 19324, 848},
	{19324, 19325, 849},
	{19325, 19326, 850},
	{19326, 19327, 851},
	{19327, 19328, 852},
	{19328, 19329, 853},
	{19329, 19330, 854},
	{19330, 19331, 855},
	{19331, 19332, 856},
	{19332, 19333, 857},
	{19333, 19335, 858},
	{19335, 19337, 859},
	{19337, 19339, 860},
	{19339, 19341, 861},
	{19341, 19343, 862},
	{19343, 19345, 863},
	{19345, 19347, 864},
	{19347, 19349, 865},
	{19349, 19351, 866},
	{19351, 19353, 867},
	{19353, 19355, 868},
	{19355, 19357, 869},
	{19357, 19359, 870},
	{19359, 19361, 871},
	{19361, 19363, 872},
	{19363, 19365, 873},
	{19365, 19367, 874},
	{19367, 19369, 875},
	{19369, 19371, 876},
	{19371, 19373, 877},
	{19373, 19381, 878},
	{19381, 19389, 879},
	{19389, 19397, 880},
	{19397, 19405, 881},
	{19405, 19413, 882},
	{19413, 19421, 883},
	{19421, 19429, 884},
	{19429, 19437, 885},
	{19437, 19445, 886},
	{19445, 19453, 887},
	{19453, 19461, 888},
	{19461, 19462, 889},
	{19462, 19464, 890},
	{19464, 19465, 891},
	{19465, 19477, 892},
	{19477, 19478, 893},
	{19478, 19479, 894},
	{19479, 19480, 895},
	{19480, 19482, 896},
	{19482, 19562, 897},
	{19562, 19642, 898},
	{19642, 19722, 899},
	{19722, 19802, 900},
	{19802, 19882, 901},
	{19882, 19962, 902},
	{19962, 20042, 903},
	{20042, 20122, 904},
	{20122, 20202, 905},
	{20202, 20282, 906},
	{20282, 20362, 907},
	{20362, 20442, 908},
	{20442, 20522, 909},
	{20522, 20602, 910},
	{20602, 20608, 911},
	{20608, 20614, 912},
	{20614, 20620, 913},
	{20620, 20626, 914},
	{20626, 20632, 915},
	{20632, 20638, 916},
	{20638, 20644, 917},
	{20644, 20650, 918},
	{20650, 20656, 919},
	{20656, 20662, 920},
	{20662, 20668, 921},
	{20668, 20674, 922},
	{20674, 20680, 923},
	{20680, 21004, 924},
	{21004, 21328, 925},
	{21328, 21652, 926},
	{21652, 21976, 927},
	{21976, 22300, 928},
	{22300, 22624, 929},
	{22624, 22948, 930},
	{22948, 23272, 931},
	{23272, 23596, 932},
	{23596, 23920, 933},
	{23920, 24244, 934},
	{24244, 24568, 935},
	{24568, 24892, 936},
	{24892, 24924, 937},
	{24924, 24928, 938},
	{24928, 24940, 939},
	{24940, 24948, 940},
	{24948, 24956, 941},
	{24956, 24957, 942},
	{24957, 24958, 943},
	{24958, 24970, 944},
	{24970, 24986, 945},
	{24986, 24987, 946},
	{24987, 24991, 947},
	{24991, 25023, 948},
	{25023, 25027, 949},
	{25027, 25031, 950},
	{25031, 25035, 951},
	{25035, 25039, 952},
	{25039, 25043, 953},
	{25043, 25047, 954},
	{25047, 25051, 955},
	{25051, 25055, 956},
	{25055, 25059, 957},
	{25059, 25063, 958},
	{25063, 25095, 959},
	{25095, 25127, 960},
	{25127, 25131, 961},
	{25131, 25134, 962},
	{25134, 25137, 963},
	{25137, 25140, 964},
	{25140, 25143, 965},
	{25143, 25144, 966},
	{25144, 25145, 967},
	{25145, 25146, 968},
	{25146, 25147, 969},
	{25147, 25148, 970},
	{25148, 25151, 971},
	{25151, 25154, 972},
	{25154, 25157, 973},
	{25157, 25160, 974},
	{25160, 25161, 975},
	{25161, 25162, 976},
	{25162, 25163, 977},
	{25163, 25189, 978},
	{25189, 25190, 979},
	{25190, 25216, 980},
	{25216, 25217, 981},
	{25217, 25218, 982},
	{25218, 25219, 983},
	{25219, 25220, 984},
	{25220, 25226, 985},
	{25226, 25232, 986},
	{25232, 25234, 987},
	{25234, 25236, 988},
	{25236, 25268, 989},
	{25268, 25300, 990},
	{25300, 25364, 991},
	{25364, 25428, 992},
	{25428, 25460, 993},
	{25460, 25492, 994},
	{25492, 25572, 995},
	{25572, 25652, 996},
	{25652, 25676, 997},
	{25676, 25700, 998},
	{25700, 25764, 999},
	{25764, 25828, 1000},
	{25828, 25860, 1001},
	{25860, 25892, 1002},
	{25892, 25900, 1003},
	{25900, 25908, 1004},
	{25908, 25912, 1005},
	{25912, 25924, 1006},
	{25924, 25928, 1007},
	{25928, 25929, 1008},
	{25929, 25938, 1009},
	{25938, 25954, 1010},
	{25954, 25978, 1011},
	{25978, 26002, 1012},
	{26002, 26003, 1013},
	{26003, 26004, 1014},
	{26004, 26005, 1015},
	{26005, 26006, 1016},
	{26006, 26007, 1017},
	{26007, 26012, 1018},
	{26012, 26013, 1019},
	{26013, 26014, 1020},
	{26014, 26015, 1021},
	{26015, 26016, 1022},
	{26016, 26017, 1023},
	{26017, 26018, 1024},
	{26018, 26098, 1025},
	{26098, 26422, 1026},
	{26422, 26428, 1027},
	{26428, 26429, 1028},
	{26429, 26430, 1029},
	{26430, 26431, 1030},
	{26431, 26432, 1031},
	{26432, 26438, 1032},
	{26438, 26518, 1033},
	{26518, 26842, 1034},
	{26842, 26843, 1035},
	{26843, 26923, 1036},
	{26923, 26929, 1037},
	{26929, 26931, 1038},
	{26931, 26955, 1039},
	{26955, 27279, 1040},
	{27279, 27280, 1041},
	{27280, 27281, 1042},
	{27281, 27282, 1043},
	{27282, 27298, 1044},
	{27298, 27314, 1045},
	{27314, 27330, 1046},
	{27330, 27346, 1047},
	{27346, 27362, 1048},
	{27362, 27378, 1049},
	{27378, 27394, 1050},
	{27394, 27410, 1051},
	{27410, 27426, 1052},
	{27426, 27442, 1053},
	{27442, 27458, 1054},
	{27458, 27474, 1055},
	{27474, 27490, 1056},
	{27490, 27506, 1057},
	{27506, 27522, 1058},
	{27522, 27538, 1059},
	{27538, 27554, 1060},
	{27554, 27556, 1061},
	{27556, 27558, 1062},
	{27558, 27560, 1063},
	{27560, 27562, 1064},
	{27562, 27564, 1065},
	{27564, 27566, 1066},
	{27566, 27568, 1067},
	{27568, 27570, 1068},
	{27570, 27572, 1069},
	{27572, 27574, 1070},
	{27574, 27576, 1071},
	{27576, 27578, 1072},
	{27578, 27580, 1073},
	{27580, 27582, 1074},
	{27582, 27584, 1075},
	{27584, 27586, 1076},
	{27586, 27588, 1077},
	{27588, 27589, 1078},
	{27589, 27601, 1079},
	{27601, 27602, 1080},
	{27602, 27614, 1081},
	{27614, 27626, 1082},
	{27626, 27638, 1083},
	{27638, 27650, 1084},
	{27650, 27651, 1085},
	{27651, 27657, 1086},
	{27657, 27737, 1087},
	{27737, 28061, 1088},
	{28061, 28062, 1089},
	{28062, 28068, 1090},
	{28068, 28148, 1091},
	{28148, 28472, 1092},
	{28472, 28473, 1093},
	{28473, 28474, 1094},
	{28474, 28480, 1095},
	{28480, 28560, 1096},
	{28560, 28884, 1097},
	{28884, 28885, 1098},
	{28885, 28886, 1099},
	{28886, 28891, 1100},
	{28891, 28897, 1101},
	{28897, 28977, 1102},
	{28977, 29301, 1103},
	{29301, 29302, 1104},
	{29302, 29308, 1105},
	{29308, 29388, 1106},
	{29388, 29712, 1107},
	{29712, 29713, 1108},
	{29713, 29719, 1109},
	{29719, 29799, 1110},
	{29799, 30123, 1111},
	{30123, 30124, 1112},
	{30124, 30125, 1113},
	{30125, 30131, 1114},
	{30131, 30211, 1115},
	{30211, 30535, 1116},
	{30535, 30536, 1117},
	{30536, 30542, 1118},
	{30542, 30622, 1119},
	{30622, 30946, 1120},
	{30946, 30947, 1121},
	{30947, 30953, 1122},
	{30953, 31033, 1123},
	{31033, 31357, 1124},
	{31357, 31358, 1125},
	{31358, 31359, 1126},
	{31359, 31362, 1127},
	{31362, 31368, 1128},
	{31368, 31448, 1129},
	{31448, 31772, 1130},
	{31772, 31773, 1131},
	{31773, 31779, 1132},
	{31779, 31859, 1133},
	{31859, 32183, 1134},
	{32183, 32184, 1135},
	{32184, 32190, 1136},
	{32190, 32270, 1137},
	{32270, 32594, 1138},
	{32594, 32595, 1139},
	{32595, 32596, 1140},
	{32596, 32692, 1141},
	{32692, 33076, 1142},
	{33076, 33077, 1143},
	{33077, 33205, 1144},
	{33205, 33207, 1145},
	{33207, 33215, 1146},
	{33215, 33216, 1147},
	{33216, 33217, 1148},
	{33217, 33218, 1149},
	{33218, 33219, 1150},
	{33219, 33220, 1151},
	{33220, 33221, 1152},
	{33221, 33222, 1153},
	{33222, 33223, 1154},
	{33223, 33224, 1155},
	{33224, 33225, 1156},
	{33225, 33226, 1157},
	{33226, 33227, 1158},
	{33227, 33228, 1159},
	{33228, 33229, 1160},
	{33229, 33230, 1161},
	{33230, 33231, 1162},
	{33231, 33232, 1163},
	{33232, 33233, 1164},
	{33233, 33234, 1165},
	{33234, 33235, 1166},
	{33235, 33236, 1167},
	{33236, 33237, 1168},
	{33237, 33238, 1169},
	{33238, 33239, 1170},
	{33239, 33240, 1171},
	{33240, 33241, 1172},
	{33241, 33242, 1173},
	{33242, 33322, 1174},
	{33322, 33402, 1175},
	{33402, 33482, 1176},
	{33482, 33562, 1177},
	{33562, 33642, 1178},
	{33642, 33722, 1179},
	{33722, 33802, 1180},
	{33802, 33882, 1181},
	{33882, 33888, 1182},
	{33888, 33894, 1183},
	{33894, 33900, 1184},
	{33900, 33906, 1185},
	{33906, 33912, 1186},
	{33912, 33918, 1187},
	{33918, 33924, 1188},
	{33924, 33930, 1189},
	{33930, 33994, 1190},
	{33994, 34058, 1191},
	{34058, 34122, 1192},
	{34122, 34186, 1193},
	{34186, 34250, 1194},
	{34250, 34314, 1195},
	{34314, 34378, 1196},
	{34378, 34442, 1197},
	{34442, 34506, 1198},
	{34506, 34570, 1199},
	{34570, 34634, 1200},
	{34634, 34698, 1201},
	{34698, 34762, 1202},
	{34762, 34826, 1203},
	{34826, 34890, 1204},
	{34890, 34954, 1205},
	{34954, 34956, 1206},
	{34956, 34958, 1207},
	{34958, 34960, 1208},
	{34960, 34962, 1209},
	{34962, 34964, 1210},
	{34964, 34966, 1211},
	{34966, 34968, 1212},
	{34968, 34970, 1213},
	{34970, 34974, 1214},
	{34974, 34978, 1215},
	{34978, 34982, 1216},
	{34982, 34986, 1217},
	{34986, 34990, 1218},
	{34990, 34994, 1219},
	{34994, 34998, 1220},
	{34998, 35002, 1221},
	{35002, 35026, 1222},
	{35026, 35050, 1223},
	{35050, 35074, 1224},
	{35074, 35098, 1225},
	{35098, 35122, 1226},
	{35122, 35146, 1227},
	{35146, 35170, 1228},
	{35170, 35194, 1229},
	{35194, 35226, 1230},
	{35226, 35258, 1231},
	{35258, 35290, 1232},
	{35290, 35322, 1233},
	{35322, 35354, 1234},
	{35354, 35386, 1235},
	{35386, 35418, 1236},
	{35418, 35450, 1237},
	{35450, 35474, 1238},
	{35474, 35498, 1239},
	{35498, 35522, 1240},
	{35522, 35546, 1241},
	{35546, 35570, 1242},
	{35570, 35594, 1243},
	{35594, 35618, 1244},
	{35618, 35642, 1245},
	{35642, 35643, 1246},
	{35643, 35683, 1247},
	{35683, 35703, 1248},
	{35703, 35723, 1249},
	{35723, 35775, 1250},
	{35775, 35777, 1251},
	{35777, 35778, 1252},
	{35778, 35779, 1253},
	{35779, 35780, 1254},
	{35780, 35781, 1255},
	{35781, 35797, 1256},
	{35797, 35813, 1257},
	{35813, 35829, 1258},
	{35829, 35830, 1259},
	{35830, 35862, 1260},
	{35862, 35870, 1261},
	{35870, 35886, 1262},
	{35886, 35888, 1263},
	{35888, 35889, 1264},
	{35889, 35890, 1265},
	{35890, 35893, 1266},
	{35893, 35894, 1267},
	{35894, 35974, 1268},
	{35974, 35980, 1269},
	{35980, 36304, 1270},
	{36304, 36305, 1271},
	{36305, 36385, 1272},
	{36385, 36391, 1273},
	{36391, 36715, 1274},
	{36715, 36716, 1275},
	{36716, 36796, 1276},
	{36796, 36802, 1277},
	{36802, 37126, 1278},
	{37126, 37127, 1279},
	{37127, 37207, 1280},
	{37207, 37213, 1281},
	{37213, 37537, 1282},
	{37537, 37538, 1283},
	{37538, 37539, 1284},
	{37539, 37540, 1285},
	{37540, 37543, 1286},
	{37543, 37544, 1287},
	{37544, 37545, 1288},
	{37545, 37546, 1289},
	{37546, 37547, 1290},
	{37547, 37548, 1291},
	{37548, 37549, 1292},
	{37549, 37552, 1293},
	{37552, 37555, 1294},
	{37555, 37558, 1295},
	{37558, 37559, 1296},
	{37559, 37560, 1297},
	{37560, 37576, 1298},
	{37576, 37624, 1299},
	{37624, 37636, 1300},
	{37636, 37668, 1301},
	{37668, 37670, 1302},
	{37670, 37671, 1303},
	{37671, 37833, 1304},
	{37833, 37835, 1305},
	{37835, 37836, 1306},
	{37836, 37837, 1307},
	{37837, 37838, 1308},
	{37838, 37839, 1309},
	{37839, 37840, 1310},
}

// blockEntityTypes maps each block with a block entity (BlockState.hasBlockEntity)
// to the block entity type whose valid blocks contain it.
var blockEntityTypes = map[int32]string{
	283:  "minecraft:hanging_sign",            // minecraft:acacia_hanging_sign
	223:  "minecraft:shelf",                   // minecraft:acacia_shelf
	257:  "minecraft:sign",                    // minecraft:acacia_sign
	296:  "minecraft:hanging_sign",            // minecraft:acacia_wall_hanging_sign
	272:  "minecraft:sign",                    // minecraft:acacia_wall_sign
	292:  "minecraft:hanging_sign",            // minecraft:bamboo_hanging_sign
	224:  "minecraft:shelf",                   // minecraft:bamboo_shelf
	264:  "minecraft:sign",                    // minecraft:bamboo_sign
	305:  "minecraft:hanging_sign",            // minecraft:bamboo_wall_hanging_sign
	279:  "minecraft:sign",                    // minecraft:bamboo_wall_sign
	939:  "minecraft:barrel",                  // minecraft:barrel
	463:  "minecraft:beacon",                  // minecraft:beacon
	1011: "minecraft:beehive",                 // minecraft:bee_nest
	1012: "minecraft:beehive",                 // minecraft:beehive
	948:  "minecraft:bell",                    // minecraft:bell
	282:  "minecraft:hanging_sign",            // minecraft:birch_hanging_sign
	225:  "minecraft:shelf",                   // minecraft:birch_shelf
	256:  "minecraft:sign",                    // minecraft:birch_sign
	295:  "minecraft:hanging_sign",            // minecraft:birch_wall_hanging_sign
	271:  "minecraft:sign",                    // minecraft:birch_wall_sign
	641:  "minecraft:banner",                  // minecraft:black_banner
	761:  "minecraft:shulker_box",             // minecraft:black_shulker_box
	657:  "minecraft:banner",                  // minecraft:black_wall_banner
	941:  "minecraft:blast_furnace",           // minecraft:blast_furnace
	637:  "minecraft:banner",                  // minecraft:blue_banner
	757:  "minecraft:shulker_box",             // minecraft:blue_shulker_box
	653:  "minecraft:banner",                  // minecraft:blue_wall_banner
	440:  "minecraft:brewing_stand",           // minecraft:brewing_stand
	638:  "minecraft:banner",                  // minecraft:brown_banner
	758:  "minecraft:shulker_box",             // minecraft:brown_shulker_box
	654:  "minecraft:banner",                  // minecraft:brown_wall_banner
	1142: "minecraft:calibrated_sculk_sensor", // minecraft:calibrated_sculk_sensor
	959:  "minecraft:campfire",                // minecraft:campfire
	736:  "minecraft:command_block",           // minecraft:chain_command_block
	284:  "minecraft:hanging_sign",            // minecraft:cherry_hanging_sign
	226:  "minecraft:shelf",                   // minecraft:cherry_shelf
	258:  "minecraft:sign",                    // minecraft:cherry_sign
	297:  "minecraft:hanging_sign",            // minecraft:cherry_wall_hanging_sign
	273:  "minecraft:sign",                    // minecraft:cherry_wall_sign
	245:  "minecraft:chest",                   // minecraft:chest
	222:  "minecraft:chiseled_bookshelf",      // minecraft:chiseled_bookshelf
	462:  "minecraft:command_block",           // minecraft:command_block
	530:  "minecraft:comparator",              // minecraft:comparator
	890:  "minecraft:conduit",                 // minecraft:conduit
	1222: "minecraft:chest",                   // minecraft:copper_chest
	1230: "minecraft:copper_golem_statue",     // minecraft:copper_golem_statue
	1299: "minecraft:crafter",                 // minecraft:crafter
	243:  "minecraft:creaking_heart",          // minecraft:creaking_heart
	518:  "minecraft:skull",                   // minecraft:creeper_head
	519:  "minecraft:skull",                   // minecraft:creeper_wall_head
	288:  "minecraft:hanging_sign",            // minecraft:crimson_hanging_sign
	227:  "minecraft:shelf",                   // minecraft:crimson_shelf
	1001: "minecraft:sign",                    // minecraft:crimson_sign
	303:  "minecraft:hanging_sign",            // minecraft:crimson_wall_hanging_sign
	1003: "minecraft:sign",                    // minecraft:crimson_wall_sign
	635:  "minecraft:banner",                  // minecraft:cyan_banner
	755:  "minecraft:shulker_box",             // minecraft:cyan_shulker_box
	651:  "minecraft:banner",                  // minecraft:cyan_wall_banner
	286:  "minecraft:hanging_sign",            // minecraft:dark_oak_hanging_sign
	228:  "minecraft:shelf",                   // minecraft:dark_oak_shelf
	260:  "minecraft:sign",                    // minecraft:dark_oak_sign
	299:  "minecraft:hanging_sign",            // minecraft:dark_oak_wall_hanging_sign
	275:  "minecraft:sign",                    // minecraft:dark_oak_wall_sign
	531:  "minecraft:daylight_detector",       // minecraft:daylight_detector
	1298: "minecraft:decorated_pot",           // minecraft:decorated_pot
	114:  "minecraft:dispenser",               // minecraft:dispenser
	520:  "minecraft:skull",                   // minecraft:dragon_head
	521:  "minecraft:skull",                   // minecraft:dragon_wall_head
	540:  "minecraft:dropper",                 // minecraft:dropper
	439:  "minecraft:enchanting_table",        // minecraft:enchanting_table
	734:  "minecraft:end_gateway",             // minecraft:end_gateway
	445:  "minecraft:end_portal",              // minecraft:end_portal
	455:  "minecraft:ender_chest",             // minecraft:ender_chest
	1223: "minecraft:chest",                   // minecraft:exposed_copper_chest
	1231: "minecraft:copper_golem_statue",     // minecraft:exposed_copper_golem_statue
	253:  "minecraft:furnace",                 // minecraft:furnace
	633:  "minecraft:banner",                  // minecraft:gray_banner
	753:  "minecraft:shulker_box",             // minecraft:gray_shulker_box
	649:  "minecraft:banner",                  // minecraft:gray_wall_banner
	639:  "minecraft:banner",                  // minecraft:green_banner
	759:  "minecraft:shulker_box",             // minecraft:green_shulker_box
	655:  "minecraft:banner",                  // minecraft:green_wall_banner
	534:  "minecraft:hopper",                  // minecraft:hopper
	1006: "minecraft:jigsaw",                  // minecraft:jigsaw
	336:  "minecraft:jukebox",                 // minecraft:jukebox
	285:  "minecraft:hanging_sign",            // minecraft:jungle_hanging_sign
	229:  "minecraft:shelf",                   // minecraft:jungle_shelf
	259:  "minecraft:sign",                    // minecraft:jungle_sign
	298:  "minecraft:hanging_sign",            // minecraft:jungle_wall_hanging_sign
	274:  "minecraft:sign",                    // minecraft:jungle_wall_sign
	945:  "minecraft:lectern",                 // minecraft:lectern
	629:  "minecraft:banner",                  // minecraft:light_blue_banner
	749:  "minecraft:shulker_box",             // minecraft:light_blue_shulker_box
	645:  "minecraft:banner",                  // minecraft:light_blue_wall_banner
	634:  "minecraft:banner",                  // minecraft:light_gray_banner
	754:  "minecraft:shulker_box",             // minecraft:light_gray_shulker_box
	650:  "minecraft:banner",                  // minecraft:light_gray_wall_banner
	631:  "minecraft:banner",                  // minecraft:lime_banner
	751:  "minecraft:shulker_box",             // minecraft:lime_shulker_box
	647:  "minecraft:banner",                  // minecraft:lime_wall_banner
	628:  "minecraft:banner",                  // minecraft:magenta_banner
	748:  "minecraft:shulker_box",             // minecraft:magenta_shulker_box
	644:  "minecraft:banner",                  // minecraft:magenta_wall_banner
	290:  "minecraft:hanging_sign",            // minecraft:mangrove_hanging_sign
	230:  "minecraft:shelf",                   // minecraft:mangrove_shelf
	262:  "minecraft:sign",                    // minecraft:mangrove_sign
	301:  "minecraft:hanging_sign",            // minecraft:mangrove_wall_hanging_sign
	277:  "minecraft:sign",                    // minecraft:mangrove_wall_sign
	199:  "minecraft:piston",                  // minecraft:moving_piston
	280:  "minecraft:hanging_sign",            // minecraft:oak_hanging_sign
	231:  "minecraft:shelf",                   // minecraft:oak_shelf
	254:  "minecraft:sign",                    // minecraft:oak_sign
	293:  "minecraft:hanging_sign",            // minecraft:oak_wall_hanging_sign
	269:  "minecraft:sign",                    // minecraft:oak_wall_sign
	627:  "minecraft:banner",                  // minecraft:orange_banner
	747:  "minecraft:shulker_box",             // minecraft:orange_shulker_box
	643:  "minecraft:banner",                  // minecraft:orange_wall_banner
	1225: "minecraft:chest",                   // minecraft:oxidized_copper_chest
	1233: "minecraft:copper_golem_statue",     // minecraft:oxidized_copper_golem_statue
	287:  "minecraft:hanging_sign",            // minecraft:pale_oak_hanging_sign
	232:  "minecraft:shelf",                   // minecraft:pale_oak_shelf
	261:  "minecraft:sign",                    // minecraft:pale_oak_sign
	300:  "minecraft:hanging_sign",            // minecraft:pale_oak_wall_hanging_sign
	276:  "minecraft:sign",                    // minecraft:pale_oak_wall_sign
	522:  "minecraft:skull",                   // minecraft:piglin_head
	523:  "minecraft:skull",                   // minecraft:piglin_wall_head
	632:  "minecraft:banner",                  // minecraft:pink_banner
	752:  "minecraft:shulker_box",             // minecraft:pink_shulker_box
	648:  "minecraft:banner",                  // minecraft:pink_wall_banner
	516:  "minecraft:skull",                   // minecraft:player_head
	517:  "minecraft:skull",                   // minecraft:player_wall_head
	291:  "minecraft:hanging_sign",            // minecraft:poplar_hanging_sign
	233:  "minecraft:shelf",                   // minecraft:poplar_shelf
	263:  "minecraft:sign",                    // minecraft:poplar_sign
	302:  "minecraft:hanging_sign",            // minecraft:poplar_wall_hanging_sign
	278:  "minecraft:sign",                    // minecraft:poplar_wall_sign
	1100: "minecraft:potent_sulfur",           // minecraft:potent_sulfur
	636:  "minecraft:banner",                  // minecraft:purple_banner
	756:  "minecraft:shulker_box",             // minecraft:purple_shulker_box
	652:  "minecraft:banner",                  // minecraft:purple_wall_banner
	640:  "minecraft:banner",                  // minecraft:red_banner
	760:  "minecraft:shulker_box",             // minecraft:red_shulker_box
	656:  "minecraft:banner",                  // minecraft:red_wall_banner
	735:  "minecraft:command_block",           // minecraft:repeating_command_block
	1145: "minecraft:sculk_catalyst",          // minecraft:sculk_catalyst
	1141: "minecraft:sculk_sensor",            // minecraft:sculk_sensor
	1146: "minecraft:sculk_shrieker",          // minecraft:sculk_shrieker
	745:  "minecraft:shulker_box",             // minecraft:shulker_box
	510:  "minecraft:skull",                   // minecraft:skeleton_skull
	511:  "minecraft:skull",                   // minecraft:skeleton_wall_skull
	940:  "minecraft:smoker",                  // minecraft:smoker
	960:  "minecraft:campfire",                // minecraft:soul_campfire
	242:  "minecraft:mob_spawner",             // minecraft:spawner
	281:  "minecraft:hanging_sign",            // minecraft:spruce_hanging_sign
	234:  "minecraft:shelf",                   // minecraft:spruce_shelf
	255:  "minecraft:sign",                    // minecraft:spruce_sign
	294:  "minecraft:hanging_sign",            // minecraft:spruce_wall_hanging_sign
	270:  "minecraft:sign",                    // minecraft:spruce_wall_sign
	1005: "minecraft:structure_block",         // minecraft:structure_block
	43:   "minecraft:brushable_block",         // minecraft:suspicious_gravel
	40:   "minecraft:brushable_block",         // minecraft:suspicious_sand
	1007: "minecraft:test_block",              // minecraft:test_block
	1008: "minecraft:test_instance_block",     // minecraft:test_instance_block
	527:  "minecraft:trapped_chest",           // minecraft:trapped_chest
	1300: "minecraft:trial_spawner",           // minecraft:trial_spawner
	1301: "minecraft:vault",                   // minecraft:vault
	289:  "minecraft:hanging_sign",            // minecraft:warped_hanging_sign
	235:  "minecraft:shelf",                   // minecraft:warped_shelf
	1002: "minecraft:sign",                    // minecraft:warped_sign
	304:  "minecraft:hanging_sign",            // minecraft:warped_wall_hanging_sign
	1004: "minecraft:sign",                    // minecraft:warped_wall_sign
	1226: "minecraft:chest",                   // minecraft:waxed_copper_chest
	1234: "minecraft:copper_golem_statue",     // minecraft:waxed_copper_golem_statue
	1227: "minecraft:chest",                   // minecraft:waxed_exposed_copper_chest
	1235: "minecraft:copper_golem_statue",     // minecraft:waxed_exposed_copper_golem_statue
	1229: "minecraft:chest",                   // minecraft:waxed_oxidized_copper_chest
	1237: "minecraft:copper_golem_statue",     // minecraft:waxed_oxidized_copper_golem_statue
	1228: "minecraft:chest",                   // minecraft:waxed_weathered_copper_chest
	1236: "minecraft:copper_golem_statue",     // minecraft:waxed_weathered_copper_golem_statue
	1224: "minecraft:chest",                   // minecraft:weathered_copper_chest
	1232: "minecraft:copper_golem_statue",     // minecraft:weathered_copper_golem_statue
	626:  "minecraft:banner",                  // minecraft:white_banner
	746:  "minecraft:shulker_box",             // minecraft:white_shulker_box
	642:  "minecraft:banner",                  // minecraft:white_wall_banner
	512:  "minecraft:skull",                   // minecraft:wither_skeleton_skull
	513:  "minecraft:skull",                   // minecraft:wither_skeleton_wall_skull
	630:  "minecraft:banner",                  // minecraft:yellow_banner
	750:  "minecraft:shulker_box",             // minecraft:yellow_shulker_box
	646:  "minecraft:banner",                  // minecraft:yellow_wall_banner
	514:  "minecraft:skull",                   // minecraft:zombie_head
	515:  "minecraft:skull",                   // minecraft:zombie_wall_head
}

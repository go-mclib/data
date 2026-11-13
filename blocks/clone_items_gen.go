// Code generated for Minecraft 26.3 (Protocol 777); DO NOT EDIT.

package blocks

// CloneItemStack is BlockState.getCloneItemStack without a block entity
// (BlockBehaviour.getCloneItemStack and its overrides) as ItemStack.CODEC SNBT;
// "" for ItemStack.EMPTY. includeData is the creative pick with block data.
func CloneItemStack(stateID int32, includeData bool) string {
	if includeData {
		if item, ok := cloneItemsWithData[stateID]; ok {
			return item
		}
	}
	if item, ok := cloneItemStates[stateID]; ok {
		return item
	}
	blockID := StateBlockID(stateID)
	if item, ok := cloneItemBlocks[blockID]; ok {
		return item
	}
	return `{count:1,id:"` + Name(blockID) + `"}`
}

// BlockEntityComponentKeys are the saved fields BlockEntity.removeComponentsFromTag
// discards for a block entity type: the data its collected components carry.
func BlockEntityComponentKeys(blockEntityType string) []string {
	return blockEntityComponentKeys[blockEntityType]
}

// cloneItemBlocks lists the uniform clones that differ from {count:1,id:"<block>"}.
var cloneItemBlocks = map[int32]string{
	0:    "",                                                 // minecraft:air
	37:   "",                                                 // minecraft:water
	38:   "",                                                 // minecraft:lava
	148:  "{count:1,id:\"minecraft:seagrass\"}",              // minecraft:tall_seagrass
	199:  "",                                                 // minecraft:moving_piston
	239:  "{count:1,id:\"minecraft:torch\"}",                 // minecraft:wall_torch
	240:  "",                                                 // minecraft:fire
	241:  "",                                                 // minecraft:soul_fire
	246:  "{count:1,id:\"minecraft:redstone\"}",              // minecraft:redstone_wire
	251:  "{count:1,id:\"minecraft:wheat_seeds\"}",           // minecraft:wheat
	269:  "{count:1,id:\"minecraft:oak_sign\"}",              // minecraft:oak_wall_sign
	270:  "{count:1,id:\"minecraft:spruce_sign\"}",           // minecraft:spruce_wall_sign
	271:  "{count:1,id:\"minecraft:birch_sign\"}",            // minecraft:birch_wall_sign
	272:  "{count:1,id:\"minecraft:acacia_sign\"}",           // minecraft:acacia_wall_sign
	273:  "{count:1,id:\"minecraft:cherry_sign\"}",           // minecraft:cherry_wall_sign
	274:  "{count:1,id:\"minecraft:jungle_sign\"}",           // minecraft:jungle_wall_sign
	275:  "{count:1,id:\"minecraft:dark_oak_sign\"}",         // minecraft:dark_oak_wall_sign
	276:  "{count:1,id:\"minecraft:pale_oak_sign\"}",         // minecraft:pale_oak_wall_sign
	277:  "{count:1,id:\"minecraft:mangrove_sign\"}",         // minecraft:mangrove_wall_sign
	278:  "{count:1,id:\"minecraft:poplar_sign\"}",           // minecraft:poplar_wall_sign
	279:  "{count:1,id:\"minecraft:bamboo_sign\"}",           // minecraft:bamboo_wall_sign
	293:  "{count:1,id:\"minecraft:oak_hanging_sign\"}",      // minecraft:oak_wall_hanging_sign
	294:  "{count:1,id:\"minecraft:spruce_hanging_sign\"}",   // minecraft:spruce_wall_hanging_sign
	295:  "{count:1,id:\"minecraft:birch_hanging_sign\"}",    // minecraft:birch_wall_hanging_sign
	296:  "{count:1,id:\"minecraft:acacia_hanging_sign\"}",   // minecraft:acacia_wall_hanging_sign
	297:  "{count:1,id:\"minecraft:cherry_hanging_sign\"}",   // minecraft:cherry_wall_hanging_sign
	298:  "{count:1,id:\"minecraft:jungle_hanging_sign\"}",   // minecraft:jungle_wall_hanging_sign
	299:  "{count:1,id:\"minecraft:dark_oak_hanging_sign\"}", // minecraft:dark_oak_wall_hanging_sign
	300:  "{count:1,id:\"minecraft:pale_oak_hanging_sign\"}", // minecraft:pale_oak_wall_hanging_sign
	301:  "{count:1,id:\"minecraft:mangrove_hanging_sign\"}", // minecraft:mangrove_wall_hanging_sign
	302:  "{count:1,id:\"minecraft:poplar_hanging_sign\"}",   // minecraft:poplar_wall_hanging_sign
	303:  "{count:1,id:\"minecraft:crimson_hanging_sign\"}",  // minecraft:crimson_wall_hanging_sign
	304:  "{count:1,id:\"minecraft:warped_hanging_sign\"}",   // minecraft:warped_wall_hanging_sign
	305:  "{count:1,id:\"minecraft:bamboo_hanging_sign\"}",   // minecraft:bamboo_wall_hanging_sign
	323:  "{count:1,id:\"minecraft:redstone_torch\"}",        // minecraft:redstone_wall_torch
	340:  "{count:1,id:\"minecraft:soul_torch\"}",            // minecraft:soul_wall_torch
	342:  "{count:1,id:\"minecraft:copper_torch\"}",          // minecraft:copper_wall_torch
	344:  "",                                                 // minecraft:nether_portal
	412:  "{count:1,id:\"minecraft:pumpkin_seeds\"}",         // minecraft:attached_pumpkin_stem
	413:  "{count:1,id:\"minecraft:melon_seeds\"}",           // minecraft:attached_melon_stem
	414:  "{count:1,id:\"minecraft:pumpkin_seeds\"}",         // minecraft:pumpkin_stem
	415:  "{count:1,id:\"minecraft:melon_seeds\"}",           // minecraft:melon_stem
	438:  "{count:1,id:\"minecraft:cauldron\"}",              // minecraft:water_cauldron
	439:  "{count:1,id:\"minecraft:cauldron\"}",              // minecraft:lava_cauldron
	440:  "{count:1,id:\"minecraft:cauldron\"}",              // minecraft:powder_snow_cauldron
	441:  "",                                                 // minecraft:end_portal
	446:  "{count:1,id:\"minecraft:cocoa_beans\"}",           // minecraft:cocoa
	453:  "{count:1,id:\"minecraft:string\"}",                // minecraft:tripwire
	463:  "{count:1,id:\"minecraft:torchflower\"}",           // minecraft:potted_torchflower
	464:  "{count:1,id:\"minecraft:oak_sapling\"}",           // minecraft:potted_oak_sapling
	465:  "{count:1,id:\"minecraft:spruce_sapling\"}",        // minecraft:potted_spruce_sapling
	466:  "{count:1,id:\"minecraft:birch_sapling\"}",         // minecraft:potted_birch_sapling
	467:  "{count:1,id:\"minecraft:jungle_sapling\"}",        // minecraft:potted_jungle_sapling
	468:  "{count:1,id:\"minecraft:acacia_sapling\"}",        // minecraft:potted_acacia_sapling
	469:  "{count:1,id:\"minecraft:cherry_sapling\"}",        // minecraft:potted_cherry_sapling
	470:  "{count:1,id:\"minecraft:dark_oak_sapling\"}",      // minecraft:potted_dark_oak_sapling
	471:  "{count:1,id:\"minecraft:pale_oak_sapling\"}",      // minecraft:potted_pale_oak_sapling
	472:  "{count:1,id:\"minecraft:poplar_sapling\"}",        // minecraft:potted_poplar_sapling
	473:  "{count:1,id:\"minecraft:mangrove_propagule\"}",    // minecraft:potted_mangrove_propagule
	474:  "{count:1,id:\"minecraft:fern\"}",                  // minecraft:potted_fern
	475:  "{count:1,id:\"minecraft:dandelion\"}",             // minecraft:potted_dandelion
	476:  "{count:1,id:\"minecraft:golden_dandelion\"}",      // minecraft:potted_golden_dandelion
	477:  "{count:1,id:\"minecraft:poppy\"}",                 // minecraft:potted_poppy
	478:  "{count:1,id:\"minecraft:blue_orchid\"}",           // minecraft:potted_blue_orchid
	479:  "{count:1,id:\"minecraft:allium\"}",                // minecraft:potted_allium
	480:  "{count:1,id:\"minecraft:azure_bluet\"}",           // minecraft:potted_azure_bluet
	481:  "{count:1,id:\"minecraft:red_tulip\"}",             // minecraft:potted_red_tulip
	482:  "{count:1,id:\"minecraft:orange_tulip\"}",          // minecraft:potted_orange_tulip
	483:  "{count:1,id:\"minecraft:white_tulip\"}",           // minecraft:potted_white_tulip
	484:  "{count:1,id:\"minecraft:pink_tulip\"}",            // minecraft:potted_pink_tulip
	485:  "{count:1,id:\"minecraft:oxeye_daisy\"}",           // minecraft:potted_oxeye_daisy
	486:  "{count:1,id:\"minecraft:cornflower\"}",            // minecraft:potted_cornflower
	487:  "{count:1,id:\"minecraft:lily_of_the_valley\"}",    // minecraft:potted_lily_of_the_valley
	488:  "{count:1,id:\"minecraft:wither_rose\"}",           // minecraft:potted_wither_rose
	489:  "{count:1,id:\"minecraft:red_mushroom\"}",          // minecraft:potted_red_mushroom
	490:  "{count:1,id:\"minecraft:brown_mushroom\"}",        // minecraft:potted_brown_mushroom
	491:  "{count:1,id:\"minecraft:dead_bush\"}",             // minecraft:potted_dead_bush
	492:  "{count:1,id:\"minecraft:cactus\"}",                // minecraft:potted_cactus
	493:  "{count:1,id:\"minecraft:carrot\"}",                // minecraft:carrots
	494:  "{count:1,id:\"minecraft:potato\"}",                // minecraft:potatoes
	507:  "{count:1,id:\"minecraft:skeleton_skull\"}",        // minecraft:skeleton_wall_skull
	509:  "{count:1,id:\"minecraft:wither_skeleton_skull\"}", // minecraft:wither_skeleton_wall_skull
	511:  "{count:1,id:\"minecraft:zombie_head\"}",           // minecraft:zombie_wall_head
	513:  "{count:1,id:\"minecraft:player_head\"}",           // minecraft:player_wall_head
	515:  "{count:1,id:\"minecraft:creeper_head\"}",          // minecraft:creeper_wall_head
	517:  "{count:1,id:\"minecraft:dragon_head\"}",           // minecraft:dragon_wall_head
	519:  "{count:1,id:\"minecraft:piglin_head\"}",           // minecraft:piglin_wall_head
	633:  "{count:1,id:\"minecraft:white_banner\"}",          // minecraft:white_wall_banner
	634:  "{count:1,id:\"minecraft:orange_banner\"}",         // minecraft:orange_wall_banner
	635:  "{count:1,id:\"minecraft:magenta_banner\"}",        // minecraft:magenta_wall_banner
	636:  "{count:1,id:\"minecraft:light_blue_banner\"}",     // minecraft:light_blue_wall_banner
	637:  "{count:1,id:\"minecraft:yellow_banner\"}",         // minecraft:yellow_wall_banner
	638:  "{count:1,id:\"minecraft:lime_banner\"}",           // minecraft:lime_wall_banner
	639:  "{count:1,id:\"minecraft:pink_banner\"}",           // minecraft:pink_wall_banner
	640:  "{count:1,id:\"minecraft:gray_banner\"}",           // minecraft:gray_wall_banner
	641:  "{count:1,id:\"minecraft:light_gray_banner\"}",     // minecraft:light_gray_wall_banner
	642:  "{count:1,id:\"minecraft:cyan_banner\"}",           // minecraft:cyan_wall_banner
	643:  "{count:1,id:\"minecraft:purple_banner\"}",         // minecraft:purple_wall_banner
	644:  "{count:1,id:\"minecraft:blue_banner\"}",           // minecraft:blue_wall_banner
	645:  "{count:1,id:\"minecraft:brown_banner\"}",          // minecraft:brown_wall_banner
	646:  "{count:1,id:\"minecraft:green_banner\"}",          // minecraft:green_wall_banner
	647:  "{count:1,id:\"minecraft:red_banner\"}",            // minecraft:red_wall_banner
	648:  "{count:1,id:\"minecraft:black_banner\"}",          // minecraft:black_wall_banner
	720:  "{count:1,id:\"minecraft:torchflower_seeds\"}",     // minecraft:torchflower_crop
	721:  "{count:1,id:\"minecraft:pitcher_pod\"}",           // minecraft:pitcher_crop
	723:  "{count:1,id:\"minecraft:beetroot_seeds\"}",        // minecraft:beetroots
	725:  "",                                                 // minecraft:end_gateway
	728:  "",                                                 // minecraft:frosted_ice
	833:  "{count:1,id:\"minecraft:kelp\"}",                  // minecraft:kelp_plant
	868:  "{count:1,id:\"minecraft:dead_tube_coral_fan\"}",   // minecraft:dead_tube_coral_wall_fan
	869:  "{count:1,id:\"minecraft:dead_brain_coral_fan\"}",  // minecraft:dead_brain_coral_wall_fan
	870:  "{count:1,id:\"minecraft:dead_bubble_coral_fan\"}", // minecraft:dead_bubble_coral_wall_fan
	871:  "{count:1,id:\"minecraft:dead_fire_coral_fan\"}",   // minecraft:dead_fire_coral_wall_fan
	872:  "{count:1,id:\"minecraft:dead_horn_coral_fan\"}",   // minecraft:dead_horn_coral_wall_fan
	873:  "{count:1,id:\"minecraft:tube_coral_fan\"}",        // minecraft:tube_coral_wall_fan
	874:  "{count:1,id:\"minecraft:brain_coral_fan\"}",       // minecraft:brain_coral_wall_fan
	875:  "{count:1,id:\"minecraft:bubble_coral_fan\"}",      // minecraft:bubble_coral_wall_fan
	876:  "{count:1,id:\"minecraft:fire_coral_fan\"}",        // minecraft:fire_coral_wall_fan
	877:  "{count:1,id:\"minecraft:horn_coral_fan\"}",        // minecraft:horn_coral_wall_fan
	881:  "{count:1,id:\"minecraft:bamboo\"}",                // minecraft:bamboo_sapling
	883:  "{count:1,id:\"minecraft:bamboo\"}",                // minecraft:potted_bamboo
	884:  "",                                                 // minecraft:void_air
	885:  "",                                                 // minecraft:cave_air
	886:  "",                                                 // minecraft:bubble_column
	951:  "{count:1,id:\"minecraft:sweet_berries\"}",         // minecraft:sweet_berry_bush
	969:  "{count:1,id:\"minecraft:weeping_vines\"}",         // minecraft:weeping_vines_plant
	971:  "{count:1,id:\"minecraft:twisting_vines\"}",        // minecraft:twisting_vines_plant
	993:  "{count:1,id:\"minecraft:crimson_sign\"}",          // minecraft:crimson_wall_sign
	994:  "{count:1,id:\"minecraft:warped_sign\"}",           // minecraft:warped_wall_sign
	1009: "{count:1,id:\"minecraft:crimson_fungus\"}",        // minecraft:potted_crimson_fungus
	1010: "{count:1,id:\"minecraft:warped_fungus\"}",         // minecraft:potted_warped_fungus
	1011: "{count:1,id:\"minecraft:crimson_roots\"}",         // minecraft:potted_crimson_roots
	1012: "{count:1,id:\"minecraft:warped_roots\"}",          // minecraft:potted_warped_roots
	1051: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:candle_cake
	1052: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:white_candle_cake
	1053: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:orange_candle_cake
	1054: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:magenta_candle_cake
	1055: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:light_blue_candle_cake
	1056: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:yellow_candle_cake
	1057: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:lime_candle_cake
	1058: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:pink_candle_cake
	1059: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:gray_candle_cake
	1060: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:light_gray_candle_cake
	1061: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:cyan_candle_cake
	1062: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:purple_candle_cake
	1063: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:blue_candle_cake
	1064: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:brown_candle_cake
	1065: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:green_candle_cake
	1066: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:red_candle_cake
	1067: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:black_candle_cake
	1117: "{count:1,id:\"minecraft:powder_snow_bucket\"}",    // minecraft:powder_snow
	1225: "{count:1,id:\"minecraft:glow_berries\"}",          // minecraft:cave_vines
	1226: "{count:1,id:\"minecraft:glow_berries\"}",          // minecraft:cave_vines_plant
	1236: "{count:1,id:\"minecraft:big_dripleaf\"}",          // minecraft:big_dripleaf_stem
	1266: "{count:1,id:\"minecraft:azalea\"}",                // minecraft:potted_azalea_bush
	1267: "{count:1,id:\"minecraft:flowering_azalea\"}",      // minecraft:potted_flowering_azalea_bush
	1283: "{count:1,id:\"minecraft:open_eyeblossom\"}",       // minecraft:potted_open_eyeblossom
	1284: "{count:1,id:\"minecraft:closed_eyeblossom\"}",     // minecraft:potted_closed_eyeblossom
}

// cloneItemStates lists the clones of blocks whose states differ.
var cloneItemStates = map[int32]string{
	2385:  "{count:1,id:\"minecraft:piston\"}",
	2386:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2387:  "{count:1,id:\"minecraft:piston\"}",
	2388:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2389:  "{count:1,id:\"minecraft:piston\"}",
	2390:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2391:  "{count:1,id:\"minecraft:piston\"}",
	2392:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2393:  "{count:1,id:\"minecraft:piston\"}",
	2394:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2395:  "{count:1,id:\"minecraft:piston\"}",
	2396:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2397:  "{count:1,id:\"minecraft:piston\"}",
	2398:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2399:  "{count:1,id:\"minecraft:piston\"}",
	2400:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2401:  "{count:1,id:\"minecraft:piston\"}",
	2402:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2403:  "{count:1,id:\"minecraft:piston\"}",
	2404:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2405:  "{count:1,id:\"minecraft:piston\"}",
	2406:  "{count:1,id:\"minecraft:sticky_piston\"}",
	2407:  "{count:1,id:\"minecraft:piston\"}",
	2408:  "{count:1,id:\"minecraft:sticky_piston\"}",
	14382: "{components:{\"minecraft:block_state\":{level:\"0\"}},count:1,id:\"minecraft:light\"}",
	14383: "{components:{\"minecraft:block_state\":{level:\"0\"}},count:1,id:\"minecraft:light\"}",
	14384: "{components:{\"minecraft:block_state\":{level:\"1\"}},count:1,id:\"minecraft:light\"}",
	14385: "{components:{\"minecraft:block_state\":{level:\"1\"}},count:1,id:\"minecraft:light\"}",
	14386: "{components:{\"minecraft:block_state\":{level:\"2\"}},count:1,id:\"minecraft:light\"}",
	14387: "{components:{\"minecraft:block_state\":{level:\"2\"}},count:1,id:\"minecraft:light\"}",
	14388: "{components:{\"minecraft:block_state\":{level:\"3\"}},count:1,id:\"minecraft:light\"}",
	14389: "{components:{\"minecraft:block_state\":{level:\"3\"}},count:1,id:\"minecraft:light\"}",
	14390: "{components:{\"minecraft:block_state\":{level:\"4\"}},count:1,id:\"minecraft:light\"}",
	14391: "{components:{\"minecraft:block_state\":{level:\"4\"}},count:1,id:\"minecraft:light\"}",
	14392: "{components:{\"minecraft:block_state\":{level:\"5\"}},count:1,id:\"minecraft:light\"}",
	14393: "{components:{\"minecraft:block_state\":{level:\"5\"}},count:1,id:\"minecraft:light\"}",
	14394: "{components:{\"minecraft:block_state\":{level:\"6\"}},count:1,id:\"minecraft:light\"}",
	14395: "{components:{\"minecraft:block_state\":{level:\"6\"}},count:1,id:\"minecraft:light\"}",
	14396: "{components:{\"minecraft:block_state\":{level:\"7\"}},count:1,id:\"minecraft:light\"}",
	14397: "{components:{\"minecraft:block_state\":{level:\"7\"}},count:1,id:\"minecraft:light\"}",
	14398: "{components:{\"minecraft:block_state\":{level:\"8\"}},count:1,id:\"minecraft:light\"}",
	14399: "{components:{\"minecraft:block_state\":{level:\"8\"}},count:1,id:\"minecraft:light\"}",
	14400: "{components:{\"minecraft:block_state\":{level:\"9\"}},count:1,id:\"minecraft:light\"}",
	14401: "{components:{\"minecraft:block_state\":{level:\"9\"}},count:1,id:\"minecraft:light\"}",
	14402: "{components:{\"minecraft:block_state\":{level:\"10\"}},count:1,id:\"minecraft:light\"}",
	14403: "{components:{\"minecraft:block_state\":{level:\"10\"}},count:1,id:\"minecraft:light\"}",
	14404: "{components:{\"minecraft:block_state\":{level:\"11\"}},count:1,id:\"minecraft:light\"}",
	14405: "{components:{\"minecraft:block_state\":{level:\"11\"}},count:1,id:\"minecraft:light\"}",
	14406: "{components:{\"minecraft:block_state\":{level:\"12\"}},count:1,id:\"minecraft:light\"}",
	14407: "{components:{\"minecraft:block_state\":{level:\"12\"}},count:1,id:\"minecraft:light\"}",
	14408: "{components:{\"minecraft:block_state\":{level:\"13\"}},count:1,id:\"minecraft:light\"}",
	14409: "{components:{\"minecraft:block_state\":{level:\"13\"}},count:1,id:\"minecraft:light\"}",
	14410: "{components:{\"minecraft:block_state\":{level:\"14\"}},count:1,id:\"minecraft:light\"}",
	14411: "{components:{\"minecraft:block_state\":{level:\"14\"}},count:1,id:\"minecraft:light\"}",
	14412: "{count:1,id:\"minecraft:light\"}",
	14413: "{count:1,id:\"minecraft:light\"}",
	25095: "{count:1,id:\"minecraft:test_block\"}",
	25096: "{components:{\"minecraft:block_state\":{mode:\"log\"}},count:1,id:\"minecraft:test_block\"}",
	25097: "{components:{\"minecraft:block_state\":{mode:\"fail\"}},count:1,id:\"minecraft:test_block\"}",
	25098: "{components:{\"minecraft:block_state\":{mode:\"accept\"}},count:1,id:\"minecraft:test_block\"}",
}

// cloneItemsWithData lists the includeData clones that differ from the plain ones.
var cloneItemsWithData = map[int32]string{
	25126: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:bee_nest\"}",
	25127: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:bee_nest\"}",
	25128: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:bee_nest\"}",
	25129: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:bee_nest\"}",
	25130: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:bee_nest\"}",
	25132: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:bee_nest\"}",
	25133: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:bee_nest\"}",
	25134: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:bee_nest\"}",
	25135: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:bee_nest\"}",
	25136: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:bee_nest\"}",
	25138: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:bee_nest\"}",
	25139: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:bee_nest\"}",
	25140: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:bee_nest\"}",
	25141: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:bee_nest\"}",
	25142: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:bee_nest\"}",
	25144: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:bee_nest\"}",
	25145: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:bee_nest\"}",
	25146: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:bee_nest\"}",
	25147: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:bee_nest\"}",
	25148: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:bee_nest\"}",
	25150: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:beehive\"}",
	25151: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:beehive\"}",
	25152: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:beehive\"}",
	25153: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:beehive\"}",
	25154: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:beehive\"}",
	25156: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:beehive\"}",
	25157: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:beehive\"}",
	25158: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:beehive\"}",
	25159: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:beehive\"}",
	25160: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:beehive\"}",
	25162: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:beehive\"}",
	25163: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:beehive\"}",
	25164: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:beehive\"}",
	25165: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:beehive\"}",
	25166: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:beehive\"}",
	25168: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:beehive\"}",
	25169: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:beehive\"}",
	25170: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:beehive\"}",
	25171: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:beehive\"}",
	25172: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:beehive\"}",
}

var blockEntityComponentKeys = map[string][]string{
	"minecraft:banner":             {"patterns", "CustomName"},
	"minecraft:barrel":             {"CustomName", "lock", "Items", "LootTable", "LootTableSeed"},
	"minecraft:beacon":             {"CustomName", "lock"},
	"minecraft:beehive":            {"bees"},
	"minecraft:blast_furnace":      {"CustomName", "lock", "Items"},
	"minecraft:brewing_stand":      {"CustomName", "lock", "Items"},
	"minecraft:campfire":           {"Items"},
	"minecraft:chest":              {"CustomName", "lock", "Items", "LootTable", "LootTableSeed"},
	"minecraft:chiseled_bookshelf": {"Items"},
	"minecraft:command_block":      {"CustomName", "conditionMet", "powered"},
	"minecraft:crafter":            {"CustomName", "lock", "Items", "LootTable", "LootTableSeed"},
	"minecraft:decorated_pot":      {"sherds", "item"},
	"minecraft:dispenser":          {"CustomName", "lock", "Items", "LootTable", "LootTableSeed"},
	"minecraft:dropper":            {"CustomName", "lock", "Items", "LootTable", "LootTableSeed"},
	"minecraft:enchanting_table":   {"CustomName"},
	"minecraft:furnace":            {"CustomName", "lock", "Items"},
	"minecraft:hanging_sign":       {"front_text", "back_text", "is_waxed"},
	"minecraft:hopper":             {"CustomName", "lock", "Items", "LootTable", "LootTableSeed"},
	"minecraft:shelf":              {"Items"},
	"minecraft:shulker_box":        {"CustomName", "lock", "Items", "LootTable", "LootTableSeed"},
	"minecraft:sign":               {"front_text", "back_text", "is_waxed"},
	"minecraft:skull":              {"profile", "note_block_sound", "custom_name"},
	"minecraft:smoker":             {"CustomName", "lock", "Items"},
	"minecraft:trapped_chest":      {"CustomName", "lock", "Items", "LootTable", "LootTableSeed"},
}

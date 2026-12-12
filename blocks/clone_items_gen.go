// Code generated for Minecraft 26.4 (Protocol 778); DO NOT EDIT.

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
	344:  "{count:1,id:\"minecraft:soul_torch\"}",            // minecraft:soul_wall_torch
	346:  "{count:1,id:\"minecraft:copper_torch\"}",          // minecraft:copper_wall_torch
	348:  "",                                                 // minecraft:nether_portal
	416:  "{count:1,id:\"minecraft:pumpkin_seeds\"}",         // minecraft:attached_pumpkin_stem
	417:  "{count:1,id:\"minecraft:melon_seeds\"}",           // minecraft:attached_melon_stem
	418:  "{count:1,id:\"minecraft:pumpkin_seeds\"}",         // minecraft:pumpkin_stem
	419:  "{count:1,id:\"minecraft:melon_seeds\"}",           // minecraft:melon_stem
	442:  "{count:1,id:\"minecraft:cauldron\"}",              // minecraft:water_cauldron
	443:  "{count:1,id:\"minecraft:cauldron\"}",              // minecraft:lava_cauldron
	444:  "{count:1,id:\"minecraft:cauldron\"}",              // minecraft:powder_snow_cauldron
	445:  "",                                                 // minecraft:end_portal
	450:  "{count:1,id:\"minecraft:cocoa_beans\"}",           // minecraft:cocoa
	457:  "{count:1,id:\"minecraft:string\"}",                // minecraft:tripwire
	467:  "{count:1,id:\"minecraft:torchflower\"}",           // minecraft:potted_torchflower
	468:  "{count:1,id:\"minecraft:oak_sapling\"}",           // minecraft:potted_oak_sapling
	469:  "{count:1,id:\"minecraft:spruce_sapling\"}",        // minecraft:potted_spruce_sapling
	470:  "{count:1,id:\"minecraft:birch_sapling\"}",         // minecraft:potted_birch_sapling
	471:  "{count:1,id:\"minecraft:jungle_sapling\"}",        // minecraft:potted_jungle_sapling
	472:  "{count:1,id:\"minecraft:acacia_sapling\"}",        // minecraft:potted_acacia_sapling
	473:  "{count:1,id:\"minecraft:cherry_sapling\"}",        // minecraft:potted_cherry_sapling
	474:  "{count:1,id:\"minecraft:dark_oak_sapling\"}",      // minecraft:potted_dark_oak_sapling
	475:  "{count:1,id:\"minecraft:pale_oak_sapling\"}",      // minecraft:potted_pale_oak_sapling
	476:  "{count:1,id:\"minecraft:poplar_sapling\"}",        // minecraft:potted_poplar_sapling
	477:  "{count:1,id:\"minecraft:mangrove_propagule\"}",    // minecraft:potted_mangrove_propagule
	478:  "{count:1,id:\"minecraft:fern\"}",                  // minecraft:potted_fern
	479:  "{count:1,id:\"minecraft:dandelion\"}",             // minecraft:potted_dandelion
	480:  "{count:1,id:\"minecraft:golden_dandelion\"}",      // minecraft:potted_golden_dandelion
	481:  "{count:1,id:\"minecraft:poppy\"}",                 // minecraft:potted_poppy
	482:  "{count:1,id:\"minecraft:blue_orchid\"}",           // minecraft:potted_blue_orchid
	483:  "{count:1,id:\"minecraft:allium\"}",                // minecraft:potted_allium
	484:  "{count:1,id:\"minecraft:azure_bluet\"}",           // minecraft:potted_azure_bluet
	485:  "{count:1,id:\"minecraft:red_tulip\"}",             // minecraft:potted_red_tulip
	486:  "{count:1,id:\"minecraft:orange_tulip\"}",          // minecraft:potted_orange_tulip
	487:  "{count:1,id:\"minecraft:white_tulip\"}",           // minecraft:potted_white_tulip
	488:  "{count:1,id:\"minecraft:pink_tulip\"}",            // minecraft:potted_pink_tulip
	489:  "{count:1,id:\"minecraft:oxeye_daisy\"}",           // minecraft:potted_oxeye_daisy
	490:  "{count:1,id:\"minecraft:cornflower\"}",            // minecraft:potted_cornflower
	491:  "{count:1,id:\"minecraft:lily_of_the_valley\"}",    // minecraft:potted_lily_of_the_valley
	492:  "{count:1,id:\"minecraft:wither_rose\"}",           // minecraft:potted_wither_rose
	493:  "{count:1,id:\"minecraft:red_mushroom\"}",          // minecraft:potted_red_mushroom
	494:  "{count:1,id:\"minecraft:brown_mushroom\"}",        // minecraft:potted_brown_mushroom
	495:  "{count:1,id:\"minecraft:dead_bush\"}",             // minecraft:potted_dead_bush
	496:  "{count:1,id:\"minecraft:cactus\"}",                // minecraft:potted_cactus
	497:  "{count:1,id:\"minecraft:carrot\"}",                // minecraft:carrots
	498:  "{count:1,id:\"minecraft:potato\"}",                // minecraft:potatoes
	511:  "{count:1,id:\"minecraft:skeleton_skull\"}",        // minecraft:skeleton_wall_skull
	513:  "{count:1,id:\"minecraft:wither_skeleton_skull\"}", // minecraft:wither_skeleton_wall_skull
	515:  "{count:1,id:\"minecraft:zombie_head\"}",           // minecraft:zombie_wall_head
	517:  "{count:1,id:\"minecraft:player_head\"}",           // minecraft:player_wall_head
	519:  "{count:1,id:\"minecraft:creeper_head\"}",          // minecraft:creeper_wall_head
	521:  "{count:1,id:\"minecraft:dragon_head\"}",           // minecraft:dragon_wall_head
	523:  "{count:1,id:\"minecraft:piglin_head\"}",           // minecraft:piglin_wall_head
	642:  "{count:1,id:\"minecraft:white_banner\"}",          // minecraft:white_wall_banner
	643:  "{count:1,id:\"minecraft:orange_banner\"}",         // minecraft:orange_wall_banner
	644:  "{count:1,id:\"minecraft:magenta_banner\"}",        // minecraft:magenta_wall_banner
	645:  "{count:1,id:\"minecraft:light_blue_banner\"}",     // minecraft:light_blue_wall_banner
	646:  "{count:1,id:\"minecraft:yellow_banner\"}",         // minecraft:yellow_wall_banner
	647:  "{count:1,id:\"minecraft:lime_banner\"}",           // minecraft:lime_wall_banner
	648:  "{count:1,id:\"minecraft:pink_banner\"}",           // minecraft:pink_wall_banner
	649:  "{count:1,id:\"minecraft:gray_banner\"}",           // minecraft:gray_wall_banner
	650:  "{count:1,id:\"minecraft:light_gray_banner\"}",     // minecraft:light_gray_wall_banner
	651:  "{count:1,id:\"minecraft:cyan_banner\"}",           // minecraft:cyan_wall_banner
	652:  "{count:1,id:\"minecraft:purple_banner\"}",         // minecraft:purple_wall_banner
	653:  "{count:1,id:\"minecraft:blue_banner\"}",           // minecraft:blue_wall_banner
	654:  "{count:1,id:\"minecraft:brown_banner\"}",          // minecraft:brown_wall_banner
	655:  "{count:1,id:\"minecraft:green_banner\"}",          // minecraft:green_wall_banner
	656:  "{count:1,id:\"minecraft:red_banner\"}",            // minecraft:red_wall_banner
	657:  "{count:1,id:\"minecraft:black_banner\"}",          // minecraft:black_wall_banner
	729:  "{count:1,id:\"minecraft:torchflower_seeds\"}",     // minecraft:torchflower_crop
	730:  "{count:1,id:\"minecraft:pitcher_pod\"}",           // minecraft:pitcher_crop
	732:  "{count:1,id:\"minecraft:beetroot_seeds\"}",        // minecraft:beetroots
	734:  "",                                                 // minecraft:end_gateway
	737:  "",                                                 // minecraft:frosted_ice
	843:  "{count:1,id:\"minecraft:kelp\"}",                  // minecraft:kelp_plant
	878:  "{count:1,id:\"minecraft:dead_tube_coral_fan\"}",   // minecraft:dead_tube_coral_wall_fan
	879:  "{count:1,id:\"minecraft:dead_brain_coral_fan\"}",  // minecraft:dead_brain_coral_wall_fan
	880:  "{count:1,id:\"minecraft:dead_bubble_coral_fan\"}", // minecraft:dead_bubble_coral_wall_fan
	881:  "{count:1,id:\"minecraft:dead_fire_coral_fan\"}",   // minecraft:dead_fire_coral_wall_fan
	882:  "{count:1,id:\"minecraft:dead_horn_coral_fan\"}",   // minecraft:dead_horn_coral_wall_fan
	883:  "{count:1,id:\"minecraft:tube_coral_fan\"}",        // minecraft:tube_coral_wall_fan
	884:  "{count:1,id:\"minecraft:brain_coral_fan\"}",       // minecraft:brain_coral_wall_fan
	885:  "{count:1,id:\"minecraft:bubble_coral_fan\"}",      // minecraft:bubble_coral_wall_fan
	886:  "{count:1,id:\"minecraft:fire_coral_fan\"}",        // minecraft:fire_coral_wall_fan
	887:  "{count:1,id:\"minecraft:horn_coral_fan\"}",        // minecraft:horn_coral_wall_fan
	891:  "{count:1,id:\"minecraft:bamboo\"}",                // minecraft:bamboo_sapling
	893:  "{count:1,id:\"minecraft:bamboo\"}",                // minecraft:potted_bamboo
	894:  "",                                                 // minecraft:void_air
	895:  "",                                                 // minecraft:cave_air
	896:  "",                                                 // minecraft:bubble_column
	961:  "{count:1,id:\"minecraft:sweet_berries\"}",         // minecraft:sweet_berry_bush
	979:  "{count:1,id:\"minecraft:weeping_vines\"}",         // minecraft:weeping_vines_plant
	981:  "{count:1,id:\"minecraft:twisting_vines\"}",        // minecraft:twisting_vines_plant
	1003: "{count:1,id:\"minecraft:crimson_sign\"}",          // minecraft:crimson_wall_sign
	1004: "{count:1,id:\"minecraft:warped_sign\"}",           // minecraft:warped_wall_sign
	1019: "{count:1,id:\"minecraft:crimson_fungus\"}",        // minecraft:potted_crimson_fungus
	1020: "{count:1,id:\"minecraft:warped_fungus\"}",         // minecraft:potted_warped_fungus
	1021: "{count:1,id:\"minecraft:crimson_roots\"}",         // minecraft:potted_crimson_roots
	1022: "{count:1,id:\"minecraft:warped_roots\"}",          // minecraft:potted_warped_roots
	1061: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:candle_cake
	1062: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:white_candle_cake
	1063: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:orange_candle_cake
	1064: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:magenta_candle_cake
	1065: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:light_blue_candle_cake
	1066: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:yellow_candle_cake
	1067: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:lime_candle_cake
	1068: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:pink_candle_cake
	1069: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:gray_candle_cake
	1070: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:light_gray_candle_cake
	1071: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:cyan_candle_cake
	1072: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:purple_candle_cake
	1073: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:blue_candle_cake
	1074: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:brown_candle_cake
	1075: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:green_candle_cake
	1076: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:red_candle_cake
	1077: "{count:1,id:\"minecraft:cake\"}",                  // minecraft:black_candle_cake
	1140: "{count:1,id:\"minecraft:powder_snow_bucket\"}",    // minecraft:powder_snow
	1250: "{count:1,id:\"minecraft:glow_berries\"}",          // minecraft:cave_vines
	1251: "{count:1,id:\"minecraft:glow_berries\"}",          // minecraft:cave_vines_plant
	1261: "{count:1,id:\"minecraft:big_dripleaf\"}",          // minecraft:big_dripleaf_stem
	1291: "{count:1,id:\"minecraft:azalea\"}",                // minecraft:potted_azalea_bush
	1292: "{count:1,id:\"minecraft:flowering_azalea\"}",      // minecraft:potted_flowering_azalea_bush
	1308: "{count:1,id:\"minecraft:open_eyeblossom\"}",       // minecraft:potted_open_eyeblossom
	1309: "{count:1,id:\"minecraft:closed_eyeblossom\"}",     // minecraft:potted_closed_eyeblossom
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
	14795: "{components:{\"minecraft:block_state\":{level:\"0\"}},count:1,id:\"minecraft:light\"}",
	14796: "{components:{\"minecraft:block_state\":{level:\"0\"}},count:1,id:\"minecraft:light\"}",
	14797: "{components:{\"minecraft:block_state\":{level:\"1\"}},count:1,id:\"minecraft:light\"}",
	14798: "{components:{\"minecraft:block_state\":{level:\"1\"}},count:1,id:\"minecraft:light\"}",
	14799: "{components:{\"minecraft:block_state\":{level:\"2\"}},count:1,id:\"minecraft:light\"}",
	14800: "{components:{\"minecraft:block_state\":{level:\"2\"}},count:1,id:\"minecraft:light\"}",
	14801: "{components:{\"minecraft:block_state\":{level:\"3\"}},count:1,id:\"minecraft:light\"}",
	14802: "{components:{\"minecraft:block_state\":{level:\"3\"}},count:1,id:\"minecraft:light\"}",
	14803: "{components:{\"minecraft:block_state\":{level:\"4\"}},count:1,id:\"minecraft:light\"}",
	14804: "{components:{\"minecraft:block_state\":{level:\"4\"}},count:1,id:\"minecraft:light\"}",
	14805: "{components:{\"minecraft:block_state\":{level:\"5\"}},count:1,id:\"minecraft:light\"}",
	14806: "{components:{\"minecraft:block_state\":{level:\"5\"}},count:1,id:\"minecraft:light\"}",
	14807: "{components:{\"minecraft:block_state\":{level:\"6\"}},count:1,id:\"minecraft:light\"}",
	14808: "{components:{\"minecraft:block_state\":{level:\"6\"}},count:1,id:\"minecraft:light\"}",
	14809: "{components:{\"minecraft:block_state\":{level:\"7\"}},count:1,id:\"minecraft:light\"}",
	14810: "{components:{\"minecraft:block_state\":{level:\"7\"}},count:1,id:\"minecraft:light\"}",
	14811: "{components:{\"minecraft:block_state\":{level:\"8\"}},count:1,id:\"minecraft:light\"}",
	14812: "{components:{\"minecraft:block_state\":{level:\"8\"}},count:1,id:\"minecraft:light\"}",
	14813: "{components:{\"minecraft:block_state\":{level:\"9\"}},count:1,id:\"minecraft:light\"}",
	14814: "{components:{\"minecraft:block_state\":{level:\"9\"}},count:1,id:\"minecraft:light\"}",
	14815: "{components:{\"minecraft:block_state\":{level:\"10\"}},count:1,id:\"minecraft:light\"}",
	14816: "{components:{\"minecraft:block_state\":{level:\"10\"}},count:1,id:\"minecraft:light\"}",
	14817: "{components:{\"minecraft:block_state\":{level:\"11\"}},count:1,id:\"minecraft:light\"}",
	14818: "{components:{\"minecraft:block_state\":{level:\"11\"}},count:1,id:\"minecraft:light\"}",
	14819: "{components:{\"minecraft:block_state\":{level:\"12\"}},count:1,id:\"minecraft:light\"}",
	14820: "{components:{\"minecraft:block_state\":{level:\"12\"}},count:1,id:\"minecraft:light\"}",
	14821: "{components:{\"minecraft:block_state\":{level:\"13\"}},count:1,id:\"minecraft:light\"}",
	14822: "{components:{\"minecraft:block_state\":{level:\"13\"}},count:1,id:\"minecraft:light\"}",
	14823: "{components:{\"minecraft:block_state\":{level:\"14\"}},count:1,id:\"minecraft:light\"}",
	14824: "{components:{\"minecraft:block_state\":{level:\"14\"}},count:1,id:\"minecraft:light\"}",
	14825: "{count:1,id:\"minecraft:light\"}",
	14826: "{count:1,id:\"minecraft:light\"}",
	25924: "{count:1,id:\"minecraft:test_block\"}",
	25925: "{components:{\"minecraft:block_state\":{mode:\"log\"}},count:1,id:\"minecraft:test_block\"}",
	25926: "{components:{\"minecraft:block_state\":{mode:\"fail\"}},count:1,id:\"minecraft:test_block\"}",
	25927: "{components:{\"minecraft:block_state\":{mode:\"accept\"}},count:1,id:\"minecraft:test_block\"}",
}

// cloneItemsWithData lists the includeData clones that differ from the plain ones.
var cloneItemsWithData = map[int32]string{
	25955: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:bee_nest\"}",
	25956: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:bee_nest\"}",
	25957: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:bee_nest\"}",
	25958: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:bee_nest\"}",
	25959: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:bee_nest\"}",
	25961: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:bee_nest\"}",
	25962: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:bee_nest\"}",
	25963: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:bee_nest\"}",
	25964: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:bee_nest\"}",
	25965: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:bee_nest\"}",
	25967: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:bee_nest\"}",
	25968: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:bee_nest\"}",
	25969: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:bee_nest\"}",
	25970: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:bee_nest\"}",
	25971: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:bee_nest\"}",
	25973: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:bee_nest\"}",
	25974: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:bee_nest\"}",
	25975: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:bee_nest\"}",
	25976: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:bee_nest\"}",
	25977: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:bee_nest\"}",
	25979: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:beehive\"}",
	25980: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:beehive\"}",
	25981: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:beehive\"}",
	25982: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:beehive\"}",
	25983: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:beehive\"}",
	25985: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:beehive\"}",
	25986: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:beehive\"}",
	25987: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:beehive\"}",
	25988: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:beehive\"}",
	25989: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:beehive\"}",
	25991: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:beehive\"}",
	25992: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:beehive\"}",
	25993: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:beehive\"}",
	25994: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:beehive\"}",
	25995: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:beehive\"}",
	25997: "{components:{\"minecraft:block_state\":{honey_level:\"1\"}},count:1,id:\"minecraft:beehive\"}",
	25998: "{components:{\"minecraft:block_state\":{honey_level:\"2\"}},count:1,id:\"minecraft:beehive\"}",
	25999: "{components:{\"minecraft:block_state\":{honey_level:\"3\"}},count:1,id:\"minecraft:beehive\"}",
	26000: "{components:{\"minecraft:block_state\":{honey_level:\"4\"}},count:1,id:\"minecraft:beehive\"}",
	26001: "{components:{\"minecraft:block_state\":{honey_level:\"5\"}},count:1,id:\"minecraft:beehive\"}",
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

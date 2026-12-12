package recipes_test

import (
	"testing"

	"github.com/go-mclib/data/recipes"
)

func TestGeneratedRecipeMetadata(t *testing.T) {
	var foundTransform, foundTrim bool
	for _, recipe := range recipes.SmithingRecipes {
		if recipe.Type == "minecraft:smithing_transform" && recipe.Result == "minecraft:netherite_sword" {
			foundTransform = true
		}
		if recipe.Type == "minecraft:smithing_trim" && recipe.Pattern == "minecraft:sentry" {
			foundTrim = true
		}
	}
	if !foundTransform || !foundTrim {
		t.Fatalf("smithing metadata: transform=%v trim=%v", foundTransform, foundTrim)
	}
	var craftingTable, oakPlanks *recipes.Info
	for i := range recipes.ShapedRecipes {
		if recipes.ShapedRecipes[i].Name == "minecraft:crafting_table" {
			craftingTable = &recipes.ShapedRecipes[i].Info
		}
	}
	for i := range recipes.ShapelessRecipes {
		if recipes.ShapelessRecipes[i].Name == "minecraft:oak_planks" {
			oakPlanks = &recipes.ShapelessRecipes[i].Info
		}
	}
	if craftingTable == nil || craftingTable.ShowNotification || craftingTable.Category != "minecraft:crafting_misc" {
		t.Fatalf("crafting table info = %+v", craftingTable)
	}
	if oakPlanks == nil || oakPlanks.Category != "minecraft:crafting_building_blocks" {
		t.Fatalf("oak planks info = %+v", oakPlanks)
	}
}

func TestSpecialRecipes(t *testing.T) {
	types := map[string]string{}
	for _, recipe := range recipes.SpecialRecipes {
		types[recipe.Name] = recipe.Type
	}
	for name, want := range map[string]string{
		"minecraft:repair_item":            "minecraft:crafting_special_repairitem",
		"minecraft:decorated_pot":          "minecraft:crafting_decorated_pot",
		"minecraft:firework_rocket":        "minecraft:crafting_special_firework_rocket",
		"minecraft:white_banner_duplicate": "minecraft:crafting_special_bannerduplicate",
	} {
		if types[name] != want {
			t.Errorf("special recipe %s type = %q, want %q", name, types[name], want)
		}
	}
	// every vanilla recipe id is in exactly one table
	seen := map[string]int{}
	add := func(name string) { seen[name]++ }
	for _, r := range recipes.ShapedRecipes {
		add(r.Name)
	}
	for _, r := range recipes.ShapelessRecipes {
		add(r.Name)
	}
	for _, r := range recipes.DyeRecipes {
		add(r.Name)
	}
	for _, r := range recipes.ImbueRecipes {
		add(r.Name)
	}
	for _, r := range recipes.TransmuteRecipes {
		add(r.Name)
	}
	for _, r := range recipes.BrewingRecipes {
		add(r.Name)
	}
	for _, list := range [][]recipes.Smelting{recipes.SmeltingRecipes, recipes.BlastingRecipes, recipes.SmokingRecipes, recipes.CampfireRecipes} {
		for _, r := range list {
			add(r.Name)
		}
	}
	for _, r := range recipes.StonecuttingRecipes {
		add(r.Name)
	}
	for _, r := range recipes.SmithingRecipes {
		add(r.Name)
	}
	for _, r := range recipes.SpecialRecipes {
		add(r.Name)
	}
	for name, n := range seen {
		if n != 1 {
			t.Errorf("recipe %s appears %d times", name, n)
		}
	}
	for _, id := range []string{"minecraft:crafting_table", "minecraft:calcite_slab", "minecraft:packed_ice_bricks"} {
		if seen[id] != 1 {
			t.Errorf("recipe %s missing", id)
		}
	}
}

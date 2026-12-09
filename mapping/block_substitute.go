package mapping

// substituteBlocks lists historical blocks that stand in for native blocks a
// target registry lacks, so old clients see a block of the same shape instead
// of air. Candidates are tried in order because older registries use legacy
// identifiers for some of them.
var substituteBlocks = map[string][]string{
	"minecraft:brittle_ice":             {"minecraft:ice"},
	"minecraft:cinnabar":                {"minecraft:red_terracotta"},
	"minecraft:leaf_litter":             {"minecraft:pink_petals"},
	"minecraft:orange_poplar_leaves":    {"minecraft:oak_leaves"},
	"minecraft:poplar_log":              {"minecraft:oak_log"},
	"minecraft:poplar_planks":           {"minecraft:oak_planks"},
	"minecraft:poplar_sapling":          {"minecraft:oak_sapling"},
	"minecraft:poplar_wood":             {"minecraft:oak_wood"},
	"minecraft:potent_sulfur":           {"minecraft:yellow_terracotta"},
	"minecraft:red_poplar_leaves":       {"minecraft:oak_leaves"},
	"minecraft:red_shrub":               {"minecraft:deadbush"},
	"minecraft:shelf_mushroom":          {"minecraft:brown_mushroom"},
	"minecraft:stripped_poplar_log":     {"minecraft:stripped_oak_log"},
	"minecraft:stripped_poplar_wood":    {"minecraft:stripped_oak_wood"},
	"minecraft:sulfur":                  {"minecraft:yellow_terracotta"},
	"minecraft:sulfur_spike":            {"minecraft:pointed_dripstone"},
	"minecraft:yellow_poplar_leaves":    {"minecraft:oak_leaves"},
	"minecraft:pale_oak_log":            {"minecraft:oak_log"},
	"minecraft:stripped_pale_oak_log":   {"minecraft:stripped_oak_log"},
	"minecraft:pale_oak_wood":           {"minecraft:oak_wood", "minecraft:oak_log"},
	"minecraft:stripped_pale_oak_wood":  {"minecraft:stripped_oak_wood", "minecraft:stripped_oak_log"},
	"minecraft:creaking_heart":          {"minecraft:oak_log"},
	"minecraft:pale_oak_leaves":         {"minecraft:oak_leaves", "minecraft:leaves"},
	"minecraft:pale_oak_sapling":        {"minecraft:oak_sapling", "minecraft:sapling"},
	"minecraft:pale_oak_planks":         {"minecraft:oak_planks", "minecraft:planks"},
	"minecraft:pale_oak_stairs":         {"minecraft:oak_stairs"},
	"minecraft:pale_oak_slab":           {"minecraft:oak_slab", "minecraft:wooden_slab"},
	"minecraft:pale_oak_double_slab":    {"minecraft:oak_double_slab", "minecraft:double_wooden_slab"},
	"minecraft:pale_oak_fence":          {"minecraft:oak_fence", "minecraft:fence"},
	"minecraft:pale_oak_fence_gate":     {"minecraft:fence_gate"},
	"minecraft:pale_oak_door":           {"minecraft:wooden_door"},
	"minecraft:pale_oak_trapdoor":       {"minecraft:trapdoor"},
	"minecraft:pale_oak_button":         {"minecraft:wooden_button"},
	"minecraft:pale_oak_pressure_plate": {"minecraft:wooden_pressure_plate"},
	"minecraft:pale_moss_block":         {"minecraft:moss_block"},
	"minecraft:pale_moss_carpet":        {"minecraft:moss_carpet"},
	"minecraft:pale_hanging_moss":       {"minecraft:hanging_roots"},
	"minecraft:open_eyeblossom":         {"minecraft:poppy", "minecraft:red_flower"},
	"minecraft:closed_eyeblossom":       {"minecraft:poppy", "minecraft:red_flower"},
	"minecraft:wildflowers":             {"minecraft:pink_petals"},
	"minecraft:bush":                    {"minecraft:short_grass", "minecraft:tallgrass"},
	"minecraft:firefly_bush":            {"minecraft:short_grass", "minecraft:tallgrass"},
	"minecraft:short_dry_grass":         {"minecraft:deadbush"},
	"minecraft:tall_dry_grass":          {"minecraft:deadbush"},
}

// substitute returns the state of the first available substitute block that
// shares the most property values with the native state.
func substitute(state BlockState, byName map[string][]uint32, targets []BlockState) (uint32, bool) {
	for _, name := range substituteBlocks[state.Name] {
		best, score := uint32(0), -1
		for _, runtimeID := range byName[name] {
			shared := 0
			for key, value := range targets[runtimeID].Properties {
				if state.Properties[key] == value {
					shared++
				}
			}
			if shared > score {
				best, score = runtimeID, shared
			}
		}
		if score >= 0 {
			return best, true
		}
	}
	return 0, false
}

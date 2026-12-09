package modern

import "github.com/unnamed-things/helix-multiversion/mapping"

type Gameplay struct{ runtime *runtimeData }

func (p Gameplay) Configured() bool { return p.runtime != nil }

type MappingReport struct {
	NativeBlocks, TargetBlocks int
	NativeItems, TargetItems   int
	BlockFallbacks             []mapping.BlockFallback
	ItemFallbacks              []mapping.ItemFallback
}

func (p Gameplay) MapBlockRuntimeID(id uint32) (uint32, bool) {
	if p.runtime == nil {
		return 0, false
	}
	mapped, valid, _ := p.runtime.blocks.MapNative(id)
	return mapped, valid
}

// UnmapBlockRuntimeID maps a runtime ID written by MapBlockRuntimeID back to
// the exact current native runtime ID.
func (p Gameplay) UnmapBlockRuntimeID(runtimeID uint32) (uint32, bool) {
	if p.runtime == nil || p.runtime.blocks == nil {
		return 0, false
	}
	return p.runtime.blocks.TargetToNative(runtimeID)
}

func (p Gameplay) MappingReport() MappingReport {
	if p.runtime == nil {
		return MappingReport{}
	}
	r := MappingReport{NativeBlocks: p.runtime.blocks.NativeCount(), TargetBlocks: p.runtime.blocks.TargetCount(), BlockFallbacks: p.runtime.blocks.Fallbacks()}
	if items := p.runtime.currentItemMapper(); items != nil {
		r.NativeItems, r.TargetItems, r.ItemFallbacks = items.NativeCount(), items.TargetCount(), items.Fallbacks()
	}
	return r
}

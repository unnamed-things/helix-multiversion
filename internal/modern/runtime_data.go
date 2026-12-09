package modern

import (
	"fmt"
	"sync"

	"github.com/helix-bedrock/protocol"
	v2193 "github.com/unnamed-things/helix-multiversion/data/v2193"
	v2225 "github.com/unnamed-things/helix-multiversion/data/v2225"
	"github.com/unnamed-things/helix-multiversion/mapping"
)

type runtimeData struct {
	target      int32
	blocks      *mapping.BlockMapper
	targetItems map[string]mapping.TargetItem
	creative    v2193.CreativeData

	itemsMu sync.RWMutex
	items   *mapping.ItemMapper
}

func New(target int32, native mapping.BlockRegistry, nativeItems []protocol.ItemEntry) (Gameplay, error) {
	statesFor, itemsFor, creativeFor := v2193.BlockStates, v2193.Items, v2193.Creative
	if target == 2225 {
		statesFor, itemsFor, creativeFor = v2225.BlockStates, v2225.Items, v2225.Creative
	}
	historicalStates, err := statesFor()
	if err != nil {
		return Gameplay{}, err
	}
	states := make([]mapping.BlockState, len(historicalStates))
	for index, state := range historicalStates {
		states[index] = mapping.BlockState{Name: state.Name, Properties: state.Properties, Version: state.Version}
	}
	blocks, err := mapping.NewBlockMapper(native, states)
	if err != nil {
		return Gameplay{}, fmt.Errorf("build block mapping: %w", err)
	}

	historicalItems, err := itemsFor()
	if err != nil {
		return Gameplay{}, err
	}
	targetItems := make(map[string]mapping.TargetItem, len(historicalItems))
	for name, item := range historicalItems {
		targetItems[name] = mapping.TargetItem{
			RuntimeID:      item.RuntimeID,
			ComponentBased: item.ComponentBased,
			Version:        item.Version,
			Data:           item.Data,
		}
	}
	creative, err := creativeFor()
	if err != nil {
		return Gameplay{}, err
	}
	runtime := &runtimeData{target: target, blocks: blocks, targetItems: targetItems, creative: creative}
	if len(nativeItems) != 0 {
		if _, err := runtime.itemMapper(nativeItems); err != nil {
			return Gameplay{}, fmt.Errorf("build item mapping: %w", err)
		}
	}
	return Gameplay{runtime}, nil
}

func (data *runtimeData) itemMapper(native []protocol.ItemEntry) (*mapping.ItemMapper, error) {
	if data == nil {
		return nil, fmt.Errorf("protocol 2193 runtime data is not configured")
	}
	data.itemsMu.RLock()
	items := data.items
	data.itemsMu.RUnlock()
	if items != nil {
		return items, items.ValidateNativeEntries(native)
	}
	if len(native) == 0 {
		return nil, fmt.Errorf("native item registry is empty")
	}
	var created *mapping.ItemMapper
	var err error
	if data.target == 2225 {
		created, err = mapping.NewItemMapperAllowingTargetOnly(native, data.targetItems, nil)
	} else {
		created, err = mapping.NewItemMapper(native, data.targetItems)
	}
	if err != nil {
		return nil, err
	}
	data.itemsMu.Lock()
	if data.items == nil {
		data.items = created
	}
	items = data.items
	data.itemsMu.Unlock()
	return items, nil
}

func (data *runtimeData) currentItemMapper() *mapping.ItemMapper {
	if data == nil {
		return nil
	}
	data.itemsMu.RLock()
	defer data.itemsMu.RUnlock()
	return data.items
}

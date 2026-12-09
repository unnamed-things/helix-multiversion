// Package v1_26_60 freezes the outgoing native protocol 2225 wire against the
// stable 1.26.70 native wire model (2259), with direct registry mapping.
package v1_26_60

import (
	"strings"

	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
	"github.com/helix-bedrock/protocol/version"
	v2225 "github.com/unnamed-things/helix-multiversion/data/v2225"
	"github.com/unnamed-things/helix-multiversion/internal/legacy"
	"github.com/unnamed-things/helix-multiversion/internal/modern"
	"github.com/unnamed-things/helix-multiversion/mapping"
)

const (
	ID      int32 = 2225
	Version       = "1.26.60"
)

type Protocol struct{ modern.Gameplay }

type MappingReport = modern.MappingReport

func New() version.Protocol { return &Protocol{} }

func NewWithBlockRegistry(native mapping.BlockRegistry) (version.Protocol, error) {
	return NewWithRegistries(native, nil)
}

func NewWithRegistries(native mapping.BlockRegistry, items []protocol.ItemEntry) (version.Protocol, error) {
	gameplay, err := modern.New(ID, native, items)
	if err != nil {
		return nil, err
	}
	return &Protocol{Gameplay: gameplay}, nil
}

func (Protocol) MapBiomeRuntimeID(id uint32) (uint32, bool) { return mapping.Pre12670Biome(id) }
func (Protocol) ID() int32                                  { return ID }
func (Protocol) Ver() string                                { return Version }

func (Protocol) Packets(listener bool) packet.Pool {
	pool := legacy.NewServerPool()
	if listener {
		pool = legacy.NewClientPool()
	}
	for id, constructor := range pool {
		if id > packet.IDServerboundRegisterAudioContent {
			delete(pool, id)
			continue
		}
		pool[id] = func() packet.Packet { return legacy.Wrap2225(constructor()) }
	}
	return pool
}

func (Protocol) NewReader(r version.ByteReader, shieldID int32, limits bool) protocol.IO {
	return protocol.NewReader(r, shieldID, limits)
}
func (Protocol) NewWriter(w version.ByteWriter, shieldID int32) protocol.IO {
	return protocol.NewWriter(w, shieldID)
}

func (p Protocol) ConvertToLatest(pk packet.Packet, conn version.Session) []packet.Packet {
	return p.ToLatest(legacy.Unwrap2225(pk), conn)
}
func (p Protocol) ConvertFromLatest(pk packet.Packet, conn version.Session) []packet.Packet {
	if pk.ID() > packet.IDServerboundRegisterAudioContent {
		return nil
	}
	if start, ok := pk.(*packet.StartGame); ok {
		copy := *start
		copy.GameVersion, copy.BaseGameVersion = Version, Version
		copy.UseBlockNetworkIDHashes = false
		if p.Configured() {
			definitions, err := v2225.BlockDefinitions()
			if err != nil {
				return nil
			}
			copy.Blocks = definitions
			for _, block := range start.Blocks {
				if !strings.HasPrefix(block.Name, "minecraft:") {
					copy.Blocks = append(copy.Blocks, block)
				}
			}
		}
		pk = &copy
	}
	mapped := p.FromLatest(pk, conn)
	for i := range mapped {
		mapped[i] = legacy.Wrap2225(mapped[i])
	}
	return mapped
}

package multiversion

import (
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
	"github.com/helix-bedrock/protocol/version"
	"github.com/unnamed-things/helix-multiversion/chunkconv"
	"github.com/unnamed-things/helix-multiversion/internal/legacy"
)

type lazyProtocol struct {
	id            int32
	ver           string
	builder       func() (version.Protocol, error)
	once          sync.Once
	proto         version.Protocol
	err           error
	hashedChunks  bool
	extraSections map[int32]int
}

func newLazy(id int32, ver string, builder func() (version.Protocol, error)) *lazyProtocol {
	return &lazyProtocol{
		id:      id,
		ver:     ver,
		builder: builder,
	}
}

func (p *lazyProtocol) load() (version.Protocol, error) {
	p.once.Do(func() {
		p.proto, p.err = p.builder()
		if p.err != nil {
			p.proto = nil
			slog.Error("protocol adapter failed to load", "protocol", p.id, "version", p.ver, "error", p.err)
		}
	})
	return p.proto, p.err
}

func (p *lazyProtocol) ID() int32   { return p.id }
func (p *lazyProtocol) Ver() string { return p.ver }

func (p *lazyProtocol) Packets(listener bool) packet.Pool {
	proto, err := p.load()
	if err != nil {
		return nil
	}
	return proto.Packets(listener)
}

func (p *lazyProtocol) NewReader(r version.ByteReader, shieldID int32, limits bool) protocol.IO {
	proto, err := p.load()
	if err != nil {
		return nil
	}
	return proto.NewReader(r, shieldID, limits)
}

func (p *lazyProtocol) NewWriter(w version.ByteWriter, shieldID int32) protocol.IO {
	proto, err := p.load()
	if err != nil {
		return nil
	}
	return proto.NewWriter(w, shieldID)
}

func (p *lazyProtocol) ConvertFromLatest(pk packet.Packet, conn version.Session) []packet.Packet {
	proto, err := p.load()
	if err != nil {
		return nil
	}
	switch current := pk.(type) {
	case *packet.ClientBoundAttributeLayerSync:
		pk = legacy.Attributes(current)
	case *packet.StartGame:
		copied := *current
		copied.GameRules = legacy.GameRules(current.GameRules)
		pk = &copied
	case *packet.GameRulesChanged:
		copied := *current
		copied.GameRules = legacy.GameRules(current.GameRules)
		pk = &copied
	case *packet.AvailableActorIdentifiers:
		filtered, err := legacy.ActorIdentifiers(current)
		if err != nil {
			slog.Error("actor identifiers", "error", err)
			return nil
		}
		pk = filtered
	case *packet.ClientBoundDataStore:
		pk = legacy.FromNativeDataStore(current)
	case *packet.BiomeDefinitionList:
		copy := *current
		copy.BiomeDefinitions = slices.DeleteFunc(slices.Clone(current.BiomeDefinitions), func(b protocol.BiomeDefinition) bool { return b.BiomeID == 196 })
		pk = &copy
	}
	if actor, ok := pk.(*packet.AddActor); ok {
		var replacement string
		switch actor.EntityType {
		case "minecraft:frostbite":
			replacement = "minecraft:zombie"
		case "minecraft:ice_ball":
			if p.id >= 2225 {
				break
			}
			replacement = "minecraft:snowball"
		}
		if replacement != "" {
			copy := *actor
			copy.EntityType = replacement
			pk = &copy
		}
	}
	if p.hashedChunks {
		switch pk.(type) {
		case *packet.LevelChunk, *packet.SubChunk:
			pk, err = chunkconv.PacketWithDimensions(pk, proto, p.extraSections)
			if err != nil {
				slog.Error("chunk conversion failed", "protocol", p.id, "error", err)
				return nil
			}
		}
	}
	return proto.ConvertFromLatest(pk, conn)
}

func (p *lazyProtocol) ConvertToLatest(pk packet.Packet, conn version.Session) []packet.Packet {
	proto, err := p.load()
	if err != nil {
		return nil
	}
	out := proto.ConvertToLatest(pk, conn)
	for i, decoded := range out {
		if action, ok := decoded.(*packet.PlayerAction); ok && action.ActionType == protocol.PlayerActionSwapOffhand {
			return nil
		}
		if input, ok := decoded.(*packet.PlayerAuthInput); ok && input.InputData.Load(packet.InputFlagSwapOffhand) {
			copy := *input
			flags := protocol.NewInputFlags(input.InputData.Len())
			for flag := 0; flag < input.InputData.Len(); flag++ {
				if flag != packet.InputFlagSwapOffhand && input.InputData.Load(flag) {
					flags.Set(flag)
				}
			}
			copy.InputData = flags
			out[i] = &copy
		}
		if update, ok := decoded.(*legacy.ServerBoundDataStore); ok {
			out[i] = legacy.ToNativeDataStore(update)
		}
	}
	return out
}

func (p *lazyProtocol) MapBlockRuntimeID(runtimeID uint32) (uint32, bool) {
	proto, err := p.load()
	if err != nil {
		return 0, false
	}
	if mapper, ok := proto.(interface{ MapBlockRuntimeID(uint32) (uint32, bool) }); ok {
		return mapper.MapBlockRuntimeID(runtimeID)
	}
	return 0, false
}

// UnmapBlockRuntimeID maps a runtime ID written by MapBlockRuntimeID back to
// the exact current native runtime ID.
func (p *lazyProtocol) UnmapBlockRuntimeID(runtimeID uint32) (uint32, bool) {
	proto, err := p.load()
	if err != nil {
		return 0, false
	}
	if mapper, ok := proto.(interface{ UnmapBlockRuntimeID(uint32) (uint32, bool) }); ok {
		return mapper.UnmapBlockRuntimeID(runtimeID)
	}
	return 0, false
}

func (p *lazyProtocol) MapBiomeRuntimeID(id uint32) (uint32, bool) {
	proto, err := p.load()
	if err != nil {
		return id, true
	}
	if mapper, ok := proto.(interface{ MapBiomeRuntimeID(uint32) (uint32, bool) }); ok {
		return mapper.MapBiomeRuntimeID(id)
	}
	return id, true
}

func (p *lazyProtocol) FallbackReportJSON() ([]byte, error) {
	proto, err := p.load()
	if err != nil {
		return nil, err
	}
	if reporter, ok := proto.(interface{ FallbackReportJSON() ([]byte, error) }); ok {
		return reporter.FallbackReportJSON()
	}
	return nil, fmt.Errorf("protocol does not support fallback report")
}

func (p *lazyProtocol) Unwrap() (version.Protocol, error) {
	return p.load()
}

type lazyProtocol118 struct {
	*lazyProtocol
}

func newLazy118(id int32, ver string, builder func() (version.Protocol, error)) *lazyProtocol118 {
	return &lazyProtocol118{lazyProtocol: newLazy(id, ver, builder)}
}

func (p *lazyProtocol118) LegacyNetworkSettings() packet.Compression {
	return packet.FlateCompression
}

func (p *lazyProtocol118) ReuseBiomePalettes() bool {
	return false
}

type lazyProtocol116 struct {
	*lazyProtocol118
}

func newLazy116(id int32, ver string, builder func() (version.Protocol, error)) *lazyProtocol116 {
	return &lazyProtocol116{lazyProtocol118: newLazy118(id, ver, builder)}
}

func (p *lazyProtocol116) Encryption(key [32]byte) packet.Encryption {
	return packet.NewCFB8Encryption(key)
}

func (p *lazyProtocol116) PreSpawnPackets() []packet.Packet {
	return []packet.Packet{&packet.BiomeDefinitionList{}}
}

func (p *lazyProtocol116) NetworkChunkRange() (minY, maxY int16) {
	return 0, 255
}

func (p *lazyProtocol116) NetworkSubChunkVersion() byte {
	return 8
}

func (p *lazyProtocol116) NetworkBiomes2D() bool {
	return true
}

func (p *lazyProtocol116) NetworkChunkRadiusLimit() int {
	return 4
}

func (p *lazyProtocol116) ConvertBlockActorNBT(data map[string]any) map[string]any {
	proto, err := p.load()
	if err != nil {
		return data
	}
	if c, ok := proto.(interface {
		ConvertBlockActorNBT(map[string]any) map[string]any
	}); ok {
		return c.ConvertBlockActorNBT(data)
	}
	return data
}

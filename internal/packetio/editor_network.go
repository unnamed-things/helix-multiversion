package packetio

import (
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/protocol/packet"
)

// EditorNetworkLegacy encodes EditorNetwork as protocols before 1.26.60 carry it: the
// routing flag and an NBT payload, where 1.26.60 carries a variant name and its data as
// strings. The two cannot be translated, so the payload is written empty and a payload
// read is dropped; only Editor mode sends this packet.
func EditorNetworkLegacy(io protocol.IO, pk *packet.EditorNetwork) {
	io.Bool(&pk.RouteToManager)
	payload := map[string]any{}
	io.NBT(&payload, nbt.NetworkLittleEndian)
}

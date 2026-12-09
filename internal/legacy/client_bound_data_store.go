package legacy

import (
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
)

// ClientBoundDataStore is sent by the server to update, change or remove data store entries on the client.
type ClientBoundDataStore struct {
	// Updates is an array of data store changes. Each entry has its own change type discriminator.
	Updates []DataStoreChangeEntry
}

// ID returns the packet's ID.
func (*ClientBoundDataStore) ID() uint32 {
	return packet.IDClientBoundDataStore
}

func (pk *ClientBoundDataStore) Marshal(io protocol.IO) {
	protocol.Slice(io, &pk.Updates)
}

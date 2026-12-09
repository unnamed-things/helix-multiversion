package legacy

import (
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
)

// ServerBoundDataStore is sent by the client to update a data store property on the server.
type ServerBoundDataStore struct {
	// Update contains the data store update.
	Update DataStoreUpdate
}

// ID returns the packet's ID.
func (*ServerBoundDataStore) ID() uint32 {
	return packet.IDServerBoundDataStore
}

func (pk *ServerBoundDataStore) Marshal(io protocol.IO) {
	protocol.Single(io, &pk.Update)
}

package legacy

import "github.com/helix-bedrock/protocol/packet"

const (
	IDAddVolumeEntity    = 166
	IDRemoveVolumeEntity = 167
)

func NewServerPool() packet.Pool {
	pool := packet.NewServerPool()
	pool[packet.IDClientBoundDataStore] = func() packet.Packet { return &ClientBoundDataStore{} }
	pool[IDAddVolumeEntity] = func() packet.Packet { return &AddVolumeEntity{} }
	pool[IDRemoveVolumeEntity] = func() packet.Packet { return &RemoveVolumeEntity{} }
	return pool
}

func NewClientPool() packet.Pool {
	pool := packet.NewClientPool()
	pool[packet.IDServerBoundDataStore] = func() packet.Packet { return &ServerBoundDataStore{} }
	return pool
}

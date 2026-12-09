package legacy

import "github.com/helix-bedrock/protocol/packet"

const (
	IDAddVolumeEntity    = 166
	IDRemoveVolumeEntity = 167
)

func NewServerPool() packet.Pool {
	pool := packet.NewServerPool()
	pool[IDAddVolumeEntity] = func() packet.Packet { return &AddVolumeEntity{} }
	pool[IDRemoveVolumeEntity] = func() packet.Packet { return &RemoveVolumeEntity{} }
	return pool
}

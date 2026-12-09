package legacy

import (
	"slices"

	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/protocol/packet"
)

func ActorIdentifiers(pk *packet.AvailableActorIdentifiers) (packet.Packet, error) {
	if len(pk.SerialisedEntityIdentifiers) == 0 {
		return pk, nil
	}
	var root map[string]any
	if err := nbt.UnmarshalEncoding(pk.SerialisedEntityIdentifiers, &root, nbt.NetworkLittleEndian); err != nil {
		return nil, err
	}
	entries, ok := root["idlist"].([]any)
	if !ok {
		return pk, nil
	}
	filtered := slices.DeleteFunc(entries, func(entry any) bool {
		fields, ok := entry.(map[string]any)
		return ok && fields["id"] == "minecraft:frostbite"
	})
	if len(filtered) == len(entries) {
		return pk, nil
	}
	root["idlist"] = filtered
	data, err := nbt.MarshalEncoding(root, nbt.NetworkLittleEndian)
	if err != nil {
		return nil, err
	}
	return &packet.AvailableActorIdentifiers{SerialisedEntityIdentifiers: data}, nil
}

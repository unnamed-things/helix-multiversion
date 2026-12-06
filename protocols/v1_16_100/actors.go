package v1_16_100

import (
	"github.com/helix-bedrock/protocol/packet"
	"github.com/unnamed-things/helix-multiversion/data/v419"
	"github.com/unnamed-things/helix-multiversion/internal/actors"
)

var targetActors = actors.MustLoad(v419.EntityIdentifiers())

func targetActorIdentifiers() *packet.AvailableActorIdentifiers {
	return &packet.AvailableActorIdentifiers{SerialisedEntityIdentifiers: targetActors.Raw()}
}

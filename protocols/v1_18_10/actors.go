package v1_18_10

import (
	"github.com/helix-bedrock/protocol/packet"
	"github.com/unnamed-things/helix-multiversion/data/v486"
	"github.com/unnamed-things/helix-multiversion/internal/actors"
)

var targetActors = actors.MustLoad(v486.EntityIdentifiers())

func targetActorIdentifiers() *packet.AvailableActorIdentifiers {
	return &packet.AvailableActorIdentifiers{SerialisedEntityIdentifiers: targetActors.Raw()}
}

package v1_20_0

import (
	"github.com/helix-bedrock/protocol/packet"
	v589 "github.com/unnamed-things/helix-multiversion/data/v589"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v589.BiomeDefinitions()
	io.Bytes(&definitions)
}

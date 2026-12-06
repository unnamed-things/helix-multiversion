package v1_20_80

import (
	"github.com/helix-bedrock/protocol/packet"
	v671 "github.com/unnamed-things/helix-multiversion/data/v671"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v671.BiomeDefinitions()
	io.Bytes(&definitions)
}

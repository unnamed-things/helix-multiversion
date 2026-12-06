package v1_21_30

import (
	"github.com/helix-bedrock/protocol/packet"
	v729 "github.com/unnamed-things/helix-multiversion/data/v729"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v729.BiomeDefinitions()
	io.Bytes(&definitions)
}

package v1_21_0

import (
	"github.com/helix-bedrock/protocol/packet"
	v685 "github.com/unnamed-things/helix-multiversion/data/v685"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v685.BiomeDefinitions()
	io.Bytes(&definitions)
}

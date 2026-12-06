package v1_21_20

import (
	"github.com/helix-bedrock/protocol/packet"
	v712 "github.com/unnamed-things/helix-multiversion/data/v712"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v712.BiomeDefinitions()
	io.Bytes(&definitions)
}

package v1_20_70

import (
	"github.com/helix-bedrock/protocol/packet"
	v662 "github.com/unnamed-things/helix-multiversion/data/v662"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v662.BiomeDefinitions()
	io.Bytes(&definitions)
}

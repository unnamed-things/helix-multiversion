package v1_20_50

import (
	"github.com/helix-bedrock/protocol/packet"
	v630 "github.com/unnamed-things/helix-multiversion/data/v630"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v630.BiomeDefinitions()
	io.Bytes(&definitions)
}

package v1_20_10

import (
	"github.com/helix-bedrock/protocol/packet"
	v594 "github.com/unnamed-things/helix-multiversion/data/v594"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v594.BiomeDefinitions()
	io.Bytes(&definitions)
}

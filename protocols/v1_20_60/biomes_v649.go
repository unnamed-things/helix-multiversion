package v1_20_60

import (
	"github.com/helix-bedrock/protocol/packet"
	v649 "github.com/unnamed-things/helix-multiversion/data/v649"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v649.BiomeDefinitions()
	io.Bytes(&definitions)
}

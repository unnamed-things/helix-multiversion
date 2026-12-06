package v1_20_40

import (
	"github.com/helix-bedrock/protocol/packet"
	v622 "github.com/unnamed-things/helix-multiversion/data/v622"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v622.BiomeDefinitions()
	io.Bytes(&definitions)
}

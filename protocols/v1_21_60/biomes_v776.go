package v1_21_60

import (
	"github.com/helix-bedrock/protocol/packet"
	v766 "github.com/unnamed-things/helix-multiversion/data/v766"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v766.BiomeDefinitions()
	io.Bytes(&definitions)
}

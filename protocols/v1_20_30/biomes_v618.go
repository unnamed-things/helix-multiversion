package v1_20_30

import (
	"github.com/helix-bedrock/protocol/packet"
	v618 "github.com/unnamed-things/helix-multiversion/data/v618"
)

func marshalBiomeDefinitionList(io *wireIO, _ packet.Packet) {
	definitions := v618.BiomeDefinitions()
	io.Bytes(&definitions)
}

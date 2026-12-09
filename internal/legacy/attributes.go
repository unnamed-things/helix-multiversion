package legacy

import (
	"slices"

	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
)

func Attributes(pk *packet.ClientBoundAttributeLayerSync) packet.Packet {
	out := *pk
	switch pk.PayloadType {
	case protocol.AttributeLayerPayloadTypeUpdateLayers:
		out.Layers = slices.Clone(pk.Layers)
		for i := range out.Layers {
			out.Layers[i].EnvironmentAttributes = filterAttributes(out.Layers[i].EnvironmentAttributes)
		}
	case protocol.AttributeLayerPayloadTypeUpdateEnvironment:
		out.EnvironmentAttributes = filterAttributes(pk.EnvironmentAttributes)
	}
	return &out
}

func filterAttributes(attrs []protocol.EnvironmentAttributeData) []protocol.EnvironmentAttributeData {
	return slices.DeleteFunc(slices.Clone(attrs), func(a protocol.EnvironmentAttributeData) bool {
		if a.PayloadType == protocol.EnvironmentAttributePayloadTypeConstant {
			return a.Attribute.Type == protocol.AttributeDataTypeString
		}
		return a.FromAttribute.Type == protocol.AttributeDataTypeString || a.ToAttribute.Type == protocol.AttributeDataTypeString
	})
}
func GameRules(rules []protocol.GameRule) []protocol.GameRule {
	return slices.DeleteFunc(slices.Clone(rules), func(rule protocol.GameRule) bool { return rule.Name == "invisibleArmor" })
}

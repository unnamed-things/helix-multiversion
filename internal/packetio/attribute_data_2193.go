package packetio

import "github.com/helix-bedrock/protocol"

// AttributeData2193 encodes AttributeData as protocols before 1.26.60 carry it: each
// operation as an optional int32 index, where 1.26.60 writes the operation's name.
// Override, index 0, is written as a missing operation, and a missing one reads as it.
func AttributeData2193(io protocol.IO, x *protocol.AttributeData) {
	io.Varuint32(&x.Type)
	switch x.Type {
	case protocol.AttributeDataTypeBool:
		io.Bool(&x.BoolValue)
		attributeOperation2193(io, &x.BoolOperation)
	case protocol.AttributeDataTypeFloat:
		io.Float32(&x.FloatValue)
		attributeOperation2193(io, &x.FloatOperation)
		protocol.OptionalFunc(io, &x.FloatConstraintMin, io.Float32)
		protocol.OptionalFunc(io, &x.FloatConstraintMax, io.Float32)
	case protocol.AttributeDataTypeColour:
		io.Int32(&x.ColourValue)
		attributeOperation2193(io, &x.ColourOperation)
	default:
		io.UnknownEnumOption(x.Type, "attribute data type")
	}
}

// OptionalAttributeData2193 is AttributeData2193 for an optional attribute.
func OptionalAttributeData2193(io protocol.IO, x *protocol.Optional[protocol.AttributeData]) {
	protocol.OptionalFunc(io, x, func(v *protocol.AttributeData) { AttributeData2193(io, v) })
}

func attributeOperation2193(io protocol.IO, x *int32) {
	var op protocol.Optional[int32]
	if *x != 0 {
		op = protocol.Option(*x)
	}
	protocol.OptionalFunc(io, &op, io.Int32)
	*x, _ = op.Value()
}

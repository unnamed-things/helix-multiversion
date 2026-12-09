package legacy

import (
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
)

func FromNativeDataStore(pk *packet.ClientBoundDataStore) *ClientBoundDataStore {
	out := &ClientBoundDataStore{Updates: make([]DataStoreChangeEntry, 0, len(pk.Updates))}
	for _, entry := range pk.Updates {
		change := DataStoreChangeEntry{ChangeType: entry.ChangeType}
		switch entry.ChangeType {
		case DataStoreChangeTypeUpdate:
			u := entry.Update
			change.Update = DataStoreUpdate{DataStoreName: u.VariableName, ControlType: u.Value.Type, DoubleValue: u.Value.Double, BoolValue: u.Value.Bool, StringValue: u.Value.String, PropertyUpdateCount: u.UpdateCount}
		case DataStoreChangeTypeRemoval:
			change.Removal.DataStoreName = entry.Removal.VariableName
		case DataStoreChangeTypeChange:
			c := entry.Change
			value := DataStorePropertyValue{}
			switch c.NewValue.Type {
			case protocol.DataStoreValueDouble:
				value.Type = DataStorePropertyTypeDouble
				value.DoubleValue = c.NewValue.Double
			case protocol.DataStoreValueBoolean:
				value.Type = DataStorePropertyTypeBool
				value.BoolValue = c.NewValue.Bool
			case protocol.DataStoreValueString:
				value.Type = DataStorePropertyTypeString
				value.StringValue = c.NewValue.String
			default:
				continue
			}
			change.Change = DataStoreChange{DataStoreName: c.VariableName, UpdateCount: c.UpdateCount, NewValue: value}
		default:
			continue
		}
		out.Updates = append(out.Updates, change)
	}
	return out
}

func ToNativeDataStore(pk *ServerBoundDataStore) *packet.ServerBoundDataStore {
	u := pk.Update
	return &packet.ServerBoundDataStore{Update: protocol.DataStoreUpdate{VariableName: u.DataStoreName, Value: protocol.DataStoreValue{Type: u.ControlType, Double: u.DoubleValue, Bool: u.BoolValue, String: u.StringValue}, UpdateCount: u.PropertyUpdateCount}}
}

package legacy

import (
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/protocol/packet"
)

func marshalText(io protocol.IO, pk *packet.Text) {
	io.Bool(&pk.NeedsTranslation)

	var categoryType uint8
	switch pk.TextType {
	case packet.TextTypeRaw, packet.TextTypeTip, packet.TextTypeSystem, packet.TextTypeObjectWhisper, packet.TextTypeObjectAnnouncement, packet.TextTypeObject:
		categoryType = packet.TextCategoryMessageOnly
	case packet.TextTypeChat, packet.TextTypeWhisper, packet.TextTypeAnnouncement:
		categoryType = packet.TextCategoryAuthoredMessage
	default:
		categoryType = packet.TextCategoryMessageWithParameters
	}
	io.Uint8(&categoryType)
	io.Uint8(&pk.TextType)
	switch pk.TextType {
	case packet.TextTypeChat, packet.TextTypeWhisper, packet.TextTypeAnnouncement:
		io.String(&pk.SourceName)
		if len(pk.SourceName) > 256 {
			io.InvalidValue(pk.SourceName, "source name", "string too long")
		}
		io.String(&pk.Message)
	case packet.TextTypeRaw, packet.TextTypeTip, packet.TextTypeSystem, packet.TextTypeObject, packet.TextTypeObjectWhisper, packet.TextTypeObjectAnnouncement:
		io.String(&pk.Message)
	case packet.TextTypeTranslation, packet.TextTypePopup, packet.TextTypeJukeboxPopup:
		io.String(&pk.Message)
		protocol.FuncSlice(io, &pk.Parameters, io.String)
		if len(pk.Parameters) > 4 {
			io.InvalidValue(pk.Parameters, "parameters", "too many parameters")
		}
	}

	if len(pk.Message) == 0 {
		io.InvalidValue(pk.Message, "message", "string cannot be empty")
	}
	if len(pk.Message) > 65536 {
		io.InvalidValue(pk.Message, "message", "string too long")
	}
	io.String(&pk.XUID)
	if len(pk.XUID) > 64 {
		io.InvalidValue(pk.XUID, "XUID", "string too long")
	}
	io.String(&pk.PlatformChatID)
	if len(pk.PlatformChatID) > 256 {
		io.InvalidValue(pk.PlatformChatID, "platform chat ID", "string too long")
	}
	protocol.OptionalFunc(io, &pk.FilteredMessage, io.String)
	if filteredMessage, ok := pk.FilteredMessage.Value(); ok && len(filteredMessage) > 65536 {
		io.InvalidValue(filteredMessage, "filtered message", "string too long")
	}
}
func marshalNetworkSettings(io protocol.IO, pk *packet.NetworkSettings) {
	io.Uint16(&pk.CompressionThreshold)
	io.Uint16(&pk.CompressionAlgorithm)
	io.Bool(&pk.ClientThrottle)
	io.Uint8(&pk.ClientThrottleThreshold)
	io.Float32(&pk.ClientThrottleScalar)
}
func marshalPlaySound(io protocol.IO, pk *packet.PlaySound) {
	io.String(&pk.SoundName)
	io.SoundPos(&pk.Position)
	io.Float32(&pk.Volume)
	io.Float32(&pk.Pitch)
	io.Varint32(&pk.LoopCount)
	io.Bool(&pk.BypassListenerRangeCheck)
	protocol.OptionalFunc(io, &pk.Handle, io.Uint64)
	protocol.OptionalFunc(io, &pk.PlaybackPositionSeconds, io.Float32)
}
func marshalTransfer(io protocol.IO, pk *packet.Transfer) {
	io.String(&pk.Address)
	io.Uint16(&pk.Port)
	io.Bool(&pk.ReloadWorld)
	protocol.OptionalMarshaler(io, &pk.GatheringJoinInfo)
}
func marshalCommandBlockUpdate(io protocol.IO, pk *packet.CommandBlockUpdate) {
	io.Bool(&pk.Block)
	if pk.Block {
		io.BlockPos(&pk.Position)
		io.Varuint32(&pk.Mode)
		io.Bool(&pk.NeedsRedstone)
		io.Bool(&pk.Conditional)
	} else {
		io.ActorRuntimeID(&pk.MinecartEntityRuntimeID)
	}
	io.String(&pk.Command)
	io.String(&pk.LastOutput)
	io.String(&pk.Name)
	io.String(&pk.FilteredName)
	io.Bool(&pk.ShouldTrackOutput)
	io.Uint32(&pk.TickDelay)
	io.Bool(&pk.ExecuteOnFirstTick)
}
func marshalStructureBlockUpdate(io protocol.IO, pk *packet.StructureBlockUpdate) {
	io.BlockPos(&pk.Position)
	io.String(&pk.StructureName)
	protocol.OptionalFunc(io, &pk.FilteredStructureName, io.String)
	io.String(&pk.DataField)
	io.Bool(&pk.IncludePlayers)
	io.Bool(&pk.ShowBoundingBox)
	io.Varint32(&pk.StructureBlockType)
	protocol.Single(io, &pk.Settings)
	io.Uint8(&pk.RedstoneSaveMode)
	io.Bool(&pk.ShouldTrigger)
	io.Bool(&pk.Waterlogged)
}
func marshalStartGame(io protocol.IO, pk *packet.StartGame) {
	io.ActorUniqueID(&pk.EntityUniqueID)
	io.ActorRuntimeID(&pk.EntityRuntimeID)
	io.Varint32(&pk.PlayerGameMode)
	io.Vec3(&pk.PlayerPosition)
	io.Float32(&pk.Pitch)
	io.Float32(&pk.Yaw)
	io.Int64(&pk.WorldSeed)
	io.Int16(&pk.SpawnBiomeType)
	io.String(&pk.UserDefinedBiomeName)
	io.Varint32(&pk.Dimension)
	io.Varint32(&pk.Generator)
	io.Varint32(&pk.WorldGameMode)
	io.Bool(&pk.Hardcore)
	io.Varint32(&pk.Difficulty)
	io.BlockPos(&pk.WorldSpawn)
	io.Bool(&pk.AchievementsDisabled)
	io.Varint32(&pk.EditorWorldType)
	io.Bool(&pk.CreatedInEditor)
	io.Bool(&pk.ExportedFromEditor)
	io.Int8(&pk.EditorLevelMigrationVersion)
	io.Varint32(&pk.DayCycleLockTime)
	io.Varuint32(&pk.EducationEditionOffer)
	io.Bool(&pk.EducationFeaturesEnabled)
	io.String(&pk.EducationProductID)
	io.Float32(&pk.RainLevel)
	io.Float32(&pk.LightningLevel)
	io.Bool(&pk.ConfirmedPlatformLockedContent)
	io.Bool(&pk.MultiPlayerGame)
	io.Bool(&pk.LANBroadcastEnabled)
	io.Varint32(&pk.XBLBroadcastMode)
	io.Varint32(&pk.PlatformBroadcastMode)
	io.Bool(&pk.CommandsEnabled)
	io.Bool(&pk.TexturePackRequired)
	protocol.FuncSlice(io, &pk.GameRules, io.GameRule)
	protocol.SliceUint32Length(io, &pk.Experiments)
	io.Bool(&pk.ExperimentsPreviouslyToggled)
	io.Bool(&pk.BonusChestEnabled)
	io.Bool(&pk.StartWithMapEnabled)
	io.Uint8(&pk.PlayerPermissions)
	io.Int32(&pk.ServerChunkTickRadius)
	io.Bool(&pk.HasLockedBehaviourPack)
	io.Bool(&pk.HasLockedTexturePack)
	io.Bool(&pk.FromLockedWorldTemplate)
	io.Bool(&pk.MSAGamerTagsOnly)
	io.Bool(&pk.FromWorldTemplate)
	io.Bool(&pk.WorldTemplateSettingsLocked)
	io.Bool(&pk.OnlySpawnV1Villagers)
	io.Bool(&pk.PersonaDisabled)
	io.Bool(&pk.CustomSkinsDisabled)
	io.Bool(&pk.EmoteChatMuted)
	io.String(&pk.BaseGameVersion)
	io.Int32(&pk.LimitedWorldWidth)
	io.Int32(&pk.LimitedWorldDepth)
	io.Bool(&pk.NewNether)
	protocol.Single(io, &pk.EducationSharedResourceURI)
	protocol.OptionalFunc(io, &pk.ForceExperimentalGameplay, io.Bool)
	io.Uint8(&pk.ChatRestrictionLevel)
	io.Bool(&pk.DisablePlayerInteractions)
	io.Varint32(&pk.ServerEditorConnectionPolicy)
	io.Bool(&pk.AllowAnonymousBlockDropsInEditorWorlds)
	io.String(&pk.LevelID)
	io.String(&pk.WorldName)
	io.String(&pk.TemplateContentIdentity)
	io.Bool(&pk.Trial)
	protocol.PlayerMoveSettings(io, &pk.PlayerMovementSettings)
	io.Int64(&pk.Time)
	io.Varint32(&pk.EnchantmentSeed)
	protocol.Slice(io, &pk.Blocks)
	io.String(&pk.MultiPlayerCorrelationID)
	io.Bool(&pk.ServerAuthoritativeInventory)
	io.String(&pk.GameVersion)
	io.NBT(&pk.PropertyData, nbt.NetworkLittleEndian)
	io.Uint64(&pk.ServerBlockStateChecksum)
	io.UUID(&pk.WorldTemplateID)
	io.Bool(&pk.ClientSideGeneration)
	io.Bool(&pk.UseBlockNetworkIDHashes)
	io.Bool(&pk.ServerAuthoritativeSound)
	protocol.OptionalFunc(io, &pk.ServerJoinInformation, func(x *protocol.ServerJoinInformation) {
		protocol.OptionalMarshaler(io, &x.GatheringJoinInfo)
		protocol.OptionalMarshaler(io, &x.StoreEntryPointInfo)
		protocol.OptionalMarshaler(io, &x.PresenceInfo)
	})
	io.String(&pk.ServerID)
	io.String(&pk.ScenarioID)
	io.String(&pk.WorldID)
	io.String(&pk.OwnerID)
}
func marshalSetPassengerOfBlock(io protocol.IO, pk *packet.SetPassengerOfBlock) {
	io.ActorUniqueID(&pk.EntityUniqueID)
	protocol.OptionalFunc(io, &pk.PassengerOfBlock, func(x *protocol.PassengerOfBlockData) {
		io.BlockPos(&x.BlockPosition)
		io.Vec3(&x.Offset)
		io.Float32(&x.Rotation)
		io.Float32(&x.RotationLimit)
		io.Uint8(&x.EmoteType)
	})
}
func marshalCommandOutput(io protocol.IO, pk *packet.CommandOutput) {
	protocol.CommandOriginData(io, &pk.CommandOrigin)
	outputTypeStr := commandOutputTypeToString(pk.OutputType)
	io.String(&outputTypeStr)
	commandOutputTypeFromString(io, &pk.OutputType, outputTypeStr)
	io.Uint32(&pk.SuccessCount)
	protocol.FuncSlice(io, &pk.OutputMessages, func(x *protocol.CommandOutputMessage) {
		io.String(&x.Message)
		io.Bool(&x.Success)
		protocol.FuncSlice(io, &x.Parameters, io.String)
	})
	protocol.OptionalFunc(io, &pk.DataSet, io.String)
}

func commandOutputTypeToString(x byte) string {
	switch x {
	case packet.CommandOutputTypeNone:
		return "none"
	case packet.CommandOutputTypeLastOutput:
		return "lastoutput"
	case packet.CommandOutputTypeSilent:
		return "silent"
	case packet.CommandOutputTypeAllOutput:
		return "alloutput"
	case packet.CommandOutputTypeDataSet:
		return "dataset"
	default:
		return "unknown"
	}
}

func commandOutputTypeFromString(io protocol.IO, x *byte, s string) {
	switch s {
	case "none":
		*x = packet.CommandOutputTypeNone
	case "lastoutput":
		*x = packet.CommandOutputTypeLastOutput
	case "silent":
		*x = packet.CommandOutputTypeSilent
	case "alloutput":
		*x = packet.CommandOutputTypeAllOutput
	case "dataset":
		*x = packet.CommandOutputTypeDataSet
	default:
		io.InvalidValue(s, "outputType", "unknown type")
	}
}
func marshalResourcePackStack(io protocol.IO, pk *packet.ResourcePackStack) {
	io.Bool(&pk.TexturePackRequired)
	protocol.Slice(io, &pk.TexturePacks)
	io.String(&pk.BaseGameVersion)
	protocol.SliceUint32Length(io, &pk.Experiments)
	io.Bool(&pk.ExperimentsPreviouslyToggled)
	_, reading := io.(interface{ SliceLength(uint32, uint32) })
	EditorPacks(io, pk, reading)
}

type wire2225 struct {
	packet.Packet
	write func(protocol.IO)
}

func (p *wire2225) Marshal(io protocol.IO) { p.write(io) }
func Wrap2225(pk packet.Packet) packet.Packet {
	switch p := pk.(type) {
	case *packet.Text:
		return &wire2225{p, func(io protocol.IO) { marshalText(io, p) }}
	case *packet.NetworkSettings:
		return &wire2225{p, func(io protocol.IO) { marshalNetworkSettings(io, p) }}
	case *packet.PlaySound:
		return &wire2225{p, func(io protocol.IO) { marshalPlaySound(io, p) }}
	case *packet.Transfer:
		return &wire2225{p, func(io protocol.IO) { marshalTransfer(io, p) }}
	case *packet.CommandBlockUpdate:
		return &wire2225{p, func(io protocol.IO) { marshalCommandBlockUpdate(io, p) }}
	case *packet.StructureBlockUpdate:
		return &wire2225{p, func(io protocol.IO) { marshalStructureBlockUpdate(io, p) }}
	case *packet.StartGame:
		return &wire2225{p, func(io protocol.IO) { marshalStartGame(io, p) }}
	case *packet.SetPassengerOfBlock:
		return &wire2225{p, func(io protocol.IO) { marshalSetPassengerOfBlock(io, p) }}
	case *packet.CommandOutput:
		return &wire2225{p, func(io protocol.IO) { marshalCommandOutput(io, p) }}
	case *packet.ResourcePackStack:
		return &wire2225{p, func(io protocol.IO) { marshalResourcePackStack(io, p) }}
	}
	return pk
}
func Unwrap2225(pk packet.Packet) packet.Packet {
	if wrapped, ok := pk.(*wire2225); ok {
		return wrapped.Packet
	}
	return pk
}

func EditorPacks(io protocol.IO, pk *packet.ResourcePackStack, reading bool) {
	editor := pk.EditorPackTypes != packet.EditorPackTypeNone
	io.Bool(&editor)
	if reading {
		pk.EditorPackTypes = packet.EditorPackTypeNone
		if editor {
			pk.EditorPackTypes = packet.EditorPackTypeCore
		}
	}
}

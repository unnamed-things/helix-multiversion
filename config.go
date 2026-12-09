package multiversion

import (
	"fmt"
	"maps"

	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/version"
	"github.com/unnamed-things/helix-multiversion/mapping"
)

// Config selects historical adapters and connects Helix hash-encoded chunks
// to their target palette conversion. The listener accepts native separately.
type Config struct {
	// MinimumProtocol is an inclusive protocol ID floor. Zero enables the full
	// supported catalogue. A floor never adds support for an unlisted protocol.
	MinimumProtocol        int32
	ExtraDimensionSections map[int32]int
}

// Validate rejects a floor that cannot be enforced by the native listener.
func (c Config) Validate() error {
	for dim, sections := range c.ExtraDimensionSections {
		if dim >= 0 && dim <= 2 || sections < 1 || sections > 64 {
			return fmt.Errorf("invalid extra dimension %d with %d sections", dim, sections)
		}
	}
	if c.MinimumProtocol < 0 || c.MinimumProtocol > protocol.CurrentProtocol {
		return fmt.Errorf("minimum protocol must be between 0 and %d, got %d", protocol.CurrentProtocol, c.MinimumProtocol)
	}
	return nil
}

// ProtocolsWithRegistries builds the supported catalogue and applies the
// configured floor before a listener accepts either modern or Login-first
// clients. Hash registries also enable uncached chunk palette conversion for
// modern historical adapters. Do not pre-convert these chunks in the caller.
// The existing package function retains its unrestricted behaviour.
func (c Config) ProtocolsWithRegistries(native mapping.BlockRegistry, items []protocol.ItemEntry) ([]version.Protocol, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	protocols, err := ProtocolsWithRegistries(native, items)
	if err != nil {
		return nil, err
	}
	if _, hashed := native.(mapping.BlockHashRegistry); hashed {
		sections := maps.Clone(c.ExtraDimensionSections)
		for _, p := range protocols {
			if lazy, ok := p.(*lazyProtocol); ok {
				lazy.hashedChunks = true
				lazy.extraSections = sections
			}
		}
	}
	return c.selectProtocols(protocols), nil
}

func (c Config) selectProtocols(protocols []version.Protocol) []version.Protocol {
	selected := make([]version.Protocol, 0, len(protocols))
	for _, p := range protocols {
		if p.ID() >= c.MinimumProtocol {
			selected = append(selected, p)
		}
	}
	// gophertunnel appends native to the configured slice per connection.
	// Do not expose spare capacity shared by concurrent listener accepts.
	return selected[:len(selected):len(selected)]
}

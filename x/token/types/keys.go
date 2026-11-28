package types

import (
	"cosmossdk.io/collections"
	"github.com/IT-Kamianets/blockchain-core/conventions"
)

const (
	// ModuleName is the name of the module, its store key and its module
	// account.
	ModuleName = "token"

	// StoreKey is the key of the module store.
	StoreKey = ModuleName

	// GovModuleName is the name of the governance module, the default
	// authority. It is repeated here to avoid depending on x/gov.
	GovModuleName = "gov"
)

// Prefixes of the module store.
var (
	ParamsKey        = collections.NewPrefix(0)
	DenomsKey        = collections.NewPrefix(1)
	CreatorDenomsKey = collections.NewPrefix(2)
)

// Event types, named with the framework conventions: token_<action>.
var (
	EventTypeDenomCreated = conventions.MustEventType(ModuleName, "denom_created")
	EventTypeMinted       = conventions.MustEventType(ModuleName, "minted")
	EventTypeBurned       = conventions.MustEventType(ModuleName, "burned")
	EventTypeAdminChanged = conventions.MustEventType(ModuleName, "admin_changed")
	EventTypeMetadataSet  = conventions.MustEventType(ModuleName, "metadata_set")
)

// AttributeKeyMaxSupply is the event attribute with the supply cap of a new
// denom. The other attribute keys come from the framework conventions.
const AttributeKeyMaxSupply = "max_supply"

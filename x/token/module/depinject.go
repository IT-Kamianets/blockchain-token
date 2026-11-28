package token

import (
	"cosmossdk.io/core/address"
	"cosmossdk.io/core/appmodule"
	"cosmossdk.io/core/store"
	"cosmossdk.io/depinject"
	"cosmossdk.io/depinject/appconfig"
	"github.com/cosmos/cosmos-sdk/codec"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/IT-Kamianets/blockchain-token/x/token/keeper"
	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

var _ depinject.OnePerModuleType = AppModule{}

// IsOnePerModuleType implements depinject.OnePerModuleType.
func (AppModule) IsOnePerModuleType() {}

func init() {
	appconfig.Register(&types.Module{}, appconfig.Provide(ProvideModule))
}

// ModuleInputs are what the module needs from the app.
type ModuleInputs struct {
	depinject.In

	Config       *types.Module
	StoreService store.KVStoreService
	Cdc          codec.Codec
	AddressCodec address.Codec

	AuthKeeper types.AuthKeeper
	BankKeeper types.BankKeeper
	// RoleChecker is the identity module's keeper when it is in the app.
	RoleChecker types.RoleChecker `optional:"true"`
}

// ModuleOutputs are what the module gives the app.
type ModuleOutputs struct {
	depinject.Out

	TokenKeeper keeper.Keeper
	Module      appmodule.AppModule
}

// ProvideModule creates the keeper and the module for depinject. The
// authority defaults to the governance module.
func ProvideModule(in ModuleInputs) ModuleOutputs {
	authority := authtypes.NewModuleAddress(types.GovModuleName)
	if in.Config.Authority != "" {
		authority = authtypes.NewModuleAddressOrBech32Address(in.Config.Authority)
	}
	k := keeper.NewKeeper(in.StoreService, in.Cdc, in.AddressCodec, authority, in.BankKeeper)
	if in.RoleChecker != nil {
		k = k.WithRoleChecker(in.RoleChecker)
	}
	return ModuleOutputs{TokenKeeper: k, Module: NewAppModule(in.Cdc, k, in.AuthKeeper, in.BankKeeper)}
}

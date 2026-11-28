package token_test

import (
	"testing"

	"cosmossdk.io/core/appmodule"
	"cosmossdk.io/depinject"
	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/types/module"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/IT-Kamianets/blockchain-testing/chaintest"

	idkeeper "github.com/IT-Kamianets/blockchain-identity/x/identity/keeper"
	identity "github.com/IT-Kamianets/blockchain-identity/x/identity/module"
	idtypes "github.com/IT-Kamianets/blockchain-identity/x/identity/types"

	"github.com/IT-Kamianets/blockchain-token/x/token/keeper"
	token "github.com/IT-Kamianets/blockchain-token/x/token/module"
	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

// The creator_role parameter with the real identity module.
func TestCreatorRoleWithIdentity(t *testing.T) {
	app := chaintest.NewApp(t, chaintest.Options{
		Spec:           spec,
		StoreKeys:      []string{types.StoreKey, idtypes.StoreKey},
		ModuleAccounts: map[string][]string{types.ModuleName: {authtypes.Minter, authtypes.Burner}},
		Codecs:         []module.AppModuleBasic{token.AppModule{}, identity.AppModule{}},
		Modules: func(a *chaintest.App) map[string]appmodule.AppModule {
			ik := idkeeper.NewKeeper(a.StoreService(idtypes.StoreKey), a.Codec, a.AddressCodec, a.AuthorityBytes())
			tk := keeper.NewKeeper(a.StoreService(types.StoreKey), a.Codec, a.AddressCodec, a.AuthorityBytes(), a.BankKeeper).WithRoleChecker(ik)
			return map[string]appmodule.AppModule{
				idtypes.ModuleName: identity.NewAppModule(a.Codec, ik, a.AccountKeeper, a.BankKeeper),
				types.ModuleName:   token.NewAppModule(a.Codec, tk, a.AccountKeeper, a.BankKeeper),
			}
		},
	})
	alice, bob := app.Address(app.Account("alice")), app.Address(app.Account("bob"))

	app.MustDeliver(&idtypes.MsgSetRole{Authority: app.Authority, Role: idtypes.Role{Name: "issuer"}})
	app.MustDeliver(&idtypes.MsgGrantRole{Granter: app.Authority, Role: "issuer", Account: alice})
	p := types.DefaultParams()
	p.CreatorRole = "issuer"
	app.MustDeliver(&types.MsgUpdateParams{Authority: app.Authority, Params: p})

	app.MustDeliver(&types.MsgCreateDenom{Creator: alice, Subdenom: "points"})
	if _, err := app.Deliver(&types.MsgCreateDenom{Creator: bob, Subdenom: "points"}); !types.IsErr(err, types.ErrCreatorNotAllow) {
		t.Fatalf("bob has no role: %v", err)
	}
	app.MustDeliver(&idtypes.MsgRevokeRole{Granter: app.Authority, Role: "issuer", Account: alice})
	if _, err := app.Deliver(&types.MsgCreateDenom{Creator: alice, Subdenom: "gold"}); !types.IsErr(err, types.ErrCreatorNotAllow) {
		t.Fatalf("revoked role: %v", err)
	}
}

// depinject gives the token module the identity keeper when both are in the
// app, and nothing when identity is missing.
func TestDepinjectWiresTheRoleChecker(t *testing.T) {
	build := func(withIdentity bool) keeper.Keeper {
		mods := []chaintest.ExtraModule{{Name: types.ModuleName, Config: &types.Module{}, Permissions: []string{authtypes.Minter, authtypes.Burner}}}
		if withIdentity {
			mods = append(mods, chaintest.ExtraModule{Name: idtypes.ModuleName, Config: &idtypes.Module{}})
		}
		var (
			builder *runtime.AppBuilder
			k       keeper.Keeper
		)
		cfg := chaintest.AppConfig(chaintest.AppConfigOptions{Prefix: "demo", Modules: mods})
		if err := depinject.Inject(depinject.Configs(cfg, depinject.Supply(log.NewNopLogger())), &builder, &k); err != nil {
			t.Fatal(err)
		}
		return k
	}
	if !build(true).HasRoleChecker() {
		t.Fatal("with identity in the app the token keeper must get the role checker")
	}
	if build(false).HasRoleChecker() {
		t.Fatal("without identity there is no role checker")
	}
}

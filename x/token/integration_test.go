package token_test

import (
	"context"
	"os"
	"testing"
	"time"

	"cosmossdk.io/core/appmodule"
	"cosmossdk.io/math"
	"github.com/IT-Kamianets/blockchain-core/upgrade"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"

	"github.com/IT-Kamianets/blockchain-testing/chaintest"

	"github.com/IT-Kamianets/blockchain-token/x/token/keeper"
	token "github.com/IT-Kamianets/blockchain-token/x/token/module"
	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

// These tests run the token module with the real bank and auth keepers of the
// Cosmos SDK, through blockchain-testing, on the chain spec in testdata.

const spec = "testdata/chain.yaml"

func TestMain(m *testing.M) {
	if err := chaintest.UsePrefix("demo"); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func newApp(t testing.TB, withUpgrade bool) (*chaintest.App, keeper.Keeper) {
	var k keeper.Keeper
	app := chaintest.NewApp(t, chaintest.Options{
		Spec:           spec,
		Upgrade:        withUpgrade,
		StoreKeys:      []string{types.StoreKey},
		ModuleAccounts: map[string][]string{types.ModuleName: {authtypes.Minter, authtypes.Burner}},
		Codecs:         []module.AppModuleBasic{token.AppModule{}},
		Modules: func(a *chaintest.App) map[string]appmodule.AppModule {
			k = keeper.NewKeeper(a.StoreService(types.StoreKey), a.Codec, a.AddressCodec, a.AuthorityBytes(), a.BankKeeper)
			return map[string]appmodule.AppModule{types.ModuleName: token.NewAppModule(a.Codec, k, a.AccountKeeper, a.BankKeeper)}
		},
	})
	return app, k
}

func TestTokenLifecycleWithRealBank(t *testing.T) {
	app, _ := newApp(t, false)
	alice, bob := app.Account("alice"), app.Account("bob")

	// Governance sets a creation fee in the native coin.
	fee := sdk.NewCoins(sdk.NewInt64Coin(app.NativeDenom, 5_000_000))
	app.MustDeliver(&types.MsgUpdateParams{Authority: app.Authority, Params: types.NewParams(fee, nil)})
	supplyBefore := app.BankKeeper.GetSupply(app.Ctx(), app.NativeDenom).Amount

	res := app.MustDeliver(&types.MsgCreateDenom{Creator: app.Address(alice), Subdenom: "points", MaxSupply: math.NewInt(1000)})
	var created types.MsgCreateDenomResponse
	app.Unpack(res, &created)
	d := created.Denom
	if v, _ := res.Attribute(types.EventTypeDenomCreated, "max_supply"); v != "1000" {
		t.Fatalf("event max_supply %q", v)
	}
	if burned := supplyBefore.Sub(app.BankKeeper.GetSupply(app.Ctx(), app.NativeDenom).Amount); !burned.Equal(math.NewInt(5_000_000)) {
		t.Fatalf("the creation fee must be burned, supply fell by %s", burned)
	}

	app.MustDeliver(&types.MsgMint{Admin: app.Address(alice), Amount: sdk.NewInt64Coin(d, 600), Recipient: app.Address(bob)})
	if _, err := app.Deliver(&types.MsgMint{Admin: app.Address(alice), Amount: sdk.NewInt64Coin(d, 401)}); !types.IsErr(err, types.ErrSupplyCap) {
		t.Fatalf("over the cap: %v", err)
	}

	// The token is an ordinary bank coin.
	app.MustDeliver(&banktypes.MsgSend{FromAddress: app.Address(bob), ToAddress: app.Address(alice), Amount: sdk.NewCoins(sdk.NewInt64Coin(d, 100))})
	app.MustDeliver(&types.MsgBurn{Admin: app.Address(alice), Amount: sdk.NewInt64Coin(d, 100)})
	if s := app.BankKeeper.GetSupply(app.Ctx(), d).Amount; !s.Equal(math.NewInt(500)) {
		t.Fatalf("supply %s", s)
	}

	// Blocked addresses (module accounts) never receive minted tokens.
	if _, err := app.Deliver(&types.MsgMint{
		Admin: app.Address(alice), Amount: sdk.NewInt64Coin(d, 1), Recipient: app.Address(authtypes.NewModuleAddress(types.ModuleName)),
	}); !types.IsErr(err, types.ErrBlockedAddress) {
		t.Fatalf("mint to a module account: %v", err)
	}

	app.MustDeliver(&types.MsgChangeAdmin{Admin: app.Address(alice), Denom: d})
	if _, err := app.Deliver(&types.MsgMint{Admin: app.Address(alice), Amount: sdk.NewInt64Coin(d, 1)}); !types.IsErr(err, types.ErrAdminRenounced) {
		t.Fatalf("after renounce: %v", err)
	}

	q := types.NewQueryClient(app.QueryConn())
	got, err := q.DenomsFromCreator(context.Background(), &types.QueryDenomsFromCreatorRequest{Creator: app.Address(alice)})
	if err != nil || len(got.Denoms) != 1 || got.Denoms[0] != d {
		t.Fatalf("denoms from creator %v %v", got, err)
	}
}

func TestCreationFeeNeedsFunds(t *testing.T) {
	app, _ := newApp(t, false)
	poor := app.Account("nobody")
	fee := sdk.NewCoins(sdk.NewInt64Coin(app.NativeDenom, 1))
	app.MustDeliver(&types.MsgUpdateParams{Authority: app.Authority, Params: types.NewParams(fee, nil)})
	if _, err := app.Deliver(&types.MsgCreateDenom{Creator: app.Address(poor), Subdenom: "gold"}); err == nil {
		t.Fatal("creating a denom without funds for the fee must fail")
	}
	q := types.NewQueryClient(app.QueryConn())
	if res, _ := q.Denoms(context.Background(), &types.QueryDenomsRequest{}); len(res.Denoms) != 0 {
		t.Fatal("a failed creation must leave no denom behind")
	}
}

func TestGenesisRoundTripWithBank(t *testing.T) {
	build := func(t testing.TB) *chaintest.App { app, _ := newApp(t, false); return app }
	chaintest.GenesisRoundTrip(t, build, func(app *chaintest.App) {
		alice := app.Account("alice")
		res := app.MustDeliver(&types.MsgCreateDenom{Creator: app.Address(alice), Subdenom: "points", MaxSupply: math.NewInt(50)})
		var c types.MsgCreateDenomResponse
		app.Unpack(res, &c)
		app.MustDeliver(&types.MsgMint{Admin: app.Address(alice), Amount: sdk.NewInt64Coin(c.Denom, 20)})
		app.MustDeliver(&types.MsgCreateDenom{Creator: app.Address(app.Account("bob")), Subdenom: "gold"})
	})
}

func TestUpgradeKeepsDenoms(t *testing.T) {
	app, k := newApp(t, true)
	reg := upgrade.NewRegistry()
	reg.MustAdd(upgrade.Upgrade{
		Name: "v0.2.0",
		Handler: func(ctx context.Context, _ upgradetypes.Plan, vm module.VersionMap) (module.VersionMap, error) {
			return app.Modules().RunMigrations(ctx, app.Configurator(), vm)
		},
	})
	var d string
	chaintest.RehearseUpgrade(t, app, chaintest.UpgradeRehearsal{
		Registry: reg,
		Name:     "v0.2.0",
		Before: func(a *chaintest.App) {
			res := a.MustDeliver(&types.MsgCreateDenom{Creator: a.Address(a.Account("alice")), Subdenom: "points"})
			var c types.MsgCreateDenomResponse
			a.Unpack(res, &c)
			d = c.Denom
		},
		After: func(a *chaintest.App) {
			if _, err := k.GetDenom(a.Context(), d); err != nil {
				t.Errorf("denom lost in the upgrade: %v", err)
			}
		},
	})
}

func TestModuleRunsOnANetwork(t *testing.T) {
	if testing.Short() {
		t.Skip("starts a network")
	}
	n := chaintest.Network(t, chaintest.NetworkOptions{
		AppConfig: chaintest.AppConfig(chaintest.AppConfigOptions{
			Prefix: "demo",
			Modules: []chaintest.ExtraModule{{
				Name:        types.ModuleName,
				Config:      &types.Module{},
				Permissions: []string{authtypes.Minter, authtypes.Burner},
			}},
		}),
		Spec: spec,
	})
	if _, err := n.WaitForHeightWithTimeout(2, time.Minute); err != nil {
		t.Fatal(err)
	}
	q := types.NewQueryClient(n.Validators[0].ClientCtx)
	res, err := q.Params(context.Background(), &types.QueryParamsRequest{})
	if err != nil {
		t.Fatalf("token params over gRPC: %v", err)
	}
	if !res.Params.Equal(types.DefaultParams()) {
		t.Fatalf("params %v", res.Params)
	}
}

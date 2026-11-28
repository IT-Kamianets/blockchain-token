package keeper_test

import (
	"context"
	"fmt"
	"testing"

	"cosmossdk.io/math"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/IT-Kamianets/blockchain-token/x/token/keeper"
	token "github.com/IT-Kamianets/blockchain-token/x/token/module"
	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

// mockBank is an in-memory bank keeper: balances, supply, metadata and
// blocked addresses, with the same failure modes as the real one.
type mockBank struct {
	balances map[string]sdk.Coins
	supply   sdk.Coins
	metadata map[string]banktypes.Metadata
	blocked  map[string]bool
}

func newMockBank() *mockBank {
	return &mockBank{balances: map[string]sdk.Coins{}, metadata: map[string]banktypes.Metadata{}, blocked: map[string]bool{}}
}

func moduleKey(name string) string { return authtypes.NewModuleAddress(name).String() }

func (b *mockBank) sub(key string, amt sdk.Coins) error {
	bal := b.balances[key]
	if !bal.IsAllGTE(amt) {
		return fmt.Errorf("insufficient funds: %s < %s", bal, amt)
	}
	b.balances[key] = bal.Sub(amt...)
	return nil
}

func (b *mockBank) MintCoins(_ context.Context, m string, amt sdk.Coins) error {
	b.balances[moduleKey(m)] = b.balances[moduleKey(m)].Add(amt...)
	b.supply = b.supply.Add(amt...)
	return nil
}

func (b *mockBank) BurnCoins(_ context.Context, m string, amt sdk.Coins) error {
	if err := b.sub(moduleKey(m), amt); err != nil {
		return err
	}
	b.supply = b.supply.Sub(amt...)
	return nil
}

func (b *mockBank) SendCoinsFromModuleToAccount(_ context.Context, m string, to sdk.AccAddress, amt sdk.Coins) error {
	if err := b.sub(moduleKey(m), amt); err != nil {
		return err
	}
	b.balances[to.String()] = b.balances[to.String()].Add(amt...)
	return nil
}

func (b *mockBank) SendCoinsFromAccountToModule(_ context.Context, from sdk.AccAddress, m string, amt sdk.Coins) error {
	if err := b.sub(from.String(), amt); err != nil {
		return err
	}
	b.balances[moduleKey(m)] = b.balances[moduleKey(m)].Add(amt...)
	return nil
}

func (b *mockBank) GetSupply(_ context.Context, denom string) sdk.Coin {
	return sdk.NewCoin(denom, b.supply.AmountOf(denom))
}

func (b *mockBank) HasSupply(_ context.Context, denom string) bool {
	return b.supply.AmountOf(denom).IsPositive()
}

func (b *mockBank) GetDenomMetaData(_ context.Context, denom string) (banktypes.Metadata, bool) {
	m, ok := b.metadata[denom]
	return m, ok
}

func (b *mockBank) SetDenomMetaData(_ context.Context, m banktypes.Metadata) { b.metadata[m.Base] = m }

func (b *mockBank) BlockedAddr(addr sdk.AccAddress) bool { return b.blocked[addr.String()] }

func (b *mockBank) SpendableCoins(_ context.Context, addr sdk.AccAddress) sdk.Coins {
	return b.balances[addr.String()]
}

type fixture struct {
	ctx    sdk.Context
	k      keeper.Keeper
	msgs   types.MsgServer
	q      types.QueryServer
	bank   *mockBank
	gov    string
	alice  string
	bob    string
	carol  string
	native string
}

func addr(n byte) string {
	b := make([]byte, 20)
	b[19] = n
	return sdk.AccAddress(b).String()
}

func setup(t *testing.T) *fixture {
	t.Helper()
	enc := moduletestutil.MakeTestEncodingConfig(token.AppModule{})
	ac := addresscodec.NewBech32Codec(sdk.GetConfig().GetBech32AccountAddrPrefix())
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ctx := testutil.DefaultContextWithDB(t, key, storetypes.NewTransientStoreKey("transient_test")).Ctx
	bank := newMockBank()
	gov := authtypes.NewModuleAddress(types.GovModuleName)
	k := keeper.NewKeeper(runtime.NewKVStoreService(key), enc.Codec, ac, gov, bank)
	if err := k.Params.Set(ctx, types.DefaultParams()); err != nil {
		t.Fatal(err)
	}
	return &fixture{
		ctx: ctx, k: k, msgs: keeper.NewMsgServerImpl(k), q: keeper.NewQueryServerImpl(k), bank: bank,
		gov: gov.String(), alice: addr(1), bob: addr(2), carol: addr(3), native: "udemo",
	}
}

func (f *fixture) create(t *testing.T, creator, sub string, maxSupply int64) string {
	t.Helper()
	res, err := f.msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: creator, Subdenom: sub, MaxSupply: math.NewInt(maxSupply)})
	if err != nil {
		t.Fatalf("create %s: %v", sub, err)
	}
	return res.Denom
}

func coin(denom string, n int64) sdk.Coin { return sdk.NewCoin(denom, math.NewInt(n)) }

func hasEvent(ctx sdk.Context, typ string) bool {
	for _, e := range ctx.EventManager().Events() {
		if e.Type == typ {
			return true
		}
	}
	return false
}

func wantErr(t *testing.T, err, target error) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %v, got nil", target)
	}
	if !types.IsErr(err, target) {
		t.Fatalf("expected %v, got %v", target, err)
	}
}

// ---------------- params ----------------

func TestParamsValidate(t *testing.T) {
	a := addr(1)
	cases := []struct {
		name string
		p    types.Params
		ok   bool
	}{
		{"default", types.DefaultParams(), true},
		{"fee and creators", types.NewParams(sdk.NewCoins(coin("udemo", 10)), []string{a}), true},
		{"bad fee", types.Params{CreationFee: sdk.Coins{{Denom: "udemo", Amount: math.NewInt(-1)}}}, false},
		{"bad creator", types.NewParams(nil, []string{"nope"}), false},
		{"duplicate creator", types.NewParams(nil, []string{a, a}), false},
	}
	for _, c := range cases {
		if err := c.p.Validate(); (err == nil) != c.ok {
			t.Errorf("%s: Validate() = %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestUpdateParams(t *testing.T) {
	f := setup(t)
	p := types.NewParams(sdk.NewCoins(coin(f.native, 100)), nil)
	if _, err := f.msgs.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: f.gov, Params: p}); err != nil {
		t.Fatal(err)
	}
	got, _ := f.k.Params.Get(f.ctx)
	if !got.Equal(p) {
		t.Fatalf("params not stored: %v", got)
	}
	_, err := f.msgs.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: f.alice, Params: p})
	wantErr(t, err, types.ErrInvalidSigner)
	_, err = f.msgs.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: "bad", Params: p})
	wantErr(t, err, types.ErrInvalidAddress)
	_, err = f.msgs.UpdateParams(f.ctx, &types.MsgUpdateParams{Authority: f.gov, Params: types.NewParams(nil, []string{"x"})})
	wantErr(t, err, types.ErrInvalidParams)
}

// ---------------- create ----------------

func TestCreateDenom(t *testing.T) {
	f := setup(t)
	d := f.create(t, f.alice, "points", 1000)
	if d != "factory/"+f.alice+"/points" {
		t.Fatalf("denom name %s", d)
	}
	rec, err := f.k.GetDenom(f.ctx, d)
	if err != nil || rec.Admin != f.alice || rec.Creator != f.alice || !rec.MaxSupply.Equal(math.NewInt(1000)) {
		t.Fatalf("record %+v %v", rec, err)
	}
	m, ok := f.bank.GetDenomMetaData(f.ctx, d)
	if !ok || m.Base != d || m.Symbol != "POINTS" {
		t.Fatalf("metadata %+v", m)
	}
	if err := m.Validate(); err != nil {
		t.Fatalf("default metadata must be valid bank metadata: %v", err)
	}
	if !hasEvent(f.ctx, types.EventTypeDenomCreated) {
		t.Error("no denom_created event")
	}

	_, err = f.msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: f.alice, Subdenom: "points"})
	wantErr(t, err, types.ErrDenomExists)
	_, err = f.msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: f.alice, Subdenom: "x"})
	wantErr(t, err, types.ErrInvalidDenom)
	_, err = f.msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: "bad", Subdenom: "gold"})
	wantErr(t, err, types.ErrInvalidAddress)
	_, err = f.msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: f.alice, Subdenom: "gold", MaxSupply: math.NewInt(-5)})
	wantErr(t, err, types.ErrInvalidAmount)

	// A nil max supply (field left out of the transaction) means no cap.
	res, err := f.msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: f.bob, Subdenom: "gold"})
	if err != nil {
		t.Fatal(err)
	}
	if rec, _ := f.k.GetDenom(f.ctx, res.Denom); rec.HasCap() {
		t.Error("nil max supply must mean no cap")
	}
}

func TestCreateDenomFeeAndAllowedCreators(t *testing.T) {
	f := setup(t)
	fee := sdk.NewCoins(coin(f.native, 100))
	if err := f.k.Params.Set(f.ctx, types.NewParams(fee, []string{f.alice})); err != nil {
		t.Fatal(err)
	}
	_, err := f.msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: f.bob, Subdenom: "gold"})
	wantErr(t, err, types.ErrCreatorNotAllow)

	if _, err := f.msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: f.alice, Subdenom: "gold"}); err == nil {
		t.Fatal("creating without funds for the fee must fail")
	}
	f.bank.balances[f.alice] = sdk.NewCoins(coin(f.native, 150))
	f.bank.supply = sdk.NewCoins(coin(f.native, 150))
	f.create(t, f.alice, "gold", 0)
	if got := f.bank.balances[f.alice].AmountOf(f.native); !got.Equal(math.NewInt(50)) {
		t.Fatalf("fee not taken, balance %s", got)
	}
	if got := f.bank.supply.AmountOf(f.native); !got.Equal(math.NewInt(50)) {
		t.Fatalf("fee not burned, supply %s", got)
	}
}

// ---------------- mint and burn ----------------

func TestMint(t *testing.T) {
	f := setup(t)
	d := f.create(t, f.alice, "points", 1000)

	if _, err := f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin(d, 400), Recipient: f.bob}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin(d, 100)}); err != nil {
		t.Fatal(err)
	}
	if b := f.bank.balances[f.bob].AmountOf(d); !b.Equal(math.NewInt(400)) {
		t.Fatalf("bob has %s", b)
	}
	if b := f.bank.balances[f.alice].AmountOf(d); !b.Equal(math.NewInt(100)) {
		t.Fatalf("an empty recipient must mean the admin, alice has %s", b)
	}
	if !hasEvent(f.ctx, types.EventTypeMinted) {
		t.Error("no minted event")
	}

	// Exactly up to the cap is fine, one more is not.
	if _, err := f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin(d, 500)}); err != nil {
		t.Fatalf("minting up to the cap: %v", err)
	}
	_, err := f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin(d, 1)})
	wantErr(t, err, types.ErrSupplyCap)

	_, err = f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.bob, Amount: coin(d, 1)})
	wantErr(t, err, types.ErrUnauthorized)
	_, err = f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin("factory/"+f.alice+"/nothing", 1)})
	wantErr(t, err, types.ErrDenomNotFound)
	_, err = f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: sdk.Coin{Denom: d, Amount: math.ZeroInt()}})
	wantErr(t, err, types.ErrInvalidAmount)
}

func TestMintChecksRecipient(t *testing.T) {
	f := setup(t)
	d := f.create(t, f.alice, "points", 0)
	_, err := f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin(d, 1), Recipient: "bad"})
	wantErr(t, err, types.ErrInvalidAddress)
	f.bank.blocked[f.carol] = true
	_, err = f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin(d, 1), Recipient: f.carol})
	wantErr(t, err, types.ErrBlockedAddress)
	// Without a cap any amount may be minted.
	if _, err := f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin(d, 1_000_000_000)}); err != nil {
		t.Fatal(err)
	}
}

func TestBurn(t *testing.T) {
	f := setup(t)
	d := f.create(t, f.alice, "points", 0)
	if _, err := f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin(d, 100)}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.msgs.Burn(f.ctx, &types.MsgBurn{Admin: f.alice, Amount: coin(d, 30)}); err != nil {
		t.Fatal(err)
	}
	if s := f.bank.GetSupply(f.ctx, d).Amount; !s.Equal(math.NewInt(70)) {
		t.Fatalf("supply %s", s)
	}
	if !hasEvent(f.ctx, types.EventTypeBurned) {
		t.Error("no burned event")
	}
	if _, err := f.msgs.Burn(f.ctx, &types.MsgBurn{Admin: f.alice, Amount: coin(d, 71)}); err == nil {
		t.Fatal("burning more than the balance must fail")
	}
	_, err := f.msgs.Burn(f.ctx, &types.MsgBurn{Admin: f.bob, Amount: coin(d, 1)})
	wantErr(t, err, types.ErrUnauthorized)
	_, err = f.msgs.Burn(f.ctx, &types.MsgBurn{Admin: f.alice, Amount: sdk.Coin{Denom: d, Amount: math.NewInt(-1)}})
	wantErr(t, err, types.ErrInvalidAmount)
}

// ---------------- admin and metadata ----------------

func TestChangeAdminAndRenounce(t *testing.T) {
	f := setup(t)
	d := f.create(t, f.alice, "points", 0)

	if _, err := f.msgs.ChangeAdmin(f.ctx, &types.MsgChangeAdmin{Admin: f.alice, Denom: d, NewAdmin: f.bob}); err != nil {
		t.Fatal(err)
	}
	if !hasEvent(f.ctx, types.EventTypeAdminChanged) {
		t.Error("no admin_changed event")
	}
	_, err := f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.alice, Amount: coin(d, 1)})
	wantErr(t, err, types.ErrUnauthorized)
	if _, err := f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.bob, Amount: coin(d, 1)}); err != nil {
		t.Fatalf("new admin must mint: %v", err)
	}

	_, err = f.msgs.ChangeAdmin(f.ctx, &types.MsgChangeAdmin{Admin: f.bob, Denom: d, NewAdmin: "bad"})
	wantErr(t, err, types.ErrInvalidAddress)

	// Renouncing is final for every admin action.
	if _, err := f.msgs.ChangeAdmin(f.ctx, &types.MsgChangeAdmin{Admin: f.bob, Denom: d}); err != nil {
		t.Fatal(err)
	}
	_, err = f.msgs.Mint(f.ctx, &types.MsgMint{Admin: f.bob, Amount: coin(d, 1)})
	wantErr(t, err, types.ErrAdminRenounced)
	_, err = f.msgs.ChangeAdmin(f.ctx, &types.MsgChangeAdmin{Admin: f.bob, Denom: d, NewAdmin: f.bob})
	wantErr(t, err, types.ErrAdminRenounced)
	if rec, _ := f.k.GetDenom(f.ctx, d); rec.Admin != "" || rec.Creator != f.alice {
		t.Fatalf("record after renounce %+v", rec)
	}
}

func TestSetDenomMetadata(t *testing.T) {
	f := setup(t)
	d := f.create(t, f.alice, "points", 0)
	m := banktypes.Metadata{
		Description: "Loyalty points",
		DenomUnits:  []*banktypes.DenomUnit{{Denom: d, Exponent: 0}, {Denom: "points", Exponent: 2}},
		Base:        d,
		Display:     "points",
		Name:        "Points",
		Symbol:      "PTS",
	}
	if _, err := f.msgs.SetDenomMetadata(f.ctx, &types.MsgSetDenomMetadata{Admin: f.alice, Metadata: m}); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.bank.GetDenomMetaData(f.ctx, d); got.Symbol != "PTS" || got.Display != "points" {
		t.Fatalf("metadata %+v", got)
	}
	if !hasEvent(f.ctx, types.EventTypeMetadataSet) {
		t.Error("no metadata_set event")
	}

	bad := m
	bad.Display = "missing"
	_, err := f.msgs.SetDenomMetadata(f.ctx, &types.MsgSetDenomMetadata{Admin: f.alice, Metadata: bad})
	wantErr(t, err, types.ErrInvalidMetadata)
	_, err = f.msgs.SetDenomMetadata(f.ctx, &types.MsgSetDenomMetadata{Admin: f.bob, Metadata: m})
	wantErr(t, err, types.ErrUnauthorized)
	other := m
	other.Base = "factory/" + f.bob + "/points"
	_, err = f.msgs.SetDenomMetadata(f.ctx, &types.MsgSetDenomMetadata{Admin: f.alice, Metadata: other})
	wantErr(t, err, types.ErrDenomNotFound)
}

// ---------------- queries ----------------

func TestQueries(t *testing.T) {
	f := setup(t)
	a1 := f.create(t, f.alice, "aaa", 0)
	f.create(t, f.alice, "bbb", 10)
	f.create(t, f.bob, "ccc", 0)

	if res, err := f.q.Params(f.ctx, &types.QueryParamsRequest{}); err != nil || !res.Params.Equal(types.DefaultParams()) {
		t.Fatalf("params %v %v", res, err)
	}
	if res, err := f.q.Denom(f.ctx, &types.QueryDenomRequest{Denom: a1}); err != nil || res.Denom.Admin != f.alice {
		t.Fatalf("denom %v %v", res, err)
	}
	if _, err := f.q.Denom(f.ctx, &types.QueryDenomRequest{Denom: "factory/x/none"}); err == nil {
		t.Error("unknown denom must fail")
	}
	if _, err := f.q.Denom(f.ctx, &types.QueryDenomRequest{}); err == nil {
		t.Error("empty denom must fail")
	}
	if res, err := f.q.Denoms(f.ctx, &types.QueryDenomsRequest{}); err != nil || len(res.Denoms) != 3 {
		t.Fatalf("denoms %v %v", res, err)
	}
	res, err := f.q.DenomsFromCreator(f.ctx, &types.QueryDenomsFromCreatorRequest{Creator: f.alice})
	if err != nil || len(res.Denoms) != 2 {
		t.Fatalf("from creator %v %v", res, err)
	}
	if _, err := f.q.DenomsFromCreator(f.ctx, &types.QueryDenomsFromCreatorRequest{Creator: "bad"}); err == nil {
		t.Error("bad creator must fail")
	}
	for _, call := range []func() error{
		func() error { _, err := f.q.Params(f.ctx, nil); return err },
		func() error { _, err := f.q.Denoms(f.ctx, nil); return err },
		func() error { _, err := f.q.DenomsFromCreator(f.ctx, nil); return err },
		func() error { _, err := f.q.Denom(f.ctx, nil); return err },
	} {
		if call() == nil {
			t.Error("nil request must fail")
		}
	}
}

// ---------------- genesis ----------------

func TestGenesisRoundTrip(t *testing.T) {
	f := setup(t)
	f.create(t, f.alice, "points", 1000)
	d := f.create(t, f.bob, "gold", 0)
	if _, err := f.msgs.ChangeAdmin(f.ctx, &types.MsgChangeAdmin{Admin: f.bob, Denom: d}); err != nil {
		t.Fatal(err)
	}
	gs, err := f.k.ExportGenesis(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := gs.Validate(); err != nil {
		t.Fatalf("exported genesis must be valid: %v", err)
	}

	g := setup(t)
	if err := g.k.InitGenesis(g.ctx, *gs); err != nil {
		t.Fatal(err)
	}
	again, err := g.k.ExportGenesis(g.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Denoms) != 2 || !again.Params.Equal(gs.Params) {
		t.Fatalf("round trip lost data: %+v", again)
	}
	for i := range gs.Denoms {
		if gs.Denoms[i].String() != again.Denoms[i].String() {
			t.Fatalf("denom %d changed: %v != %v", i, gs.Denoms[i], again.Denoms[i])
		}
	}
	res, err := g.q.DenomsFromCreator(g.ctx, &types.QueryDenomsFromCreatorRequest{Creator: f.alice})
	if err != nil || len(res.Denoms) != 1 {
		t.Fatalf("creator index not rebuilt from genesis: %v %v", res, err)
	}
}

func TestGenesisValidate(t *testing.T) {
	a, b := addr(1), addr(2)
	good := types.Denom{Denom: "factory/" + a + "/points", Creator: a, Admin: a, MaxSupply: math.ZeroInt()}
	cases := []struct {
		name string
		gs   types.GenesisState
		ok   bool
	}{
		{"default", *types.DefaultGenesis(), true},
		{"one denom", types.GenesisState{Params: types.DefaultParams(), Denoms: []types.Denom{good}}, true},
		{"renounced", types.GenesisState{Params: types.DefaultParams(), Denoms: []types.Denom{func() types.Denom { d := good; d.Admin = ""; return d }()}}, true},
		{"duplicate", types.GenesisState{Params: types.DefaultParams(), Denoms: []types.Denom{good, good}}, false},
		{"bad params", types.GenesisState{Params: types.NewParams(nil, []string{"x"})}, false},
		{"bad name", types.GenesisState{Params: types.DefaultParams(), Denoms: []types.Denom{func() types.Denom { d := good; d.Denom = "points"; return d }()}}, false},
		{"creator mismatch", types.GenesisState{Params: types.DefaultParams(), Denoms: []types.Denom{func() types.Denom { d := good; d.Creator = b; return d }()}}, false},
		{"bad admin", types.GenesisState{Params: types.DefaultParams(), Denoms: []types.Denom{func() types.Denom { d := good; d.Admin = "x"; return d }()}}, false},
		{"negative cap", types.GenesisState{Params: types.DefaultParams(), Denoms: []types.Denom{func() types.Denom { d := good; d.MaxSupply = math.NewInt(-1); return d }()}}, false},
		{"nil cap", types.GenesisState{Params: types.DefaultParams(), Denoms: []types.Denom{func() types.Denom { d := good; d.MaxSupply = math.Int{}; return d }()}}, false},
	}
	for _, c := range cases {
		if err := c.gs.Validate(); (err == nil) != c.ok {
			t.Errorf("%s: Validate() = %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

// ---------------- creator role ----------------

type fakeRoles map[string]bool // "account/role" -> held

func (f fakeRoles) HasRole(_ context.Context, account, role string) (bool, error) {
	return f[account+"/"+role], nil
}

func TestCreatorRole(t *testing.T) {
	f := setup(t)
	p := types.DefaultParams()
	p.CreatorRole = "issuer"
	if err := f.k.Params.Set(f.ctx, p); err != nil {
		t.Fatal(err)
	}
	_, err := f.msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: f.alice, Subdenom: "gold"})
	wantErr(t, err, types.ErrNoRoleChecker)

	k := f.k.WithRoleChecker(fakeRoles{f.alice + "/issuer": true})
	if !k.HasRoleChecker() || f.k.HasRoleChecker() {
		t.Fatal("WithRoleChecker must return a copy with the checker")
	}
	msgs := keeper.NewMsgServerImpl(k)
	if _, err := msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: f.alice, Subdenom: "gold"}); err != nil {
		t.Fatalf("alice holds the role: %v", err)
	}
	_, err = msgs.CreateDenom(f.ctx, &types.MsgCreateDenom{Creator: f.bob, Subdenom: "gold"})
	wantErr(t, err, types.ErrCreatorNotAllow)

	bad := types.DefaultParams()
	bad.CreatorRole = "Not-A-Role"
	if bad.Validate() == nil {
		t.Fatal("an invalid role name must fail validation")
	}
}

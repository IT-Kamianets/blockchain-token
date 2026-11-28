// Package simulation sends random token messages during the Cosmos SDK
// simulation, so the module is exercised together with the rest of a chain.
package simulation

import (
	"fmt"
	"math/rand"

	"cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"github.com/IT-Kamianets/blockchain-token/x/token/keeper"
	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

// deliver signs and delivers msg. spent are the coins the message itself
// takes from the signer; the random fee is picked from the rest, so it can
// never eat the coins the message needs.
func deliver(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, txGen client.TxConfig,
	ak types.AuthKeeper, bk types.BankKeeper, acc simtypes.Account, msg sdk.Msg, spent sdk.Coins,
) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
	return simulation.GenAndDeliverTxWithRandFees(simulation.OperationInput{
		CoinsSpentInMsg: spent,
		R:               r,
		App:             app,
		TxGen:           txGen,
		Cdc:             codec.NewProtoCodec(nil),
		Msg:             msg,
		Context:         ctx,
		SimAccount:      acc,
		AccountKeeper:   ak,
		Bankkeeper:      bk,
		ModuleName:      types.ModuleName,
	})
}

// SimulateMsgCreateDenom creates a denom with a random name and, half of the
// time, a supply cap. It skips when the creation fee cannot be paid.
func SimulateMsgCreateDenom(ak types.AuthKeeper, bk types.BankKeeper, k keeper.Keeper, txGen client.TxConfig) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, _ string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		acc, _ := simtypes.RandomAcc(r, accs)
		msg := &types.MsgCreateDenom{
			Creator:   acc.Address.String(),
			Subdenom:  "sim" + simtypes.RandStringOfLength(r, 6),
			MaxSupply: math.ZeroInt(),
		}
		if r.Intn(2) == 0 {
			msg.MaxSupply = math.NewInt(int64(1_000 + r.Intn(1_000_000)))
		}
		params, err := k.Params.Get(ctx)
		if err != nil {
			return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "no params"), nil, nil
		}
		if !params.MayCreate(msg.Creator) {
			return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "creator not allowed"), nil, nil
		}
		if !bk.SpendableCoins(ctx, acc.Address).IsAllGTE(params.CreationFee) {
			return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "cannot pay the creation fee"), nil, nil
		}
		return deliver(r, app, ctx, txGen, ak, bk, acc, msg, params.CreationFee)
	}
}

// randomAdministered picks a denom whose admin is one of the simulation
// accounts.
func randomAdministered(r *rand.Rand, ctx sdk.Context, k keeper.Keeper, accs []simtypes.Account) (types.Denom, simtypes.Account, bool) {
	var candidates []types.Denom
	_ = k.Denoms.Walk(ctx, nil, func(_ string, d types.Denom) (bool, error) {
		if d.Admin != "" {
			candidates = append(candidates, d)
		}
		return false, nil
	})
	if len(candidates) == 0 {
		return types.Denom{}, simtypes.Account{}, false
	}
	d := candidates[r.Intn(len(candidates))]
	for _, a := range accs {
		if a.Address.String() == d.Admin {
			return d, a, true
		}
	}
	return types.Denom{}, simtypes.Account{}, false
}

// SimulateMsgMint mints a random amount of an existing denom, within its cap.
func SimulateMsgMint(ak types.AuthKeeper, bk types.BankKeeper, k keeper.Keeper, txGen client.TxConfig) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, _ string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		typeURL := sdk.MsgTypeURL(&types.MsgMint{})
		d, admin, ok := randomAdministered(r, ctx, k, accs)
		if !ok {
			return simtypes.NoOpMsg(types.ModuleName, typeURL, "no denom to mint"), nil, nil
		}
		amount := math.NewInt(int64(1 + r.Intn(10_000)))
		if d.HasCap() {
			room := d.MaxSupply.Sub(bk.GetSupply(ctx, d.Denom).Amount)
			if !room.IsPositive() {
				return simtypes.NoOpMsg(types.ModuleName, typeURL, "supply cap reached"), nil, nil
			}
			amount = math.MinInt(amount, room)
		}
		// Half of the mints go to the admin, so burns have something to burn.
		recipient := admin
		if r.Intn(2) == 0 {
			recipient, _ = simtypes.RandomAcc(r, accs)
		}
		msg := &types.MsgMint{Admin: admin.Address.String(), Amount: sdk.NewCoin(d.Denom, amount), Recipient: recipient.Address.String()}
		return deliver(r, app, ctx, txGen, ak, bk, admin, msg, nil)
	}
}

// SimulateMsgBurn burns part of the admin's own balance of a denom.
func SimulateMsgBurn(ak types.AuthKeeper, bk types.BankKeeper, k keeper.Keeper, txGen client.TxConfig) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, _ string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		typeURL := sdk.MsgTypeURL(&types.MsgBurn{})
		d, admin, ok := randomAdministered(r, ctx, k, accs)
		if !ok {
			return simtypes.NoOpMsg(types.ModuleName, typeURL, "no denom to burn"), nil, nil
		}
		balance := bk.SpendableCoins(ctx, admin.Address).AmountOf(d.Denom)
		if !balance.IsPositive() {
			return simtypes.NoOpMsg(types.ModuleName, typeURL, fmt.Sprintf("admin holds no %s", d.Denom)), nil, nil
		}
		amount := math.MinInt(balance, math.NewInt(int64(1+r.Intn(10_000))))
		msg := &types.MsgBurn{Admin: admin.Address.String(), Amount: sdk.NewCoin(d.Denom, amount)}
		return deliver(r, app, ctx, txGen, ak, bk, admin, msg, sdk.NewCoins(msg.Amount))
	}
}

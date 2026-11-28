// Package keeper holds the state of the token module and the logic of its
// messages and queries.
package keeper

import (
	"context"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"

	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

// Keeper stores the denoms created with the module. Balances and supply stay
// in the bank module.
type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.BinaryCodec
	addressCodec address.Codec
	// authority may send MsgUpdateParams, usually the governance module.
	authority []byte
	bank      types.BankKeeper
	// roles checks the creator_role parameter; nil without blockchain-identity.
	roles types.RoleChecker

	Schema collections.Schema
	Params collections.Item[types.Params]
	// Denoms holds one record per denom, by full name.
	Denoms collections.Map[string, types.Denom]
	// CreatorDenoms indexes denoms by creator address for queries.
	CreatorDenoms collections.KeySet[collections.Pair[string, string]]
}

// NewKeeper creates the keeper. It panics when the authority is not a valid
// address, because the chain cannot work without one.
func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.BinaryCodec,
	addressCodec address.Codec,
	authority []byte,
	bank types.BankKeeper,
) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("token: invalid authority address %x: %s", authority, err))
	}
	sb := collections.NewSchemaBuilder(storeService)
	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		authority:    authority,
		bank:         bank,
		Params:       collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
		Denoms:       collections.NewMap(sb, types.DenomsKey, "denoms", collections.StringKey, codec.CollValue[types.Denom](cdc)),
		CreatorDenoms: collections.NewKeySet(sb, types.CreatorDenomsKey, "creator_denoms",
			collections.PairKeyCodec(collections.StringKey, collections.StringKey)),
	}
	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// WithRoleChecker returns the keeper with a role checker, usually the keeper
// of blockchain-identity, for the creator_role parameter.
func (k Keeper) WithRoleChecker(rc types.RoleChecker) Keeper {
	k.roles = rc
	return k
}

// HasRoleChecker reports whether a role checker is wired in.
func (k Keeper) HasRoleChecker() bool { return k.roles != nil }

// GetAuthority returns the address that may change the params.
func (k Keeper) GetAuthority() []byte {
	return k.authority
}

// GetDenom returns the record of a denom, or ErrDenomNotFound.
func (k Keeper) GetDenom(ctx context.Context, name string) (types.Denom, error) {
	d, err := k.Denoms.Get(ctx, name)
	if errors.Is(err, collections.ErrNotFound) {
		return types.Denom{}, errorsmod.Wrap(types.ErrDenomNotFound, name)
	}
	return d, err
}

// setDenom stores a denom record and its creator index entry.
func (k Keeper) setDenom(ctx context.Context, d types.Denom) error {
	if err := k.Denoms.Set(ctx, d.Denom, d); err != nil {
		return err
	}
	return k.CreatorDenoms.Set(ctx, collections.Join(d.Creator, d.Denom))
}

// requireAdmin returns the denom when signer is its admin.
func (k Keeper) requireAdmin(ctx context.Context, name, signer string) (types.Denom, error) {
	d, err := k.GetDenom(ctx, name)
	if err != nil {
		return d, err
	}
	if d.Admin == "" {
		return d, errorsmod.Wrap(types.ErrAdminRenounced, name)
	}
	if d.Admin != signer {
		return d, errorsmod.Wrapf(types.ErrUnauthorized, "%s is not the admin of %s", signer, name)
	}
	return d, nil
}

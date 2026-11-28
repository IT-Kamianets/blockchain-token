package keeper

import (
	"bytes"
	"context"
	"strings"

	errorsmod "cosmossdk.io/errors"
	"cosmossdk.io/math"
	"github.com/IT-Kamianets/blockchain-core/conventions"
	"github.com/IT-Kamianets/blockchain-core/denom"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns the transaction service of the module.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = msgServer{}

func (k msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	authority, err := k.addressCodec.StringToBytes(msg.Authority)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidAddress, "authority")
	}
	if !bytes.Equal(k.authority, authority) {
		expected, _ := k.addressCodec.BytesToString(k.authority)
		return nil, errorsmod.Wrapf(types.ErrInvalidSigner, "expected %s, got %s", expected, msg.Authority)
	}
	if err := msg.Params.Validate(); err != nil {
		return nil, err
	}
	if err := k.Params.Set(ctx, msg.Params); err != nil {
		return nil, err
	}
	return &types.MsgUpdateParamsResponse{}, nil
}

func (k msgServer) CreateDenom(ctx context.Context, msg *types.MsgCreateDenom) (*types.MsgCreateDenomResponse, error) {
	creator, err := k.addressCodec.StringToBytes(msg.Creator)
	if err != nil {
		return nil, errorsmod.Wrapf(types.ErrInvalidAddress, "creator: %v", err)
	}
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}
	if !params.MayCreate(msg.Creator) {
		return nil, errorsmod.Wrap(types.ErrCreatorNotAllow, msg.Creator)
	}
	if params.CreatorRole != "" {
		if k.roles == nil {
			return nil, types.ErrNoRoleChecker
		}
		ok, err := k.roles.HasRole(ctx, msg.Creator, params.CreatorRole)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errorsmod.Wrapf(types.ErrCreatorNotAllow, "%s does not hold the role %s", msg.Creator, params.CreatorRole)
		}
	}
	name, err := denom.Factory(msg.Creator, msg.Subdenom)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidDenom, err.Error())
	}
	maxSupply := msg.MaxSupply
	if maxSupply.IsNil() {
		maxSupply = math.ZeroInt()
	}
	if maxSupply.IsNegative() {
		return nil, errorsmod.Wrap(types.ErrInvalidAmount, "max supply must not be negative")
	}
	if has, err := k.Denoms.Has(ctx, name); err != nil {
		return nil, err
	} else if has || k.bank.HasSupply(ctx, name) {
		return nil, errorsmod.Wrap(types.ErrDenomExists, name)
	}

	// The fee goes to the module account and is burned, so it does not
	// depend on a community pool or a fee collector being wired.
	if !params.CreationFee.IsZero() {
		if err := k.bank.SendCoinsFromAccountToModule(ctx, creator, types.ModuleName, params.CreationFee); err != nil {
			return nil, errorsmod.Wrap(err, "cannot pay the denom creation fee")
		}
		if err := k.bank.BurnCoins(ctx, types.ModuleName, params.CreationFee); err != nil {
			return nil, err
		}
	}

	d := types.Denom{Denom: name, Creator: msg.Creator, Admin: msg.Creator, MaxSupply: maxSupply}
	if err := k.setDenom(ctx, d); err != nil {
		return nil, err
	}
	// Minimal metadata so wallets show something; the admin replaces it with
	// MsgSetDenomMetadata.
	k.bank.SetDenomMetaData(ctx, banktypes.Metadata{
		Description: "Created with the token module by " + msg.Creator,
		DenomUnits:  []*banktypes.DenomUnit{{Denom: name, Exponent: 0}},
		Base:        name,
		Display:     name,
		Name:        msg.Subdenom,
		Symbol:      strings.ToUpper(msg.Subdenom),
	})

	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(types.EventTypeDenomCreated,
		sdk.NewAttribute(conventions.AttributeKeyDenom, name),
		sdk.NewAttribute(conventions.AttributeKeyCreator, msg.Creator),
		sdk.NewAttribute(types.AttributeKeyMaxSupply, maxSupply.String()),
	))
	return &types.MsgCreateDenomResponse{Denom: name}, nil
}

func (k msgServer) Mint(ctx context.Context, msg *types.MsgMint) (*types.MsgMintResponse, error) {
	if err := validAmount(msg.Amount); err != nil {
		return nil, err
	}
	d, err := k.requireAdmin(ctx, msg.Amount.Denom, msg.Admin)
	if err != nil {
		return nil, err
	}
	recipientStr := msg.Recipient
	if recipientStr == "" {
		recipientStr = msg.Admin
	}
	recipient, err := k.addressCodec.StringToBytes(recipientStr)
	if err != nil {
		return nil, errorsmod.Wrapf(types.ErrInvalidAddress, "recipient: %v", err)
	}
	if k.bank.BlockedAddr(recipient) {
		return nil, errorsmod.Wrap(types.ErrBlockedAddress, recipientStr)
	}
	if d.HasCap() {
		supply := k.bank.GetSupply(ctx, d.Denom).Amount
		if supply.Add(msg.Amount.Amount).GT(d.MaxSupply) {
			return nil, errorsmod.Wrapf(types.ErrSupplyCap, "supply %s + %s > cap %s", supply, msg.Amount.Amount, d.MaxSupply)
		}
	}
	coins := sdk.NewCoins(msg.Amount)
	if err := k.bank.MintCoins(ctx, types.ModuleName, coins); err != nil {
		return nil, err
	}
	if err := k.bank.SendCoinsFromModuleToAccount(ctx, types.ModuleName, recipient, coins); err != nil {
		return nil, err
	}
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(types.EventTypeMinted,
		sdk.NewAttribute(conventions.AttributeKeyDenom, d.Denom),
		sdk.NewAttribute(conventions.AttributeKeyAmount, msg.Amount.String()),
		sdk.NewAttribute(conventions.AttributeKeyAdmin, msg.Admin),
		sdk.NewAttribute(conventions.AttributeKeyRecipient, recipientStr),
	))
	return &types.MsgMintResponse{}, nil
}

func (k msgServer) Burn(ctx context.Context, msg *types.MsgBurn) (*types.MsgBurnResponse, error) {
	if err := validAmount(msg.Amount); err != nil {
		return nil, err
	}
	d, err := k.requireAdmin(ctx, msg.Amount.Denom, msg.Admin)
	if err != nil {
		return nil, err
	}
	admin, err := k.addressCodec.StringToBytes(msg.Admin)
	if err != nil {
		return nil, errorsmod.Wrapf(types.ErrInvalidAddress, "admin: %v", err)
	}
	coins := sdk.NewCoins(msg.Amount)
	if err := k.bank.SendCoinsFromAccountToModule(ctx, admin, types.ModuleName, coins); err != nil {
		return nil, err
	}
	if err := k.bank.BurnCoins(ctx, types.ModuleName, coins); err != nil {
		return nil, err
	}
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(types.EventTypeBurned,
		sdk.NewAttribute(conventions.AttributeKeyDenom, d.Denom),
		sdk.NewAttribute(conventions.AttributeKeyAmount, msg.Amount.String()),
		sdk.NewAttribute(conventions.AttributeKeyAdmin, msg.Admin),
	))
	return &types.MsgBurnResponse{}, nil
}

func (k msgServer) ChangeAdmin(ctx context.Context, msg *types.MsgChangeAdmin) (*types.MsgChangeAdminResponse, error) {
	d, err := k.requireAdmin(ctx, msg.Denom, msg.Admin)
	if err != nil {
		return nil, err
	}
	if msg.NewAdmin != "" {
		if _, err := k.addressCodec.StringToBytes(msg.NewAdmin); err != nil {
			return nil, errorsmod.Wrapf(types.ErrInvalidAddress, "new admin: %v", err)
		}
	}
	d.Admin = msg.NewAdmin
	if err := k.Denoms.Set(ctx, d.Denom, d); err != nil {
		return nil, err
	}
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(types.EventTypeAdminChanged,
		sdk.NewAttribute(conventions.AttributeKeyDenom, d.Denom),
		sdk.NewAttribute(conventions.AttributeKeyAdmin, msg.Admin),
		sdk.NewAttribute(conventions.AttributeKeyNewAdmin, msg.NewAdmin),
	))
	return &types.MsgChangeAdminResponse{}, nil
}

func (k msgServer) SetDenomMetadata(ctx context.Context, msg *types.MsgSetDenomMetadata) (*types.MsgSetDenomMetadataResponse, error) {
	d, err := k.requireAdmin(ctx, msg.Metadata.Base, msg.Admin)
	if err != nil {
		return nil, err
	}
	if err := msg.Metadata.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidMetadata, err.Error())
	}
	k.bank.SetDenomMetaData(ctx, msg.Metadata)
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(types.EventTypeMetadataSet,
		sdk.NewAttribute(conventions.AttributeKeyDenom, d.Denom),
		sdk.NewAttribute(conventions.AttributeKeyAdmin, msg.Admin),
	))
	return &types.MsgSetDenomMetadataResponse{}, nil
}

func validAmount(c sdk.Coin) error {
	if err := c.Validate(); err != nil {
		return errorsmod.Wrap(types.ErrInvalidAmount, err.Error())
	}
	if !c.IsPositive() {
		return errorsmod.Wrap(types.ErrInvalidAmount, "amount must be positive")
	}
	return nil
}

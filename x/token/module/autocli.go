package token

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/IT-Kamianets/blockchain-token/x/token/types"
)

// AutoCLIOptions describes the CLI commands of the module:
// `<chain>d tx token ...` and `<chain>d query token ...`.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "Params", Use: "params", Short: "Show the module parameters"},
				{
					RpcMethod:      "Denom",
					Use:            "denom [denom]",
					Short:          "Show the creator, admin and supply cap of a denom",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "denom"}},
				},
				{RpcMethod: "Denoms", Use: "denoms", Short: "List every denom created with the module"},
				{
					RpcMethod:      "DenomsFromCreator",
					Use:            "denoms-from-creator [creator]",
					Short:          "List the denoms an account has created",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "creator"}},
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: types.Msg_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "UpdateParams", Skip: true}, // governance only
				{
					RpcMethod: "CreateDenom",
					Use:       "create-denom [subdenom]",
					Short:     "Create factory/<your address>/<subdenom>; you become its admin",
					Example:   "create-denom points --max-supply 1000000 --from alice",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "subdenom"},
					},
					FlagOptions: map[string]*autocliv1.FlagOptions{
						"max_supply": {Name: "max-supply", Usage: "supply cap in base units; 0 means no cap", DefaultValue: "0"},
					},
				},
				{
					RpcMethod: "Mint",
					Use:       "mint [amount] [recipient]",
					Short:     "Mint tokens of a denom you administer, to yourself or to a recipient",
					Example:   "mint 1000factory/demo1.../points demo1bob... --from alice",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "amount"},
						{ProtoField: "recipient", Optional: true},
					},
				},
				{
					RpcMethod:      "Burn",
					Use:            "burn [amount]",
					Short:          "Burn tokens of a denom you administer from your own balance",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "amount"}},
				},
				{
					RpcMethod: "ChangeAdmin",
					Use:       "change-admin [denom] [new-admin]",
					Short:     "Hand control of a denom to another account; pass \"\" to renounce it for good",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "denom"},
						{ProtoField: "new_admin"},
					},
				},
				{
					RpcMethod:      "SetDenomMetadata",
					Use:            "set-denom-metadata [metadata-json]",
					Short:          "Set the bank metadata (name, symbol, units) of a denom you administer",
					Example:        `set-denom-metadata '{"base":"factory/demo1.../points","display":"points","name":"Points","symbol":"PTS","denom_units":[{"denom":"factory/demo1.../points","exponent":0},{"denom":"points","exponent":2}]}' --from alice`,
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "metadata"}},
				},
			},
		},
	}
}

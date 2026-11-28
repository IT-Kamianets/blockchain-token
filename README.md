# blockchain-token

A Cosmos SDK module for additional tokens on a chain of the
[IT Kamianets Chain Framework](https://chain.itkamianets.com): an account
creates a denom, becomes its admin, mints and burns it within an optional
supply cap, sets the metadata wallets show, and hands control over or renounces
it so nobody can mint again.

Tokens stay ordinary bank coins. Balances, transfers, supply and metadata live
in the Cosmos SDK bank module, so every wallet, explorer and later IBC transfer
treats them like any other coin. The module only stores who controls a denom and
how much of it may exist.

```
go get github.com/IT-Kamianets/blockchain-token
```

Built on Cosmos SDK v0.55 and [blockchain-core](https://github.com/IT-Kamianets/blockchain-core)
v0.2.0. The program that is built needs the replace block from the
[blockchain-core README](https://github.com/IT-Kamianets/blockchain-core#the-replace-block).

## Denoms

A denom is named `factory/{creator}/{subdenom}`, the tokenfactory scheme known
from the Cosmos ecosystem, so two accounts can never create the same name. The
subdenom is 3 to 44 letters or digits starting with a letter.

| Field | Meaning |
|---|---|
| `creator` | The account that created it. Never changes. |
| `admin` | May mint, burn from its own balance, set the metadata and hand over control. Empty once renounced. |
| `max_supply` | Cap on the total supply in base units, set at creation and fixed. `0` means no cap. |

## Messages

| Message | Signer | What it does |
|---|---|---|
| `MsgCreateDenom{creator, subdenom, max_supply}` | creator | Creates the denom, charges and burns the creation fee, sets minimal bank metadata. The creator becomes the admin. |
| `MsgMint{admin, amount, recipient}` | admin | Mints to `recipient` (the admin when empty). Fails when the supply would pass the cap, and for addresses the bank module blocks. |
| `MsgBurn{admin, amount}` | admin | Burns from the admin's own balance. |
| `MsgChangeAdmin{admin, denom, new_admin}` | admin | Hands control to `new_admin`. An empty `new_admin` renounces control for good. |
| `MsgSetDenomMetadata{admin, metadata}` | admin | Replaces the bank metadata: name, symbol, display units. `metadata.base` must be the denom. |
| `MsgUpdateParams{authority, params}` | governance | Replaces the parameters. |

## Parameters

| Parameter | Default | |
|---|---|---|
| `creation_fee` | none | Coins taken from the creator of a denom and burned. Chains usually set it in their native coin. |
| `allowed_creators` | empty | Accounts that may create denoms. Empty means every account. |
| `creator_role` | empty | A role of [blockchain-identity](https://github.com/IT-Kamianets/blockchain-identity) that the creator must hold. Needs the identity module in the app; both this and `allowed_creators` must allow the creator. |

## Queries

| Query | REST |
|---|---|
| `Params` | `GET /itkamianets/token/v1/params` |
| `Denom{denom}` | `GET /itkamianets/token/v1/denom?denom=factory/...` |
| `Denoms{pagination}` | `GET /itkamianets/token/v1/denoms` |
| `DenomsFromCreator{creator, pagination}` | `GET /itkamianets/token/v1/denoms_from_creator/{creator}` |

## CLI

`demod` stands for the chain binary.

```
demod tx token create-denom points --max-supply 1000000 --from alice
demod tx token mint 1000factory/demo1alice.../points demo1bob... --from alice
demod tx token burn 10factory/demo1alice.../points --from alice
demod tx token set-denom-metadata '{"base":"factory/demo1alice.../points","display":"pts","name":"Points","symbol":"PTS","denom_units":[{"denom":"factory/demo1alice.../points","exponent":0},{"denom":"pts","exponent":2}]}' --from alice
demod tx token change-admin factory/demo1alice.../points demo1bob... --from alice
demod tx token change-admin factory/demo1alice.../points "" --from bob     # renounce

demod query token denom factory/demo1alice.../points
demod query token denoms-from-creator demo1alice...
demod query bank denom-metadata factory/demo1alice.../points
```

## Events

Named with the framework conventions, with the shared attribute keys
(`denom`, `creator`, `admin`, `new_admin`, `amount`, `recipient`):

`token_denom_created` (with `max_supply`), `token_minted`, `token_burned`,
`token_admin_changed`, `token_metadata_set`.

## Adding it to a chain

With the app config of a chain scaffolded by Ignite (`app/app_config.go`):

```go
import (
	_ "github.com/IT-Kamianets/blockchain-token/x/token/module" // registers the module
	tokentypes "github.com/IT-Kamianets/blockchain-token/x/token/types"
)

// moduleAccPerms: the module account mints and burns, nothing else.
{Account: tokentypes.ModuleName, Permissions: []string{authtypes.Minter, authtypes.Burner}},

// InitGenesis order: after bank.
tokentypes.ModuleName,

// Modules:
{Name: tokentypes.ModuleName, Config: appconfig.WrapAny(&tokentypes.Module{})},
```

The module needs the bank and account keepers, which depinject provides. When
blockchain-identity is in the app too, depinject also gives the token module the
identity keeper for `creator_role`; without it that parameter must stay empty.
Without depinject, call `keeper.WithRoleChecker(identityKeeper)`. Set the
parameters in genesis (`app_state.token.params`), or later through governance.
The module has no begin or end blocker.

## Design notes

- Why an own module instead of an existing tokenfactory:
  [docs/decisions/0001-own-token-module.md](docs/decisions/0001-own-token-module.md).
- After renouncing, nobody can mint, burn through the module or change the
  metadata. Holders still send and receive the token with the bank module.
- The creation fee is burned, so the module does not depend on a community
  pool or a fee collector being wired.
- Protobuf package `itkamianets.token.v1`; a breaking change becomes `v2`.

## Development

```
make vet test     # go vet, go test -race -cover
make proto-gen    # regenerate x/token/types from proto/ (needs buf)
make proto-lint
```

`x/token/keeper` has keeper tests against an in-memory bank. `x/token` has
integration tests built with
[blockchain-testing](https://github.com/IT-Kamianets/blockchain-testing): the
real bank and auth keepers, a genesis round trip, an upgrade rehearsal and an
in-process network with the module wired by depinject (`go test -short` skips
the network). The module is also tested in a chain scaffolded by Ignite v30:
real transactions for every message, REST, genesis export, and the Cosmos SDK
simulation with random create, mint and burn messages.

## License

MIT

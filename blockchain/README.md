# Rede Blockchain VaiJunto (Hyperledger Besu — Clique PoA)

Rede Ethereum permissionada de **3 nós validadores** (um por empresa do consórcio), operando com **consenso Clique PoA** (blocos a cada `2s`, quórum de maioria simples `2 de 3`) e **taxa zero nativa** (`zeroBaseFee: true` + `--min-gas-price=0`).

- **Chain ID:** `13370`
- **Consenso:** `Clique PoA` (`blockperiodseconds: 2`, `epochlength: 30000`)

## Nós Validadores

| Nó | Empresa | IP Docker (`vaijunto-net`) | Porta RPC Host | Endereço Validador | Enode (Docker local) |
|---|---|---|---|---|---|
| `besu-a` | `empresa-a` | `172.28.0.11` | `8545` | `0x97033385d2a0bcbfe59f2c54e92fe0b61233ae93` | `enode://f006819abed7f97e66676d3a9de41c3163b9ed9da4dad76d067e1db6f9d25346a77efe56a02d3d86e8d3f1dc31f44be482e4826e4fbb83a6d0bb89ed0162d5aa@172.28.0.11:30303` |
| `besu-b` | `empresa-b` | `172.28.0.12` | `8547` | `0xece7979a851a9bd608cae85b33c2e1fe9c397ecf` | `enode://687acd17428da117f061ce48f35a8fe0e82122866d2c6f1e64793985759d46a0fa8087395711ba4c545d4ca82c589a1b7dfe0c8326321986e3eb907a25c790f0@172.28.0.12:30303` |
| `besu-c` | `empresa-c` | `172.28.0.13` | `8549` | `0x9154794257f4fdb3b710da95b6232779ed683e09` | `enode://24c99c66229877b2881169f81272c514537726a858800127c6103bdc291ae1168da13949812074375be2c11802842df5dab56e16e839226dcc5f570645566b88@172.28.0.13:30303` |

## Estrutura dos Arquivos

- `genesis.json`: bloco inicial da cadeia (`extraData` contém a lista inicial dos 3 validadores autorizados).
- `nodes/node-{a,b,c}/key`: chave privada ECDSA do nó validador usada para assinar blocos.
- `nodes/node-{a,b,c}/key.pub`: chave pública (128 hex) que forma o `enode://...` na rede P2P.
- `nodes/node-{a,b,c}/address`: endereço Ethereum derivado da chave pública do validador.

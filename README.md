# VaiJunto — Consórcio Distribuído de Caronas Compartilhadas com Ledger Blockchain

Aplicação distribuída de caronas compartilhadas construída em Go + Solidity para **Concorrência e Conectividade (PBL 2 e PBL 3)**.

O sistema implementa um **consórcio descentralizado** formado por múltiplas empresas independentes (`empresa-a`, `empresa-b`, `empresa-c`) sem banco de dados compartilhado nem autoridade central única:
- **Coordenação de Assentos e Concorrência (PBL 2):** **Two-Phase Commit (2PC)**, **Relógios Lógicos de Lamport**, **Locks temporizados por TTL** e **Write-Ahead Log (WAL)** com `fsync`.
- **Ledger Distribuído, Pagamentos e Reputação Imutável (PBL 3):** Rede permissionada **Hyperledger Besu** com 3 nós validadores (**Clique PoA**, `chainId: 13370`, gas zero), **carteiras ECDSA não-custodiais (`secp256k1`)** no cliente e 4 smart contracts em Solidity (**Token VJT**, **Identidade**, **Escrow Atômico** e **Reputação *append-only***).

---

## Arquitetura Distribuída e Blockchain

Cada empresa do consórcio executa um servidor Go completo e isolado pareado com seu próprio nó validador Hyperledger Besu:

1. **Servidor da Empresa (`api-server`):**
   - **Porta TCP (`:8080`):** atendimento a clientes de terminal (`api-client`).
   - **Porta HTTP REST (`:8081`):** coordenação inter-servidores via Gin Gonic (`/internal/v1/...`).
   - **Estado Local Isolado + WAL + Locks TTL:** controle atômico de assentos via 2PC.
2. **Nó Hyperledger Besu (`besu-a`, `besu-b`, `besu-c`):**
   - **JSON-RPC (`:8545`) e P2P (`:30303`):** sincronização de blocos Clique PoA e execução determinística na EVM.
3. **Auditor Independente (`cmd/auditor`):**
   - Conecta diretamente via JSON-RPC a qualquer nó Besu sem depender dos servidores Go das empresas.

```text
  [api-client] ──assinatura ECDSA local──► [Servidor Empresa A] ◄──REST 2PC──► [Servidor Empresa B]
                                                    │                                   │
                                             JSON-RPC (:8545)                    JSON-RPC (:8547)
                                                    ▼                                   ▼
  [auditor] ──JSON-RPC (:8549)───────────► [Besu C] ◄────── P2P Clique PoA ──────► [Besu A / B]
```

### Escolha da Plataforma e Tipo de Rede

- **Por que Hyperledger Besu (EVM + Solidity) em vez de implementação própria:** o Besu é um cliente Ethereum corporativo auditado que já fornece rede P2P devp2p, consenso plugável (Clique PoA), armazenamento em Merkle Patricia Trie (RocksDB), execução determinística na EVM e interface JSON-RPC padronizada. Isso elimina riscos críticos de criptografia/consenso artesanal e permite concentrar as regras de negócio do consórcio em smart contracts auditáveis e testáveis com Foundry.
- **Por que Rede Permissionada (e não pública):** o VaiJunto é um consórcio fechado entre empresas conhecidas (`empresa-a`, `empresa-b`, `empresa-c`). Uma rede permissionada garante **taxa de transação zero** (`zeroBaseFee: true` e `--min-gas-price=0`), tempo de bloco previsível (`2s`), governança restrita aos validadores autorizados no `genesis.json` e independência de criptomoedas voláteis ou congestionamento de redes públicas.

### Consenso, Disponibilidade e Recuperação de Nós

- **Mecanismo de Consenso (Clique PoA — EIP-225):** os 3 validadores (`besu-a`, `besu-b`, `besu-c`) registrados no `extraData` do [blockchain/genesis.json](blockchain/genesis.json) seguem uma ordem de prioridade determinada pela **altura do bloco** e pela posição na lista de signatários. O validador designado (*in-turn*) tem prioridade na proposição, enquanto os demais podem produzir fora da vez (*out-of-turn*) após um atraso aleatório, reduzindo disputas simultâneas e *forks* (embora reorganizações ainda sejam possíveis, diferentemente da finalização determinística de protocolos BFT como o QBFT).
- **Intervalo Periódico (`blockperiodseconds: 2`):** a produção periódica a cada `2s` (imagem fixada em `hyperledger/besu:24.10.0`) é uma escolha de compromisso entre latência de inclusão e geração de blocos vazios: garante cadência previsível de inclusão das transações na EVM durante o 2PC e simplicidade operacional sem exigir um mecanismo próprio de disparo sob demanda *(observando que propagação na rede e blocos out-of-turn podem aumentar o tempo efetivo de confirmação)*.
- **Adequação a 3 Validadores e Tolerância a Falhas:** protocolos BFT como o QBFT oferecem finalização determinística e tolerância bizantina ($3f + 1$), exigindo ao menos **4 validadores** para tolerar 1 falha. No Clique PoA, pela regra de janela de assinatura ($\lfloor N/2 \rfloor + 1$), com **3 signatários**, **2 validadores ativos continuam alternando a produção de blocos** quando 1 nó fica indisponível — tornando o Clique adequado à topologia de 3 empresas do consórcio, assumindo suas limitações de finalização em relação ao QBFT.
- **Retorno de um Nó:** quando o nó interrompido volta a operar, ele se reconecta automaticamente aos pares via `--bootnodes` (P2P `:30303`), baixa os blocos produzidos durante sua ausência (`--sync-mode=FULL`), valida assinaturas e hashes e reexecuta todas as transações na EVM até atingir o mesmo estado dos nós honestos.

### Imutabilidade e Rejeição de Adulteração

- **Garantias Criptográficas:** cada bloco referencia o hash do bloco anterior (`parentHash`) e consolida o estado global em uma **Merkle Patricia Trie** (`stateRoot`, `transactionsRoot`, `receiptsRoot`), além de conter a assinatura ECDSA do validador no cabeçalho Clique. Alterar qualquer transação, saldo ou avaliação antiga invalida o `stateRoot`, quebra a cadeia de `parentHash` e invalida a assinatura do bloco.
- **Comportamento sob Adulteração:** se um nó corromper ou adulterar seu banco local (RocksDB), sua integridade local falha na inicialização e ele não consegue servir estado forjado; mesmo que um nó malicioso tente propagar um bloco adulterado pela rede P2P, os nós honestos validam o cabeçalho, a assinatura do validador e o `stateRoot` resultante e **rejeitam automaticamente o bloco sem intervenção manual**, mantendo o consórcio em operação contínua.

### Smart Contracts (`contracts/src/`)

| Contrato | Responsabilidade | Garantias On-Chain |
|---|---|---|
| **`VaiJuntoToken.sol`** | Token ERC-20 `VJT` em centavos (`decimals = 2`) | Modelo *Account-Based* (`balanceOf`); emissão controlada por `onlyMinter`; previne gasto duplo nativamente na EVM. |
| **`IdentityRegistry.sol`** | Vínculo global `identityHash` → `wallet` | Garante unicidade entre documento/identidade e carteira; impede apagar histórico ao trocar de empresa (`updateCompany`). |
| **`VaiJuntoEscrow.sol`** | Escrow e liquidação multitrecho | Trava `VJT` na reserva; liquida tudo-ou-nada aos motoristas ao concluir todos os trechos (`completeSegment`); aplica cancelamentos por faixa temporal (`block.timestamp`) e `reportNoShow`. |
| **`VaiJuntoReputation.sol`** | Reputação *append-only* | Sem edição ou exclusão; valida participação real no `VaiJuntoEscrow`, bloqueia nota duplicada por `(itineraryId, segmentIndex, author)` e registra denúncias (`fileComplaint`). |

### Moeda Digital (`VJT`), Modelo de Saldos e Prevenção de Gasto Duplo

- **Emissão e Posse:** a moeda digital `VJT` (representada em centavos inteiros para evitar erros de ponto flutuante) é emitida pela função `mint(to, amount)` em `VaiJuntoToken.sol`, restrita ao modificador `onlyMinter` (no bootstrap/seed usa-se a chave de deploy; `setMinter` permite autorizar todas as empresas do consórcio sem centralização operacional). A posse e cada movimentação ficam registradas de forma imutável no estado do contrato e nos eventos `Transfer`.
- **Modelo de Saldos:** adota-se o modelo **Account-Based** nativo da EVM (`mapping(address => uint256) balanceOf` + `nonce` sequencial por conta), adequado à integração direta com contratos inteligentes de escrow e reputação.
- **Prevenção de Gasto Duplo:** todas as transações de uma mesma conta exigem `nonce` estritamente crescente e são executadas em ordem total e determinística dentro dos blocos. Ao tentar gastar os mesmos créditos em duas reservas simultâneas (mesmo em empresas diferentes), a primeira transação minerada debita `balanceOf[passenger]` via `transferFrom` e a segunda sofre `revert("Insufficient balance")` na EVM, disparando `2PC ABORT` no coordenador e preservando os assentos.

### Integração Atômica: `2PC PREPARE` ➔ `Escrow On-Chain` ➔ `2PC COMMIT`

1. O cliente (`api-client`) consulta `nonce` e endereços via `get_chain_info`, assina localmente a transação `createItinerary` com sua chave ECDSA (`gasPrice = 0`) e envia `signed_tx` no `confirm_reservation`.
2. O coordenador trava os assentos remotos e locais na fase **`2PC PREPARE`** (`WAL: PREPARED`).
3. O coordenador submete `signed_tx` ao nó Besu e aguarda a mineração do recibo na EVM:
   - Se a transação **reverter** (ex.: saldo insuficiente / tentativa de gasto duplo), executa **`2PC ABORT`** e libera todos os assentos imediatamente.
   - Se **confirmar** (`status == 1`), os créditos ficam bloqueados no contrato `VaiJuntoEscrow`, o coordenador grava `WAL: COMMITTED` com `fsync` e finaliza o **`2PC COMMIT`** nos participantes.
4. **Liberação Tudo-ou-Nada Entre Empresas:** à medida que cada motorista conclui seu trecho (`completeSegment`), o valor permanece retido no contrato. Somente quando `completedSegments == segmentCount` o contrato chama `_settleItinerary` e transfere, em uma única transação atômica da EVM, o valor de cada trecho diretamente à carteira de cada motorista (independentemente da empresa a que pertençam).

### Regras de Cancelamento Aplicadas pela Rede

As regras de devolução e retenção são executadas **exclusivamente pelo contrato `VaiJuntoEscrow.sol`** (e não pelo servidor da empresa que recebeu o pedido). Para decidir se o cancelamento está dentro do prazo sem depender do relógio local de nenhuma empresa, o contrato compara `earliestDeparture` com o **`block.timestamp` consensual** do bloco minerado (`timeLeft = earliestDeparture - block.timestamp`):
- **`timeLeft >= 24h`:** devolução de **100%** ao passageiro.
- **`2h <= timeLeft < 24h`:** devolução de **70%** ao passageiro e retenção de **30%** distribuída proporcionalmente aos motoristas de cada trecho.
- **`timeLeft < 2h`:** retenção de **100%** para os motoristas e registro automático de `LATE_CANCELLATION` no `VaiJuntoReputation`.
- **Cancelamento pelo motorista (`cancelByDriver`):** devolução de **100%** ao passageiro e registro automático de `DRIVER_CANCELLATION` contra o motorista.
- **Ausência no embarque (`reportNoShow`):** remunera os motoristas dos trechos concluídos e do trecho com ausência, reembolsa os trechos futuros ao passageiro e registra `NO_SHOW` automaticamente.

### Reputação Imutável e Portabilidade Entre Empresas

- **Registro *Append-Only*:** avaliações (`PASSENGER_TO_DRIVER` e `DRIVER_TO_PASSENGER`), ausências (`NO_SHOW`), cancelamentos tardios (`LATE_CANCELLATION`), cancelamentos pelo motorista (`DRIVER_CANCELLATION`) e denúncias (`COMPLAINT`) são anexados permanentemente em `VaiJuntoReputation.sol`. Não existem funções de edição ou exclusão, impedindo qualquer empresa de ocultar ou alterar registros dos seus usuários.
- **Migração de Empresa:** a reputação é indexada pela carteira do usuário (`address`), vinculada de forma única ao seu `identityHash` no `IdentityRegistry.sol`. Ao migrar de empresa (`updateCompany`), o usuário mantém a mesma carteira e **todo o seu histórico é preservado**; se tentar criar uma nova conta com outra carteira usando o mesmo `identityHash` para "limpar o passado", o contrato rejeita com `revert("Identity already registered")`.

### Identidade, Chaves Privadas e Proteção Contra Falsificação

- **Criação de Identidade e Custódia das Chaves:** ao cadastrar-se, o cliente gera localmente um par de chaves ECDSA (`secp256k1`) e salva a chave privada apenas no dispositivo do usuário em `~/.vaijunto/wallets/<email>.key` (permissão `0600`) — servidores de empresa nunca têm acesso à chave privada *(contas pré-povoadas pelo `seed` utilizam derivação determinística apenas para facilitar a demonstração)*. O cliente assina offline `IdentityRegistry.register(identityHash, companyId, role)` e `VaiJuntoToken.approve(escrow, max)`.
- **Atribuição e Anti-Personificação:** toda transação de valor ou reputação é assinada offline (`signed_tx`) e validada via `ecrecover` na EVM (`msg.sender`):
  - **Gastar créditos alheios:** bloqueado porque `createItinerary` debita exclusivamente `msg.sender`.
  - **Reservar em nome de outro:** bloqueado porque `itinerary.passenger` é definido diretamente como `msg.sender`.
  - **Avaliar ou denunciar se passando por outro participante:** `VaiJuntoReputation` consulta `VaiJuntoEscrow.getSegmentParticipation(itineraryId, segmentIndex)` e exige que `msg.sender` seja exatamente o `passenger` ou `driver` daquele trecho (com trecho concluído para avaliações), além de bloquear duplicidade via `recordedAction[actionKey]`.

---

## Estrutura do Projeto

```text
.
├── blockchain/                 # genesis.json Clique PoA e chaves dos 3 nós Besu
├── cmd/
│   ├── api-client/             # Cliente interativo TCP com carteira local não-custodial
│   ├── api-server/             # Servidor da empresa (TCP + REST 2PC + integração RPC)
│   ├── auditor/                # CLI independente de auditoria direta no JSON-RPC do Besu
│   ├── deploy-contracts/       # Deploy determinístico dos 4 contratos e saída contracts.json
│   ├── seed/                   # Povoamento de usuários, mint inicial de VJT e caronas
│   └── simulator/              # Simulador de estresse concorrente
├── contracts/                  # Smart contracts Solidity (src/ e foundry.toml)
├── docker/
│   ├── Dockerfile              # Build multi-stage com binários estáticos Go
│   └── docker-compose.yaml     # Orquestração: 3 nós Besu + deploy + 3 empresas + seed + tools
├── internal/
│   ├── chain/                  # Cliente ethclient, carteiras, txbuilder e bindings abigen
│   ├── client/                 # Interface de terminal e assinatura offline (chain_helper.go)
│   ├── consortium/             # Coordenador 2PC, Lamport Clock, LockStore com TTL e WAL
│   ├── enum/                   # Cidades, perfis e enums de domínio
│   ├── httpapi/                # API REST inter-servidores (Gin Gonic)
│   ├── models/                 # Entidades Ride, Stage, User, Reservation
│   ├── protocol/               # Mensagens TCP/JSON delimitadas por quebra de linha
│   ├── server/                 # Repositório, handlers TCP e handler blockchain
│   └── utils/                  # Utilitários de terminal e arquivos
├── scripts/
│   ├── demo_resilience_and_tampering.ps1  # Demo queda + adulteração (Windows PowerShell)
│   └── demo_resilience_and_tampering.sh   # Demo queda + adulteração (Linux/macOS Bash)
├── PROTOCOL.md                 # Especificação das mensagens TCP/JSON
└── REST_API.md                 # Especificação da API REST inter-servidores (2PC)
```

---

## Pré-requisitos

- **Go 1.27** ou superior (`go version`) *(apenas para compilação local fora do Docker)*
- **Docker e Docker Compose**

---

## Como Executar

### 1. Subir a Stack Completa via Docker Compose

O [docker/docker-compose.yaml](docker/docker-compose.yaml) sobe os 3 validadores Besu (`besu-a`, `besu-b`, `besu-c`), implanta os contratos (`deploy-contracts -skip-if-exists`), inicializa os 3 servidores de empresa (`empresa-a`, `empresa-b`, `empresa-c`) e executa o `seed` (incluindo mint de `50000` VJT = R$ 500,00 por passageiro):

```bash
# Construir imagens e subir toda a infraestrutura em segundo plano
docker compose -f docker/docker-compose.yaml up -d --build

# Verificar status dos serviços e logs do seed
docker compose -f docker/docker-compose.yaml ps -a
docker compose -f docker/docker-compose.yaml logs -f empresa-a empresa-b empresa-c
```

Portas publicadas no host:
- **Empresas (TCP / REST):** Empresa A (`8080` / `8081`), Empresa B (`8082` / `8083`), Empresa C (`8084` / `8085`).
- **Blockchain Besu (JSON-RPC):** `besu-a` (`8545`), `besu-b` (`8547`), `besu-c` (`8549`).

### 2. Abrir o Cliente Interativo (`api-client`)

```bash
# Conectar na Empresa A (ou altere para empresa-b:8080 / empresa-c:8080)
docker compose -f docker/docker-compose.yaml run --rm client
docker compose -f docker/docker-compose.yaml run --rm client -addr empresa-b:8080
```

### 3. Executar o Auditor Independente (`cmd/auditor`)

O auditor consulta diretamente qualquer nó Besu sem usar as portas `:8080`/`:8081` das empresas:

```bash
# Via Docker Compose (consulta http://besu-c:8545):
docker compose -f docker/docker-compose.yaml run --rm auditor status
docker compose -f docker/docker-compose.yaml run --rm auditor user -identity "alice@gmail.com"
docker compose -f docker/docker-compose.yaml run --rm auditor itinerary -id "<UUID-DO-ITINERARIO>"

# Ou nativamente via Go contra o host:
go run ./cmd/auditor -rpc http://localhost:8549 -contracts-file blockchain/contracts.json status
```

Para derrubar os serviços e limpar volumes (reset completo da rede):
```bash
docker compose -f docker/docker-compose.yaml down -v
```

### 4. Execução Distribuída em Múltiplos PCs (`docker run`)

Para rodar cada empresa + nó Besu em uma máquina física separada na rede local, **não é necessário alterar o código, o `genesis.json` nem as chaves** em `blockchain/nodes/`. Basta substituir `<IP_A>`, `<IP_B>` e `<IP_C>` pelos IPs reais dos 3 PCs e liberar no firewall as portas `8080`, `8081`, `8545` (TCP) e `30303` (TCP e UDP). *(Em PowerShell no Windows, substitua `\` por `` ` `` nas quebras de linha.)*

#### Passo 1 — Construir a imagem em cada PC (na raiz do repositório)

```bash
docker build -t vaijunto:local -f docker/Dockerfile .
```

#### Passo 2 — Subir o nó Hyperledger Besu em cada PC

**PC 1 (`besu-a`):**
```bash
docker run -d --name besu-a --restart unless-stopped \
  -p 8545:8545 -p 30303:30303/tcp -p 30303:30303/udp \
  -v "${PWD}/blockchain/genesis.json:/config/genesis.json:ro" \
  -v "${PWD}/blockchain/nodes/node-a/key:/config/key:ro" \
  -v besu-a-data:/var/lib/besu \
  hyperledger/besu:24.10.0 \
  --genesis-file=/config/genesis.json \
  --data-path=/var/lib/besu \
  --node-private-key-file=/config/key \
  --sync-mode=FULL \
  --rpc-http-enabled --rpc-http-host=0.0.0.0 --rpc-http-port=8545 \
  --rpc-http-api=ETH,NET,WEB3,CLIQUE,TXPOOL \
  --rpc-http-cors-origins="*" --host-allowlist="*" \
  --min-gas-price=0 \
  --p2p-host=172.16.103.12 --p2p-port=30303 \
  --bootnodes="enode://687acd17428da117f061ce48f35a8fe0e82122866d2c6f1e64793985759d46a0fa8087395711ba4c545d4ca82c589a1b7dfe0c8326321986e3eb907a25c790f0@172.16.103.11:30303,enode://24c99c66229877b2881169f81272c514537726a858800127c6103bdc291ae1168da13949812074375be2c11802842df5dab56e16e839226dcc5f570645566b88@172.16.103.10:30303"
```

**PC 2 (`besu-b`):**
```bash
docker run -d --name besu-b --restart unless-stopped \
  -p 8545:8545 -p 30303:30303/tcp -p 30303:30303/udp \
  -v "${PWD}/blockchain/genesis.json:/config/genesis.json:ro" \
  -v "${PWD}/blockchain/nodes/node-b/key:/config/key:ro" \
  -v besu-b-data:/var/lib/besu \
  hyperledger/besu:24.10.0 \
  --genesis-file=/config/genesis.json \
  --data-path=/var/lib/besu \
  --node-private-key-file=/config/key \
  --sync-mode=FULL \
  --rpc-http-enabled --rpc-http-host=0.0.0.0 --rpc-http-port=8545 \
  --rpc-http-api=ETH,NET,WEB3,CLIQUE,TXPOOL \
  --rpc-http-cors-origins="*" --host-allowlist="*" \
  --min-gas-price=0 \
  --p2p-host=172.16.103.11 --p2p-port=30303 \
  --bootnodes="enode://f006819abed7f97e66676d3a9de41c3163b9ed9da4dad76d067e1db6f9d25346a77efe56a02d3d86e8d3f1dc31f44be482e4826e4fbb83a6d0bb89ed0162d5aa@172.16.103.12:30303,enode://24c99c66229877b2881169f81272c514537726a858800127c6103bdc291ae1168da13949812074375be2c11802842df5dab56e16e839226dcc5f570645566b88@172.16.103.10:30303"
```

**PC 3 (`besu-c`):**
```bash
docker run -d --name besu-c --restart unless-stopped \
  -p 8545:8545 -p 30303:30303/tcp -p 30303:30303/udp \
  -v "${PWD}/blockchain/genesis.json:/config/genesis.json:ro" \
  -v "${PWD}/blockchain/nodes/node-c/key:/config/key:ro" \
  -v besu-c-data:/var/lib/besu \
  hyperledger/besu:24.10.0 \
  --genesis-file=/config/genesis.json \
  --data-path=/var/lib/besu \
  --node-private-key-file=/config/key \
  --sync-mode=FULL \
  --rpc-http-enabled --rpc-http-host=0.0.0.0 --rpc-http-port=8545 \
  --rpc-http-api=ETH,NET,WEB3,CLIQUE,TXPOOL \
  --rpc-http-cors-origins="*" --host-allowlist="*" \
  --min-gas-price=0 \
  --p2p-host=172.16.103.10 --p2p-port=30303 \
  --bootnodes="enode://f006819abed7f97e66676d3a9de41c3163b9ed9da4dad76d067e1db6f9d25346a77efe56a02d3d86e8d3f1dc31f44be482e4826e4fbb83a6d0bb89ed0162d5aa@172.16.103.12:30303,enode://687acd17428da117f061ce48f35a8fe0e82122866d2c6f1e64793985759d46a0fa8087395711ba4c545d4ca82c589a1b7dfe0c8326321986e3eb907a25c790f0@172.16.103.11:30303"
```

Verifique se os 3 nós se enxergam (`net_peerCount` deve retornar `"0x2"`):
```bash
curl -s -X POST http://172.16.103.12:8545 -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"net_peerCount","params":[],"id":1}'

curl -s -X POST http://172.16.103.11:8545 -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"net_peerCount","params":[],"id":1}'

curl -s -X POST http://172.16.103.10:8545 -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"net_peerCount","params":[],"id":1}'
```

#### Passo 3 — Implantar os contratos (apenas 1 vez, no PC 1)

```bash
docker run --rm -u 0 \
  -v "${PWD}/blockchain/nodes/node-a/key:/config/key:ro" \
  -v "${PWD}/blockchain:/contracts" \
  vaijunto:local \
  /app/bin/deploy-contracts \
  -rpc http://172.16.103.12:8545 \
  -key-file /config/key \
  -out /contracts/contracts.json \
  -skip-if-exists
```
> Partindo de volumes limpos (`besu-{a,b,c}-data`), o deploy a partir de `node-a/key` gera deterministicamente os mesmos endereços já presentes em `blockchain/contracts.json` nos 3 PCs. Caso faça redeploy em uma cadeia já usada, copie o `blockchain/contracts.json` atualizado para os outros PCs.

#### Passo 4 — Subir os servidores `api-server` em cada PC

**PC 1 (`empresa-a`):**
```bash
docker run -d --name empresa-a --restart unless-stopped \
  -p 8080:8080 -p 8081:8081 \
  -v empresa-a-storage:/app/storage \
  -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local \
  /app/bin/api-server \
  -company-id empresa-a \
  -data-dir /app/storage/data \
  -tcp-addr :8080 -http-addr :8081 \
  -peers "empresa-b=http://172.16.103.11:8081,empresa-c=http://172.16.103.10:8081" \
  -chain-rpc http://172.16.103.12:8545 \
  -contracts-file /contracts/contracts.json
```

**PC 2 (`empresa-b`):**
```bash
docker run -d --name empresa-b --restart unless-stopped \
  -p 8080:8080 -p 8081:8081 \
  -v empresa-b-storage:/app/storage \
  -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local \
  /app/bin/api-server \
  -company-id empresa-b \
  -data-dir /app/storage/data \
  -tcp-addr :8080 -http-addr :8081 \
  -peers "empresa-a=http://172.16.103.12:8081,empresa-c=http://172.16.103.10:8081" \
  -chain-rpc http://172.16.103.11:8545 \
  -contracts-file /contracts/contracts.json
```

**PC 3 (`empresa-c`):**
```bash
docker run -d --name empresa-c --restart unless-stopped \
  -p 8080:8080 -p 8081:8081 \
  -v empresa-c-storage:/app/storage \
  -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local \
  /app/bin/api-server \
  -company-id empresa-c \
  -data-dir /app/storage/data \
  -tcp-addr :8080 -http-addr :8081 \
  -peers "empresa-a=http://172.16.103.12:8081,empresa-b=http://172.16.103.11:8081" \
  -chain-rpc http://172.16.103.10:8545 \
  -contracts-file /contracts/contracts.json
```

#### Passo 5 — Seed, cliente interativo e auditor (de qualquer PC)

```bash
# Povoar contas, saldo inicial VJT e caronas (rodar 1 vez após os 3 servidores subirem)
docker run --rm \
  -v "${PWD}/blockchain/nodes/node-a/key:/config/key:ro" \
  -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local \
  /app/bin/seed \
  -servers="empresa-a=172.16.103.12:8080,empresa-b=172.16.103.11:8080,empresa-c=172.16.103.10:8080" \
  -chain-rpc http://172.16.103.12:8545 \
  -contracts-file /contracts/contracts.json \
  -minter-key-file /config/key

# Abrir cliente interativo conectado a qualquer empresa (ex.: PC 1)
docker run -it --rm vaijunto:local /app/bin/api-client -addr 172.16.103.12:8080

# Auditor independente consultando direto o nó Besu do PC 3 (sem passar pelas empresas)
docker run --rm \
  -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local \
  /app/bin/auditor \
  -rpc http://172.16.103.10:8545 \
  -contracts-file /contracts/contracts.json \
  status
```

---

## Catálogo de Dados do Seed

> O `cmd/seed` cria caronas para hoje (`D`) e amanhã (`D+1`) e distribui **50000 VJT (R$ 500,00)** para cada passageiro.

- **Senha padrão das contas:** `12345678Abc#`
- **Empresa A:** Passageira `alice@gmail.com` | Motorista `ana@empresa-a.com` (`ANA-1A01`)
  - `Salvador -> Feira de Santana` (07:00, R$ 35,00) + `Feira de Santana -> Alagoinhas` (08:45, R$ 20,00)
  - `Feira de Santana -> Salvador` (08:00, R$ 35,00)
- **Empresa B:** Passageiro `beto@gmail.com` | Motorista `bruno@empresa-b.com` (`BRU-2B02`)
  - `Feira de Santana -> Lençóis` (09:00, R$ 65,00) e `Feira de Santana -> Salvador` (08:15, R$ 30,00)
- **Empresa C:** Passageira `carla@gmail.com` | Motorista `carlos@empresa-c.com` (`CAR-3C03`)
  - `Lençóis -> Vitória da Conquista` (14:00, R$ 55,00), `Feira de Santana -> Salvador` (08:30, R$ 25,00) e `Feira de Santana -> Salvador` (10:00, R$ 20,00 — 1 vaga)

---

## Demonstração de Falhas e Adulteração de Nó

### 1. Em 1 PC (Docker Compose — Scripts Automatizados)

Com o Docker Compose em execução, os scripts abaixo demonstram automaticamente:
1. **Cenário A (Queda e Ressincronização):** para `besu-c`, valida que `besu-a` e `besu-b` continuam minerando, religa `besu-c` e confirma sincronização automática de blocos.
2. **Cenário B (Adulteração de Disco):** corrompe `database/CURRENT` e `MANIFEST*` no volume de `besu-c`, confirma que o nó corrompido falha sem servir estado adulterado enquanto os nós honestos seguem operando, e executa recuperação limpa a partir dos pares.

```powershell
# Windows (PowerShell):
powershell -ExecutionPolicy Bypass -File scripts\demo_resilience_and_tampering.ps1
```
```bash
# Linux / macOS:
bash scripts/demo_resilience_and_tampering.sh
```

### 2. Em Múltiplos PCs do Laboratório (`docker run`)

**Monitorar os blocos subindo em tempo real (rodar no PC 1 ou PC 2):**
```bash
watch -n 2 'curl -s -X POST http://<IP_A>:8545 -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"method\":\"eth_blockNumber\",\"params\":[],\"id\":1}"'
```

**Cenário A — Interrupção de nó e ressincronização automática (rodar no PC 3):**
```bash
# 1. Derrubar o nó validador (ou também o servidor: docker stop besu-c empresa-c)
docker stop besu-c

# 2. Confirmar no PC 1 que eth_blockNumber continua avançando com 2 de 3 validadores
# 3. Religar o nó no PC 3 (ele baixa automaticamente apenas os blocos perdidos)
docker start besu-c

# 4. Validar sincronização no PC 3 via auditor
docker run --rm -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local /app/bin/auditor -rpc http://<IP_C>:8545 -contracts-file /contracts/contracts.json status
```

**Cenário B — Adulteração do histórico local e recuperação limpa (rodar no PC 3):**
```bash
# 1. Parar o nó e corromper o banco RocksDB local
docker stop besu-c
docker run --rm -v besu-c-data:/data alpine sh -c \
  'printf "TAMPERED_CORRUPT_STATE" > /data/database/CURRENT; for f in /data/database/MANIFEST*; do printf "BAD_MANIFEST" > "$f"; done'

# 2. Tentar religar e verificar nos logs que o nó recusa servir estado adulterado
docker start besu-c
docker logs --tail 20 besu-c

# 3. Recuperar limpando o estado corrompido (reconstrói o histórico completo a partir de besu-a e besu-b)
docker stop besu-c
docker run --rm -v besu-c-data:/data alpine sh -c 'rm -rf /data/database /data/caches /data/DATABASE_METADATA.json'
docker start besu-c
```

---

## Fundamentos de Segurança

- **Não-Custodialidade (ECDSA `secp256k1`):** chaves privadas ficam apenas no cliente; servidores de empresa recebem transações já assinadas (`signed_tx`), tornando impossível gastar créditos ou avaliar em nome de outro usuário (`msg.sender` autenticado criptograficamente).
- **Execução Determinística na EVM:** toda regra financeira (saldo `VJT`, liberação de escrow e faixas temporais de cancelamento) executa de forma idêntica em todos os validadores Besu.
- **Consenso Clique PoA (3 Validadores):** garante continuidade operacional mesmo com a queda de 1 nó validador e impede que um nó com estado local adulterado corrompa os pares honestos.
- **Reputação Imutável e Portátil:** registros em `VaiJuntoReputation` são estritamente *append-only* e ancorados no `identityHash` único do `IdentityRegistry`, impedindo apagamento de histórico na troca de empresa.
- **Auditabilidade Independente:** qualquer auditor externo pode reconstruir extratos, eventos de escrow e histórico de reputação consultando diretamente o RPC de um nó da rede via `cmd/auditor`.

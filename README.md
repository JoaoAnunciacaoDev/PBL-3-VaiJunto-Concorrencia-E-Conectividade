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

### Smart Contracts (`contracts/src/`)

| Contrato | Responsabilidade | Garantias On-Chain |
|---|---|---|
| **`VaiJuntoToken.sol`** | Token ERC-20 `VJT` em centavos | Previne gasto duplo nativamente na EVM (`transferFrom` verifica saldo). |
| **`IdentityRegistry.sol`** | Vínculo `identityHash` → `wallet` | Impede recadastro com nova carteira para apagar histórico ao migrar de empresa (`updateCompany`). |
| **`VaiJuntoEscrow.sol`** | Escrow e liquidação multitrecho | Trava `VJT` na reserva; libera pagamento aos motoristas ao concluir todos os trechos (`completeSegment`); aplica cancelamentos por faixa (`>=24h` 100%, `2h–24h` 70%/30%, `<2h` retenção + `LATE_CANCELLATION`) e `reportNoShow`. |
| **`VaiJuntoReputation.sol`** | Reputação *append-only* | Sem edição ou exclusão; valida participação real no `VaiJuntoEscrow`, bloqueia nota duplicada por `(itineraryId, segmentIndex, author)` e registra denúncias (`fileComplaint`). |

### Integração Atômica: `2PC PREPARE` ➔ `Escrow On-Chain` ➔ `2PC COMMIT`

1. O cliente (`api-client`) consulta `nonce` e endereços via `get_chain_info`, assina localmente a transação `createItinerary` com sua chave ECDSA (`gasPrice = 0`) e envia `signed_tx` no `confirm_reservation`.
2. O coordenador trava os assentos remotos e locais na fase **`2PC PREPARE`** (`WAL: PREPARED`).
3. O coordenador submete `signed_tx` ao nó Besu e aguarda a mineração do recibo na EVM:
   - Se a transação **reverter** (ex.: saldo insuficiente / tentativa de gasto duplo), executa **`2PC ABORT`** e libera todos os assentos imediatamente.
   - Se **confirmar** (`status == 1`), grava `WAL: COMMITTED` com `fsync` e finaliza o **`2PC COMMIT`** nos participantes.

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
├── contracts/                  # Projeto Foundry (Solidity src/, test/ e foundry.toml)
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
├── tests/integration/          # Suíte E2E (2PC, crash WAL, segurança e fraudes blockchain)
├── PROTOCOL.md                 # Especificação das mensagens TCP/JSON
└── REST_API.md                 # Especificação da API REST inter-servidores (2PC)
```

---

## Pré-requisitos

- **Go 1.27** ou superior (`go version`)
- **Docker e Docker Compose**
- **Foundry (`forge`)** *(opcional, apenas para rodar os testes unitários Solidity em `contracts/`)*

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
  --p2p-host=<IP_A> --p2p-port=30303 \
  --bootnodes="enode://687acd17428da117f061ce48f35a8fe0e82122866d2c6f1e64793985759d46a0fa8087395711ba4c545d4ca82c589a1b7dfe0c8326321986e3eb907a25c790f0@<IP_B>:30303,enode://24c99c66229877b2881169f81272c514537726a858800127c6103bdc291ae1168da13949812074375be2c11802842df5dab56e16e839226dcc5f570645566b88@<IP_C>:30303"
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
  --p2p-host=<IP_B> --p2p-port=30303 \
  --bootnodes="enode://f006819abed7f97e66676d3a9de41c3163b9ed9da4dad76d067e1db6f9d25346a77efe56a02d3d86e8d3f1dc31f44be482e4826e4fbb83a6d0bb89ed0162d5aa@<IP_A>:30303,enode://24c99c66229877b2881169f81272c514537726a858800127c6103bdc291ae1168da13949812074375be2c11802842df5dab56e16e839226dcc5f570645566b88@<IP_C>:30303"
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
  --p2p-host=<IP_C> --p2p-port=30303 \
  --bootnodes="enode://f006819abed7f97e66676d3a9de41c3163b9ed9da4dad76d067e1db6f9d25346a77efe56a02d3d86e8d3f1dc31f44be482e4826e4fbb83a6d0bb89ed0162d5aa@<IP_A>:30303,enode://687acd17428da117f061ce48f35a8fe0e82122866d2c6f1e64793985759d46a0fa8087395711ba4c545d4ca82c589a1b7dfe0c8326321986e3eb907a25c790f0@<IP_B>:30303"
```

Verifique se os 3 nós se enxergam (`net_peerCount` deve retornar `"0x2"`):
```bash
curl -s -X POST http://<IP_A>:8545 -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"net_peerCount","params":[],"id":1}'
```

#### Passo 3 — Implantar os contratos (apenas 1 vez, no PC 1)

```bash
docker run --rm -u 0 \
  -v "${PWD}/blockchain/nodes/node-a/key:/config/key:ro" \
  -v "${PWD}/blockchain:/contracts" \
  vaijunto:local \
  /app/bin/deploy-contracts \
  -rpc http://<IP_A>:8545 \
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
  -peers "empresa-b=http://<IP_B>:8081,empresa-c=http://<IP_C>:8081" \
  -chain-rpc http://<IP_A>:8545 \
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
  -peers "empresa-a=http://<IP_A>:8081,empresa-c=http://<IP_C>:8081" \
  -chain-rpc http://<IP_B>:8545 \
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
  -peers "empresa-a=http://<IP_A>:8081,empresa-b=http://<IP_B>:8081" \
  -chain-rpc http://<IP_C>:8545 \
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
  -servers="empresa-a=<IP_A>:8080,empresa-b=<IP_B>:8080,empresa-c=<IP_C>:8080" \
  -chain-rpc http://<IP_A>:8545 \
  -contracts-file /contracts/contracts.json \
  -minter-key-file /config/key

# Abrir cliente interativo conectado a qualquer empresa (ex.: PC 1)
docker run -it --rm vaijunto:local /app/bin/api-client -addr <IP_A>:8080

# Auditor independente consultando direto o nó Besu do PC 3 (sem passar pelas empresas)
docker run --rm \
  -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local \
  /app/bin/auditor \
  -rpc http://<IP_C>:8545 \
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

## Testes Automatizados e Demonstração de Falhas

### 1. Smart Contracts (Foundry)
```bash
cd contracts
forge test -vv
```

### 2. Suíte Go com Race Detector (com Besu ativo)
```bash
# Compilar binários estáticos
CGO_ENABLED=0 go build ./...

# Rodar toda a suíte (unitários, 2PC, auditor independente e segurança on-chain)
go test -race -count=1 ./...

# Rodar apenas os testes de segurança blockchain:
go test -v -count=1 -run "TestSecurity" ./tests/integration/...

# Rodar apenas o auditor independente:
go test -v -count=1 ./cmd/auditor/...
```

Cobertura de integração e segurança adicionada para o PBL 3:
- **`TestConsortium2PCWithBesuEscrowAndReputation`:** fluxo completo multitrecho inter-empresas integrando 2PC, `VaiJuntoEscrow` e `VaiJuntoReputation`.
- **`TestSecurityDoubleSpendPrevented`:** duas reservas concorrentes disputando os mesmos `3000` centavos; apenas 1 confirma e a segunda sofre revert na EVM com rollback do assento no 2PC.
- **`TestSecurityAntiImpersonationAndDuplicateRating`:** bloqueia conclusão de trecho por terceiro, avaliação por não-participante e avaliação duplicada.
- **`TestSecurityCompanyMigrationPreservesReputation`:** bloqueia recadastro Sybil com o mesmo `identityHash` em nova carteira e prova preservação de nota após `updateCompany`.
- **`TestAuditorIndependentFromCompanyServers`:** audita saldo, identidade, reputação e eventos do escrow consultando apenas `besu-c`, sem servidores de empresa ligados.

### 3. Script Automatizado de Queda e Adulteração de Nó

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

---

## Fundamentos de Segurança

- **Não-Custodialidade (ECDSA `secp256k1`):** chaves privadas ficam apenas no cliente; servidores de empresa recebem transações já assinadas (`signed_tx`), tornando impossível gastar créditos ou avaliar em nome de outro usuário (`msg.sender` autenticado criptograficamente).
- **Execução Determinística na EVM:** toda regra financeira (saldo `VJT`, liberação de escrow e faixas temporais de cancelamento) executa de forma idêntica em todos os validadores Besu.
- **Consenso Clique PoA (3 Validadores):** garante continuidade operacional mesmo com a queda de 1 nó validador e impede que um nó com estado local adulterado corrompa os pares honestos.
- **Reputação Imutável e Portátil:** registros em `VaiJuntoReputation` são estritamente *append-only* e ancorados no `identityHash` único do `IdentityRegistry`, impedindo apagamento de histórico na troca de empresa.
- **Auditabilidade Independente:** qualquer auditor externo pode reconstruir extratos, eventos de escrow e histórico de reputação consultando diretamente o RPC de um nó da rede via `cmd/auditor`.

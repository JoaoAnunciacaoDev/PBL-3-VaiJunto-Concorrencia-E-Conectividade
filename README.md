# VaiJunto — Consórcio Distribuído de Caronas Compartilhadas com Ledger Blockchain

Aplicação distribuída de caronas compartilhadas construída em Go + Solidity para **Concorrência e Conectividade (PBL 2 e PBL 3)**.

O sistema implementa um **consórcio descentralizado** formado por múltiplas empresas independentes (`empresa-a`, `empresa-b`, `empresa-c`) sem banco de dados compartilhado nem autoridade central única:
- **Coordenação de Assentos e Concorrência (PBL 2):** **Two-Phase Commit (2PC)**, **Relógios Lógicos de Lamport**, **Locks temporizados por TTL** e **Write-Ahead Log (WAL)** com `fsync`.
- **Ledger Distribuído, Pagamentos e Reputação Imutável (PBL 3):** Rede permissionada **Hyperledger Besu** com 3 nós validadores (**Clique PoA**, `chainId: 13370`, gas zero), **carteiras ECDSA não-custodiais (`secp256k1`)** no cliente e 4 smart contracts em Solidity (**Token VJT**, **Identidade**, **Escrow Atômico** e **Reputação *append-only***).

---

## Arquitetura Distribuída e Blockchain

Cada empresa do consórcio executa um servidor Go completo e isolado pareado com seu próprio nó validador Hyperledger Besu:

1. **Servidor da Empresa (`api-server`):**
   - **Porta TCP (`:8080`, `:8082`, `:8084`):** atendimento a clientes de terminal (`api-client`).
   - **Porta HTTP REST (`:8081`, `:8083`, `:8085`):** coordenação inter-servidores via Gin Gonic (`/internal/v1/...`).
   - **Estado Local Isolado + WAL + Locks TTL:** controle atômico de assentos via 2PC.
2. **Nó Hyperledger Besu (`besu-a`, `besu-b`, `besu-c`):**
   - **Portas JSON-RPC (`:8545`, `:8547`, `:8549`):** sincronização P2P de blocos e execução determinística na EVM.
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
| **`VaiJuntoEscrow.sol`** | Escrow e liquidação multitrecho | Trava `VJT` na reserva; libera pagamento aos motoristas ao concluir todos os trechos (`completeSegment`); aplica cancelamentos por faixa (`>24h` 100%, `2h–24h` 70%/30%, `<2h` retenção + `LATE_CANCELLATION`) e `reportNoShow`. |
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
└── tests/integration/          # Suíte E2E (2PC, crash WAL, segurança e fraudes blockchain)
```

---

## Pré-requisitos

- **Go 1.27** ou superior (`go version`)
- **Docker e Docker Compose**
- **Foundry (`forge`)** *(opcional, apenas para rodar os testes unitários Solidity em `contracts/`)*

---

## Como Executar

### 1. Subir a Stack Completa via Docker Compose

O [docker-compose.yaml](file:///c:/Users/js528/Documents/GitHub/PBL-3-VaiJunto-Concorrencia-E-Conectividade/docker/docker-compose.yaml) sobe os 3 validadores Besu (`besu-a`, `besu-b`, `besu-c`), implanta os contratos (`deploy-contracts -skip-if-exists`), inicializa os 3 servidores de empresa (`empresa-a`, `empresa-b`, `empresa-c`) e executa o `seed` (incluindo mint de `50000` VJT = R$ 500,00 por passageiro):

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

---

## Catálogo de Dados do Seed

> O `cmd/seed` cria caronas para hoje (`D`) e amanhã (`D+1`) e distribui **50000 VJT (R$ 500,00)** para cada passageiro.

- **Senha padrão das contas:** `12345678Abc#`
- **Empresa A (`:8080`):** Passageira `alice@gmail.com` | Motorista `ana@empresa-a.com` (`ANA-1A01`)
  - `Salvador -> Alagoinhas` e `Feira de Santana -> Salvador` (08:00, R$ 35,00)
- **Empresa B (`:8082`):** Passageiro `beto@gmail.com` | Motorista `bruno@empresa-b.com` (`BRU-2B02`)
  - `Feira de Santana -> Lençóis` (09:00, R$ 65,00) e `Feira de Santana -> Salvador` (08:15, R$ 30,00)
- **Empresa C (`:8084`):** Passageira `carla@gmail.com` | Motorista `carlos@empresa-c.com` (`CAR-3C03`)
  - `Lençóis -> Vitória da Conquista` (14:00, R$ 55,00) e `Feira de Santana -> Salvador` (08:30, R$ 25,00)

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

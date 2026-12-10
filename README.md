# VaiJunto — Consórcio Distribuído de Caronas com Blockchain

Sistema distribuído de caronas compartilhadas desenvolvido em **Go** e **Solidity** para a disciplina de Concorrência e Conectividade (PBL 2 e PBL 3).

A ideia do projeto é simular um consórcio formado por três empresas independentes (`empresa-a`, `empresa-b` e `empresa-c`) sem servidor central e sem banco de dados compartilhado. A coordenação de assentos entre empresas vem do PBL 2 (usando **Two-Phase Commit (2PC)**, relógios lógicos de Lamport, locks com TTL e WAL com `fsync`), enquanto a camada financeira e de reputação do PBL 3 foi construída sobre uma blockchain permissionada em **Hyperledger Besu** com 4 contratos inteligentes em Solidity.

---

## Como a arquitetura funciona

Cada empresa roda de forma isolada em dois contêineres principais:

1. **Servidor da empresa (`api-server`):**
   - Atende os usuários de terminal (`api-client`) via TCP na porta `:8080`.
   - Conversa com as outras empresas via REST (Gin Gonic) na porta `:8081` para montar itinerários e executar o 2PC.
   - Mantém o próprio armazenamento local, WAL, locks de assento e um cache periódico das caronas dos parceiros (assim, se um servidor cair, os demais continuam conseguindo consultar as caronas e reservas dele, usando também a blockchain como fallback).
2. **Nó validador Besu (`besu-a`, `besu-b`, `besu-c`):**
   - Mantém a cópia local do livro-razão, sincroniza blocos com os outros nós na porta P2P `:30303` e expõe JSON-RPC na `:8545`.
3. **Auditor independente (`cmd/auditor`):**
   - Ferramenta de linha de comando que lê direto do JSON-RPC de qualquer nó Besu, sem precisar que nenhum servidor Go das empresas esteja ligado.

```text
  [api-client] ──signed_tx (ECDSA)──► [Empresa A] ◄──REST 2PC──► [Empresa B]
                                           │                          │
                                    JSON-RPC (:8545)           JSON-RPC (:8547)
                                           ▼                          ▼
  [auditor] ──JSON-RPC (:8549)─────► [Besu C] ◄───P2P Clique───► [Besu A / B]
```

### Por que Hyperledger Besu e rede permissionada?

Preferimos usar o **Hyperledger Besu** (cliente Ethereum corporativo, fixado na versão `24.10.0`) em vez de criar uma blockchain do zero. Implementar consenso, rede P2P, Merkle Patricia Trie e máquina virtual na mão traria muito risco de falha de segurança; com o Besu, já temos toda essa base pronta e pudemos focar nas regras do consórcio em Solidity.

A rede é **permissionada** (e não pública) porque o consórcio é fechado entre empresas conhecidas. Com isso, só os validadores cadastrados no [blockchain/genesis.json](blockchain/genesis.json) podem selar blocos, conseguimos operar com **taxa de gas zero** (`zeroBaseFee: true` e `--min-gas-price=0`) e não ficamos sujeitos a oscilações ou custos de redes públicas.

### Consenso, disponibilidade e retorno de nós

Usamos o consenso **Clique PoA (EIP-225)** com os 3 validadores (`besu-a`, `besu-b`, `besu-c`). A prioridade para propor cada bloco depende da altura do bloco e da posição do validador na lista de signatários: quem está na vez (*in-turn*) tem prioridade, e os demais podem propor fora da vez (*out-of-turn*) após um atraso aleatório. Isso reduz conflitos e *forks*, embora o Clique não ofereça finalização determinística como protocolos BFT (ex.: QBFT).

A escolha do Clique também se encaixa no tamanho do consórcio: enquanto o QBFT precisa de pelo menos 4 nós ($3f + 1$) para tolerar 1 falha, no Clique com 3 signatários **2 validadores ativos conseguem continuar alternando a produção de blocos** quando 1 nó cai (pela regra de janela $\lfloor N/2 \rfloor + 1$), aceitando as limitações de finalização desse consenso.

O intervalo de blocos foi configurado em `blockperiodseconds: 2` como um meio-termo entre tempo de resposta aceitável durante o 2PC e geração de blocos vazios — mantendo uma cadência previsível de inclusão sem precisar montar um coordenador próprio sob demanda (lembrando que propagação na rede e blocos *out-of-turn* podem estender um pouco o tempo real de confirmação).

Se um nó cair e voltar depois, o próprio Besu se reconecta aos outros via `--bootnodes` (porta `:30303`) e, em `--sync-mode=FULL`, baixa, valida e reexecuta os blocos perdidos até igualar o estado da rede.

### Imutabilidade e adulteração de histórico

Cada bloco carrega o hash do bloco anterior (`parentHash`), as raízes da Merkle Patricia Trie (`stateRoot`, `transactionsRoot`, `receiptsRoot`) e a assinatura ECDSA do validador. Qualquer tentativa de editar uma transação ou saldo antigo quebra esses hashes e invalida a assinatura.

Se alguém corromper ou adulterar o banco local (RocksDB) de um nó, o Besu detecta a inconsistência ao iniciar e recusa servir o estado forjado. Da mesma forma, se um nó tentar propagar um bloco adulterado pela rede P2P, os nós honestos validam o cabeçalho, a assinatura e o `stateRoot` e rejeitam o bloco automaticamente, sem intervenção manual.

---

## Smart Contracts (`contracts/src/`)

Toda a lógica financeira e de reputação roda dentro da EVM em quatro contratos:

| Contrato | O que faz | Principais regras na rede |
|---|---|---|
| **`VaiJuntoToken.sol`** | Token ERC-20 `VJT` em centavos (`decimals = 2`) | Modelo *Account-Based* (`balanceOf`); emissão restrita a `onlyMinter`; impede gasto duplo pela validação de saldo e `nonce`. |
| **`IdentityRegistry.sol`** | Liga o `identityHash` (CPF) à carteira do usuário | Garante vínculo único entre CPF e carteira; permite trocar de empresa (`updateCompany`) sem perder o histórico. |
| **`VaiJuntoEscrow.sol`** | Cofre (escrow) das reservas multitrecho | Trava `VJT` na reserva; só libera o pagamento aos motoristas quando todos os trechos terminam; aplica cancelamentos usando `block.timestamp` e trata ausências (`reportNoShow`). |
| **`VaiJuntoReputation.sol`** | Registro *append-only* de reputação | Não possui edição nem remoção; verifica no `VaiJuntoEscrow` se quem avalia ou denuncia realmente participou do trecho. |

### Moeda digital (`VJT`) e gasto duplo

Os saldos seguem o modelo **Account-Based** padrão da EVM (`mapping(address => uint256) balanceOf` + `nonce` sequencial por conta), trabalhando em centavos inteiros para evitar erro de arredondamento. A emissão de créditos é feita por `mint(to, amount)` (restrita a `onlyMinter`, com `setMinter` disponível para autorizar outras empresas do consórcio).

O gasto duplo é barrado na própria EVM: transações de uma mesma conta seguem ordem estrita de `nonce`. Se um passageiro tentar gastar os mesmos créditos em duas reservas simultâneas em empresas diferentes, a primeira transação minerada debita o saldo e a segunda reverte com `"Insufficient balance"`, fazendo o coordenador disparar `2PC ABORT` e liberar os assentos.

### Pagamento do itinerário junto com o 2PC

A reserva atômica integra o 2PC com o contrato `VaiJuntoEscrow`:

1. O `api-client` consulta o `nonce` atual e os endereços dos contratos via `get_chain_info`, assina a chamada `createItinerary` localmente (`gasPrice = 0`) e manda o `signed_tx` no `confirm_reservation`.
2. O servidor coordenador trava os assentos nas empresas envolvidas (`2PC PREPARE`, gravando `WAL: PREPARED`).
3. Antes de confirmar, o hook `beforeCommit` envia o `signed_tx` ao nó Besu e aguarda a mineração:
   - Se a EVM **reverter** (saldo insuficiente, gasto duplo, etc.), o dinheiro nem sai da conta e o coordenador faz `2PC ABORT`, liberando todos os assentos.
   - Se **confirmar**, os créditos ficam presos no escrow, o servidor grava `WAL: COMMITTED` com `fsync` e envia `2PC COMMIT` aos participantes.
4. À medida que cada motorista finaliza seu trecho (`completeSegment`), o valor continua retido no contrato. Só quando todos os trechos do itinerário são concluídos (`completedSegments == segmentCount`) é que `_settleItinerary` divide e transfere o valor para cada motorista (mesmo de empresas diferentes) em uma única transação atômica.

### Regras de cancelamento na rede

As devoluções e retenções são calculadas direto no `VaiJuntoEscrow.sol`, sem depender da decisão nem do relógio do servidor da empresa. Para saber se o cancelamento foi dentro do prazo, o contrato compara `earliestDeparture` com o `block.timestamp` do bloco minerado:

- **24h ou mais antes da partida:** reembolso de 100% para o passageiro.
- **Entre 2h e 24h:** 70% volta para o passageiro e 30% vai para os motoristas dos trechos.
- **Menos de 2h:** 100% retido para os motoristas + registro automático de cancelamento tardio (`LATE_CANCELLATION`) na reputação.
- **Cancelamento pelo motorista (`cancelByDriver`):** devolução de 100% ao passageiro + registro de `DRIVER_CANCELLATION` contra o motorista.
- **Ausência no embarque (`reportNoShow`):** paga os motoristas dos trechos já concluídos e do trecho onde houve ausência, devolve os trechos futuros ao passageiro e registra `NO_SHOW` na reputação.

### Reputação, identidade por CPF e chaves privadas

Os registros em `VaiJuntoReputation.sol` (avaliações, ausências, cancelamentos tardios, cancelamentos pelo motorista e denúncias) são apenas de adição (*append-only*): nenhuma empresa consegue editar ou apagar notas dos seus usuários.

Ao se cadastrar, o usuário informa seu **CPF (11 dígitos)**, que gera o `identityHash` global no `IdentityRegistry.sol`. A carteira ECDSA (`secp256k1`) é criada no cliente e a chave privada fica salva apenas no dispositivo do usuário em `~/.vaijunto/wallets/<cpf>.key` (permissão `0600`) — os servidores das empresas nunca têm acesso à chave privada *(contas do `seed` usam derivação determinística pelo CPF apenas para facilitar o uso na demonstração)*.

Se o usuário mudar de empresa usando o mesmo CPF, o cliente carrega a mesma carteira e chama `updateCompany`, levando saldo e histórico de reputação junto. Se tentar criar outra carteira com o mesmo CPF para limpar o histórico, o contrato bloqueia (`"Identity already registered"`).

Como toda transação chega assinada pelo cliente e a EVM autentica `msg.sender` via `ecrecover`, ninguém consegue gastar créditos de terceiros, reservar em nome de outro ou avaliar sem ter viajado (o contrato checa `getSegmentParticipation` no escrow e impede avaliações duplicadas).

---

## Estrutura do Projeto

```text
.
├── blockchain/                 # genesis.json (Clique PoA), contracts.json e chaves dos 3 nós Besu
├── cmd/
│   ├── api-client/             # Cliente de terminal com carteira local não-custodial
│   ├── api-server/             # Servidor da empresa (TCP + REST 2PC + integração Besu)
│   ├── auditor/                # CLI independente de auditoria via JSON-RPC do Besu
│   ├── deploy-contracts/       # Deploy determinístico dos 4 contratos
│   ├── seed/                   # Carga inicial de contas, saldo VJT, caronas e avaliações
│   └── simulator/              # Simulador de carga concorrente
├── contracts/                  # Contratos Solidity (src/ e foundry.toml)
├── docker/
│   ├── Dockerfile              # Build multi-stage dos binários Go
│   └── docker-compose.yaml     # Stack completa local (3 Besu + deploy + 3 empresas + seed)
├── internal/
│   ├── chain/                  # Cliente ethclient, carteiras, txbuilder e bindings abigen
│   ├── client/                 # Menus de terminal e assinatura offline
│   ├── consortium/             # Coordenador 2PC, Lamport Clock, LockStore com TTL e WAL
│   ├── enum/                   # Cidades e enums de domínio
│   ├── httpapi/                # API REST inter-servidores (Gin)
│   ├── models/                 # Entidades Ride, Stage, User, Reservation
│   ├── protocol/               # Mensagens TCP/JSON
│   ├── server/                 # Repositório, handlers, cache de peers e integração blockchain
│   └── utils/                  # Utilitários de terminal e arquivos
├── PROTOCOL.md                 # Documentação do protocolo TCP/JSON
└── REST_API.md                 # Documentação da API REST entre empresas
```

---

## Pré-requisitos

- **Docker e Docker Compose**
- **Go 1.27+** *(opcional, só se for compilar fora do Docker)*

---

## Como Executar

### Opção 1 — Tudo em 1 máquina (Docker Compose)

O [docker/docker-compose.yaml](docker/docker-compose.yaml) sobe os 3 nós Besu, faz o deploy dos contratos, inicia as 3 empresas e roda o `seed`:

```bash
# Subir toda a stack
docker compose -f docker/docker-compose.yaml up -d --build

# Conferir status e logs
docker compose -f docker/docker-compose.yaml ps -a
docker compose -f docker/docker-compose.yaml logs -f empresa-a empresa-b empresa-c
```

Portas expostas no host:
- **Empresas (TCP / REST):** Empresa A (`8080` / `8081`), Empresa B (`8082` / `8083`), Empresa C (`8084` / `8085`).
- **Besu (JSON-RPC):** `besu-a` (`8545`), `besu-b` (`8547`), `besu-c` (`8549`).

Abrir o cliente interativo:
```bash
docker compose -f docker/docker-compose.yaml run --rm client
docker compose -f docker/docker-compose.yaml run --rm client -addr empresa-b:8080
```

Rodar o auditor independente (direto no `besu-c`, sem passar pelas empresas):
```bash
docker compose -f docker/docker-compose.yaml run --rm auditor status
docker compose -f docker/docker-compose.yaml run --rm auditor user -identity "11111111111"
docker compose -f docker/docker-compose.yaml run --rm auditor itinerary -id "<UUID-DO-ITINERARIO>"
```

Para limpar tudo e resetar os volumes:
```bash
docker compose -f docker/docker-compose.yaml down -v
```

---

### Opção 2 — Emulação em 3 PCs distintos do laboratório (`docker run`)

Para rodar 1 empresa + 1 nó Besu em cada PC da rede local, não precisa editar código, `genesis.json` nem as chaves em `blockchain/nodes/`. Basta substituir `<IP_A>`, `<IP_B>` e `<IP_C>` pelos IPs reais das 3 máquinas (garantindo que os relógios estejam sincronizados com `date -u` e as portas `8080`, `8081`, `8545` TCP e `30303` TCP/UDP estejam abertas).

#### 1. Construir a imagem em cada PC
```bash
docker build -t vaijunto:local -f docker/Dockerfile .
```

#### 2. Subir o nó Besu em cada PC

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

Confirme se os 3 nós se conectaram (`net_peerCount` deve retornar `"0x2"`):
```bash
curl -s -X POST http://<IP_A>:8545 -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"net_peerCount","params":[],"id":1}'
```

#### 3. Implantar os contratos (rodar 1 vez, no PC 1)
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
> Partindo de volumes limpos, o deploy com `node-a/key` gera os mesmos endereços determinísticos já salvos em `blockchain/contracts.json` nos 3 PCs.

#### 4. Subir os servidores `api-server` em cada PC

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

#### 5. Rodar o seed, abrir o cliente e usar o auditor
```bash
# Povoar contas, saldo inicial VJT, caronas e avaliações iniciais
docker run --rm \
  -v "${PWD}/blockchain/nodes/node-a/key:/config/key:ro" \
  -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local \
  /app/bin/seed \
  -servers="empresa-a=<IP_A>:8080,empresa-b=<IP_B>:8080,empresa-c=<IP_C>:8080" \
  -chain-rpc http://<IP_A>:8545 \
  -contracts-file /contracts/contracts.json \
  -minter-key-file /config/key

# Abrir o cliente interativo conectado à empresa desejada
docker run -it --rm vaijunto:local /app/bin/api-client -addr <IP_A>:8080

# Auditor independente consultando direto o nó Besu do PC 3
docker run --rm \
  -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local \
  /app/bin/auditor \
  -rpc http://<IP_C>:8545 \
  -contracts-file /contracts/contracts.json \
  status
```

---

## Contas e Dados do Seed

O `cmd/seed` cria caronas para hoje e amanhã, distribui **50000 VJT (R$ 500,00)** para cada passageiro e registra uma viagem inicial concluída para que as contas já comecem com avaliações na blockchain.

- **Senha padrão:** `12345678Abc#`
- **Empresa A:** Passageira `alice@gmail.com` (CPF `11111111111`) | Motorista `ana@empresa-a.com` (CPF `22222222222`, placa `ANA-1A01`)
  - `Salvador -> Feira de Santana` (07:00, R$ 35,00) + `Feira de Santana -> Alagoinhas` (08:45, R$ 20,00)
  - `Feira de Santana -> Salvador` (08:00, R$ 35,00)
- **Empresa B:** Passageiro `beto@gmail.com` (CPF `33333333333`) | Motorista `bruno@empresa-b.com` (CPF `44444444444`, placa `BRU-2B02`)
  - `Feira de Santana -> Lençóis` (09:00, R$ 65,00) e `Feira de Santana -> Salvador` (08:15, R$ 30,00)
- **Empresa C:** Passageira `carla@gmail.com` (CPF `55555555555`) | Motorista `carlos@empresa-c.com` (CPF `66666666666`, placa `CAR-3C03`)
  - `Lençóis -> Vitória da Conquista` (14:00, R$ 55,00), `Feira de Santana -> Salvador` (08:30, R$ 25,00) e `Feira de Santana -> Salvador` (10:00, R$ 20,00 — 1 vaga)

---

## Como Provocar Queda e Adulteração de Nó

**Acompanhar os blocos avançando ao vivo (no PC 1 ou PC 2):**
```bash
watch -n 2 'curl -s -X POST http://<IP_A>:8545 -H "Content-Type: application/json" -d "{\"jsonrpc\":\"2.0\",\"method\":\"eth_blockNumber\",\"params\":[],\"id\":1}"'
```

**Queda de nó e ressincronização (no PC 3):**
```bash
# Derrubar o nó validador (ou também o servidor: docker stop besu-c empresa-c)
docker stop besu-c

# Enquanto está parado, eth_blockNumber no PC 1 continua subindo com 2 de 3 validadores.
# Ao religar, o besu-c baixa automaticamente os blocos perdidos:
docker start besu-c

# Conferir a sincronização no PC 3 pelo auditor:
docker run --rm -v "${PWD}/blockchain/contracts.json:/contracts/contracts.json:ro" \
  vaijunto:local /app/bin/auditor -rpc http://<IP_C>:8545 -contracts-file /contracts/contracts.json status
```

**Adulteração do histórico local e recuperação (no PC 3):**
```bash
# Parar o nó e corromper os arquivos de índice do RocksDB
docker stop besu-c
docker run --rm -v besu-c-data:/data alpine sh -c \
  'printf "TAMPERED_CORRUPT_STATE" > /data/database/CURRENT; for f in /data/database/MANIFEST*; do printf "BAD_MANIFEST" > "$f"; done'

# Tentar subir de novo e conferir nos logs que o nó falha sem servir dados adulterados
docker start besu-c
docker logs --tail 20 besu-c

# Limpar o estado corrompido para reconstruir o histórico a partir de besu-a e besu-b
docker stop besu-c
docker run --rm -v besu-c-data:/data alpine sh -c 'rm -rf /data/database /data/caches /data/DATABASE_METADATA.json'
docker start besu-c
```

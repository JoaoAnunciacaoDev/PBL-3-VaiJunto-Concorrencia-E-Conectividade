#!/usr/bin/env bash
set -euo pipefail

COMPOSE_FILE="${1:-docker/docker-compose.yaml}"
RPC_A="http://localhost:8545"
RPC_B="http://localhost:8547"
RPC_C="http://localhost:8549"

rpc_block_number() {
  local url="$1"
  local resp hex
  resp="$(curl -fsS -X POST "$url" -H "Content-Type: application/json" -d '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}')"
  hex="$(printf '%s' "$resp" | sed -n 's/.*"result":"0x\([0-9a-fA-F]*\)".*/\1/p')"
  [ -n "$hex" ] || return 1
  printf '%d\n' "$((16#$hex))"
}

echo "=== [Cenario A] Queda de no (besu-c) e ressincronizacao automatica ==="
bA0="$(rpc_block_number "$RPC_A")"
bB0="$(rpc_block_number "$RPC_B")"
bC0="$(rpc_block_number "$RPC_C")"
echo "Antes da queda -> besu-a=$bA0, besu-b=$bB0, besu-c=$bC0"

docker compose -f "$COMPOSE_FILE" stop besu-c >/dev/null
sleep 6

bA1="$(rpc_block_number "$RPC_A")"
bB1="$(rpc_block_number "$RPC_B")"
if [ "$bA1" -le "$bA0" ] || [ "$bB1" -le "$bB0" ]; then
  echo "ERRO: rede nao avancou com besu-c parado" >&2
  exit 1
fi
echo "Rede seguiu operando sem besu-c -> besu-a=$bA1, besu-b=$bB1"

docker compose -f "$COMPOSE_FILE" start besu-c >/dev/null
synced=0
for _ in $(seq 1 30); do
  sleep 2
  if bCNow="$(rpc_block_number "$RPC_C" 2>/dev/null)"; then
    bANow="$(rpc_block_number "$RPC_A")"
    if [ "$bCNow" -ge "$((bANow - 2))" ] && [ "$bCNow" -gt "$bC0" ]; then
      echo "besu-c ressincronizado -> besu-a=$bANow, besu-c=$bCNow"
      synced=1
      break
    fi
  fi
done
[ "$synced" -eq 1 ] || { echo "ERRO: timeout ao ressincronizar besu-c" >&2; exit 1; }

echo ""
echo "=== [Cenario B] Adulteracao de disco no besu-c e rejeicao pela rede ==="
CID_C="$(docker compose -f "$COMPOSE_FILE" ps -q besu-c | head -n1)"
VOL_C="$(docker inspect --format '{{range .Mounts}}{{if eq .Destination "/var/lib/besu"}}{{.Name}}{{end}}{{end}}' "$CID_C")"
[ -n "$VOL_C" ] || { echo "ERRO: volume de /var/lib/besu nao encontrado" >&2; exit 1; }
echo "Volume descoberto dinamicamente: $VOL_C"

docker compose -f "$COMPOSE_FILE" stop besu-c >/dev/null
docker run --rm -v "${VOL_C}:/data" alpine sh -c 'printf "TAMPERED_CORRUPT_STATE" > /data/database/CURRENT; for f in /data/database/MANIFEST*; do printf "BAD_MANIFEST" > "$f"; done'

bABefore="$(rpc_block_number "$RPC_A")"
docker compose -f "$COMPOSE_FILE" start besu-c >/dev/null
sleep 6

if rpc_block_number "$RPC_C" >/dev/null 2>&1; then
  echo "ERRO: besu-c respondeu mesmo com banco adulterado" >&2
  exit 1
fi
bAAfter="$(rpc_block_number "$RPC_A")"
[ "$bAAfter" -gt "$bABefore" ] || { echo "ERRO: rede honesta parou" >&2; exit 1; }
echo "Rejeicao confirmada: besu-c nao serviu estado adulterado; nos honestos avancaram para bloco $bAAfter"

echo "Recuperando besu-c via ressincronizacao limpa..."
docker compose -f "$COMPOSE_FILE" stop besu-c >/dev/null
docker run --rm -v "${VOL_C}:/data" alpine sh -c 'rm -rf /data/database /data/caches /data/DATABASE_METADATA.json'
docker compose -f "$COMPOSE_FILE" start besu-c >/dev/null

recovered=0
for _ in $(seq 1 35); do
  sleep 2
  health="$(docker inspect --format '{{.State.Health.Status}}' "$CID_C" 2>/dev/null || true)"
  if [ "$health" = "healthy" ] && bCNow="$(rpc_block_number "$RPC_C" 2>/dev/null)"; then
    bANow="$(rpc_block_number "$RPC_A")"
    if [ "$bCNow" -ge "$((bANow - 2))" ]; then
      echo "besu-c recuperado e sincronizado -> health=$health, besu-a=$bANow, besu-c=$bCNow"
      recovered=1
      break
    fi
  fi
done
[ "$recovered" -eq 1 ] || { echo "ERRO: besu-c nao recuperou a tempo" >&2; exit 1; }
echo "Demonstracao concluida com sucesso!"

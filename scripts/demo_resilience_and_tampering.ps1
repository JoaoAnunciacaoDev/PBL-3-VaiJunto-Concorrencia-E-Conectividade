param(
    [string]$ComposeFile = "docker/docker-compose.yaml"
)

$ErrorActionPreference = "Stop"

function Invoke-JsonRpc {
    param(
        [string]$Url,
        [string]$Method
    )
    $body = @{ jsonrpc = "2.0"; method = $Method; params = @(); id = 1 } | ConvertTo-Json -Compress
    $resp = Invoke-RestMethod -Uri $Url -Method Post -ContentType "application/json" -Body $body -TimeoutSec 3
    if ($resp.error) {
        throw "RPC error from $Url ($Method): $($resp.error.message)"
    }
    return $resp.result
}

function Get-BlockNumber {
    param([string]$Url)
    $hex = Invoke-JsonRpc -Url $Url -Method "eth_blockNumber"
    return [Convert]::ToInt64($hex.Substring(2), 16)
}

function Get-PeerCount {
    param([string]$Url)
    $hex = Invoke-JsonRpc -Url $Url -Method "net_peerCount"
    return [Convert]::ToInt64($hex.Substring(2), 16)
}

$rpcA = "http://localhost:8545"
$rpcB = "http://localhost:8547"
$rpcC = "http://localhost:8549"

Write-Host "=== [Cenario A] Queda de no (besu-c) e ressincronizacao automatica ===" -ForegroundColor Cyan
$bA0 = Get-BlockNumber $rpcA
$bB0 = Get-BlockNumber $rpcB
$bC0 = Get-BlockNumber $rpcC
$pA0 = Get-PeerCount $rpcA
Write-Host "Antes da queda -> besu-a=$bA0 (peers=$pA0), besu-b=$bB0, besu-c=$bC0"

Write-Host "Parando besu-c..." -ForegroundColor Yellow
docker compose -f $ComposeFile stop besu-c | Out-Null
Start-Sleep -Seconds 6

$bA1 = Get-BlockNumber $rpcA
$bB1 = Get-BlockNumber $rpcB
if ($bA1 -le $bA0 -or $bB1 -le $bB0) {
    throw "Rede nao avancou enquanto besu-c estava parado (a: $bA0->$bA1, b: $bB0->$bB1)"
}
Write-Host "Rede seguiu operando sem besu-c -> besu-a=$bA1, besu-b=$bB1" -ForegroundColor Green

Write-Host "Religando besu-c..." -ForegroundColor Yellow
docker compose -f $ComposeFile start besu-c | Out-Null

$synced = $false
for ($i = 0; $i -lt 30; $i++) {
    Start-Sleep -Seconds 2
    try {
        $bANow = Get-BlockNumber $rpcA
        $bCNow = Get-BlockNumber $rpcC
        if ($bCNow -ge ($bANow - 2) -and $bCNow -gt $bC0) {
            Write-Host "besu-c ressincronizado com sucesso! besu-a=$bANow, besu-c=$bCNow" -ForegroundColor Green
            $synced = $true
            break
        }
    } catch {
        # aguarda RPC inicializar
    }
}
if (-not $synced) {
    throw "besu-c nao ressincronizou dentro do tempo esperado"
}

Write-Host "`n=== [Cenario B] Adulteracao de disco no besu-c e rejeicao pela rede ===" -ForegroundColor Cyan
$cidC = (docker compose -f $ComposeFile ps -q besu-c | Select-Object -First 1).Trim()
if (-not $cidC) {
    throw "Container besu-c nao encontrado"
}
$volC = ((docker inspect $cidC | ConvertFrom-Json)[0].Mounts | Where-Object { $_.Destination -eq "/var/lib/besu" } | Select-Object -First 1).Name
if (-not $volC) {
    throw "Volume de /var/lib/besu nao encontrado no container besu-c"
}
Write-Host "Volume descoberto dinamicamente: $volC"

Write-Host "Parando besu-c e adulterando RocksDB (CURRENT / MANIFEST)..." -ForegroundColor Yellow
docker compose -f $ComposeFile stop besu-c | Out-Null
docker run --rm -v "${volC}:/data" alpine sh -c 'printf "TAMPERED_CORRUPT_STATE" > /data/database/CURRENT; for f in /data/database/MANIFEST*; do printf "BAD_MANIFEST" > "$f"; done'

$bABeforeTamper = Get-BlockNumber $rpcA
Write-Host "Iniciando besu-c com banco adulterado..." -ForegroundColor Yellow
docker compose -f $ComposeFile start besu-c | Out-Null
Start-Sleep -Seconds 6

$statusAfterTamper = (docker inspect $cidC | ConvertFrom-Json)[0].State.Status
$rpcCFailed = $false
try {
    $null = Get-BlockNumber $rpcC
} catch {
    $rpcCFailed = $true
}

$bAAfterTamper = Get-BlockNumber $rpcA
$bBAfterTamper = Get-BlockNumber $rpcB
if ($bAAfterTamper -le $bABeforeTamper) {
    throw "Rede honesta parou apos adulteracao do besu-c"
}

if ($statusAfterTamper -ne "running" -or $rpcCFailed) {
    Write-Host "Rejeicao confirmada: besu-c nao serviu estado adulterado (status=$statusAfterTamper, rpcFalhou=$rpcCFailed)" -ForegroundColor Green
} else {
    throw "besu-c continuou respondendo RPC normalmente mesmo com RocksDB adulterado"
}
Write-Host "Nos honestos seguem intactos e minerando -> besu-a=$bAAfterTamper, besu-b=$bBAfterTamper" -ForegroundColor Green

Write-Host "`nRecuperando besu-c via ressincronizacao limpa a partir dos nos honestos..." -ForegroundColor Yellow
docker compose -f $ComposeFile stop besu-c | Out-Null
docker run --rm -v "${volC}:/data" alpine sh -c 'rm -rf /data/database /data/caches /data/DATABASE_METADATA.json'
docker compose -f $ComposeFile start besu-c | Out-Null

$recovered = $false
for ($i = 0; $i -lt 35; $i++) {
    Start-Sleep -Seconds 2
    try {
        $bANow = Get-BlockNumber $rpcA
        $bCNow = Get-BlockNumber $rpcC
        $health = (docker inspect $cidC | ConvertFrom-Json)[0].State.Health.Status
        if ($health -eq "healthy" -and $bCNow -ge ($bANow - 2)) {
            Write-Host "besu-c recuperado e sincronizado! health=$health, besu-a=$bANow, besu-c=$bCNow" -ForegroundColor Green
            $recovered = $true
            break
        }
    } catch {
        # aguarda resync
    }
}
if (-not $recovered) {
    throw "besu-c nao concluiu a recuperacao limpa"
}

Write-Host "`nDemonstracao de resiliencia e adulteracao concluida com sucesso!" -ForegroundColor Cyan

# Script de teste para Windows (PowerShell)

Write-Host "🧪 Testando Envoy Demo Project" -ForegroundColor Cyan
Write-Host "================================`n"

Write-Host "1️⃣ Testando User Service Load Balancing..." -ForegroundColor Yellow
Write-Host "Fazendo 10 requisições para /users..."
for ($i=1; $i -le 10; $i++) { 
    try {
        $response = Invoke-RestMethod -Uri "http://localhost:10000/users"
        Write-Host "  → Requisição $i : $($response.instance)" -ForegroundColor Green
    } catch {
        Write-Host "  → Requisição $i : ERRO" -ForegroundColor Red
    }
    Start-Sleep -Milliseconds 200
}

Write-Host "`n2️⃣ Testando Product Service Load Balancing..." -ForegroundColor Yellow
Write-Host "Fazendo 10 requisições para /products..."
for ($i=1; $i -le 10; $i++) { 
    try {
        $response = Invoke-RestMethod -Uri "http://localhost:10000/products"
        Write-Host "  → Requisição $i : $($response.instance)" -ForegroundColor Green
    } catch {
        Write-Host "  → Requisição $i : ERRO" -ForegroundColor Red
    }
    Start-Sleep -Milliseconds 200
}

Write-Host "`n3️⃣ Testando Health Checks..." -ForegroundColor Yellow
Write-Host "User Service Health:"
try {
    $health = Invoke-RestMethod -Uri "http://localhost:10000/users/health"
    $health | ConvertTo-Json
} catch {
    Write-Host "ERRO ao verificar health" -ForegroundColor Red
}

Write-Host "`nProduct Service Health:"
try {
    $health = Invoke-RestMethod -Uri "http://localhost:10000/products/health"
    $health | ConvertTo-Json
} catch {
    Write-Host "ERRO ao verificar health" -ForegroundColor Red
}

Write-Host "`n4️⃣ Verificando Admin Interface..." -ForegroundColor Yellow
Write-Host "Abrindo Admin Interface no navegador..."
Start-Process "http://localhost:9901"

Write-Host "`n✅ Teste concluído!" -ForegroundColor Green
Write-Host "`nPara mais informações:"
Write-Host "  - Admin Interface: http://localhost:9901"
Write-Host "  - Stats: http://localhost:9901/stats"
Write-Host "  - Clusters: http://localhost:9901/clusters"

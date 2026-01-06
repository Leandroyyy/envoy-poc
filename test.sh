#!/bin/bash

# Script de teste para o projeto Envoy Demo

echo "🧪 Testando Envoy Demo Project"
echo "================================"
echo ""

echo "1️⃣ Testando User Service Load Balancing..."
echo "Fazendo 10 requisições para /users..."
for i in {1..10}; do 
    RESPONSE=$(curl -s http://localhost:10000/users)
    INSTANCE=$(echo $RESPONSE | grep -o '"instance":"[^"]*"' | cut -d'"' -f4)
    echo "  → Requisição $i: $INSTANCE"
    sleep 0.2
done

echo ""
echo "2️⃣ Testando Product Service Load Balancing..."
echo "Fazendo 10 requisições para /products..."
for i in {1..10}; do 
    RESPONSE=$(curl -s http://localhost:10000/products)
    INSTANCE=$(echo $RESPONSE | grep -o '"instance":"[^"]*"' | cut -d'"' -f4)
    echo "  → Requisição $i: $INSTANCE"
    sleep 0.2
done

echo ""
echo "3️⃣ Testando Health Checks..."
echo "User Service Health:"
curl -s http://localhost:10000/users/health | jq '.'
echo ""
echo "Product Service Health:"
curl -s http://localhost:10000/products/health | jq '.'

echo ""
echo "4️⃣ Verificando Stats do Envoy..."
echo "Total de requests:"
curl -s http://localhost:9901/stats | grep "http.ingress_http.downstream_rq_total"

echo ""
echo "5️⃣ Verificando Clusters:"
curl -s http://localhost:9901/clusters | grep -E "user_service_cluster|product_service_cluster" | head -5

echo ""
echo "✅ Teste concluído!"
echo ""
echo "Para mais informações:"
echo "  - Admin Interface: http://localhost:9901"
echo "  - Stats: http://localhost:9901/stats"
echo "  - Clusters: http://localhost:9901/clusters"

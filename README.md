# 🚀 Envoy Proxy - Projeto de Demonstração

Este projeto demonstra os principais recursos do **Envoy Proxy** através de uma aplicação prática com múltiplos serviços backend em Go.

## 📋 O que é o Envoy?

Envoy é um proxy de alto desempenho desenvolvido para arquiteturas de microserviços modernas. Ele atua como um intermediário entre clientes e serviços, fornecendo:

- **Load Balancing**: Distribuição de tráfego entre múltiplas instâncias
- **Service Discovery**: Descoberta automática de serviços
- **Health Checking**: Monitoramento da saúde dos backends
- **Circuit Breaking**: Proteção contra falhas em cascata
- **Observabilidade**: Métricas detalhadas e logging
- **Roteamento Avançado**: Baseado em path, headers, etc.

## 🏗️ Arquitetura do Projeto

```
┌─────────────┐
│   Cliente   │
└──────┬──────┘
       │ HTTP :10000
       ▼
┌─────────────────────┐
│   Envoy Proxy       │
│   - Load Balancer   │
│   - Router          │
│   - Health Checker  │
└──────┬──────────────┘
       │
       ├─────────────┬───────────────┐
       ▼             ▼               ▼
┌──────────┐  ┌──────────┐   ┌──────────┐
│  User    │  │  User    │   │ Product  │ ...
│Service-1 │  │Service-2 │   │Service-1 │
└──────────┘  └──────────┘   └──────────┘
```

### Serviços:

- **Envoy Proxy** (porta 10000): Ponto de entrada único
- **User Service** (2 instâncias): API de usuários
- **Product Service** (2 instâncias): API de produtos

## 🎯 Recursos Demonstrados

### 1. **Load Balancing (Round-Robin)**
O Envoy distribui as requisições igualmente entre as instâncias disponíveis.

### 2. **Roteamento Baseado em Path**
- `/users/*` → User Service Cluster
- `/products/*` → Product Service Cluster

### 3. **Health Checking**
O Envoy verifica periodicamente a saúde de cada instância através do endpoint `/health`.

### 4. **Circuit Breaking**
Limites configurados para proteger os serviços de sobrecarga:
- Max connections: 100
- Max pending requests: 100
- Max retries: 3

### 5. **Retry Policy**
Retries automáticos em caso de erros 5xx (até 3 tentativas).

### 6. **Observabilidade**
Interface administrativa na porta 9901 com métricas detalhadas.

## 🚀 Como Executar

### Pré-requisitos

- Docker
- Docker Compose

### Iniciando o Projeto

```bash
# Clone ou navegue até o diretório
cd envoy-demo

# Iniciar todos os serviços
docker-compose up --build

# Ou em modo detached (background)
docker-compose up --build -d
```

### Parando os Serviços

```bash
docker-compose down
```

## 🧪 Testando o Envoy

### 1. Testar Load Balancing do User Service

Execute múltiplas requisições e observe que as respostas vêm de instâncias diferentes:

```bash
# Windows (PowerShell)
for ($i=1; $i -le 10; $i++) { 
    curl http://localhost:10000/users | ConvertFrom-Json | Select-Object instance
}

# Linux/Mac
for i in {1..10}; do 
    curl -s http://localhost:10000/users | jq '.instance'
done
```

**Resultado esperado**: Você verá alternância entre `user-service-1` e `user-service-2`.

### 2. Testar Load Balancing do Product Service

```bash
# Windows (PowerShell)
for ($i=1; $i -le 10; $i++) { 
    curl http://localhost:10000/products | ConvertFrom-Json | Select-Object instance
}

# Linux/Mac
for i in {1..10}; do 
    curl -s http://localhost:10000/products | jq '.instance'
done
```

### 3. Verificar Health Checks

```bash
curl http://localhost:10000/users/health
curl http://localhost:10000/products/health
```

### 4. Acessar a Interface Administrativa do Envoy

```bash
# Ver estatísticas completas
curl http://localhost:9901/stats

# Ver clusters configurados
curl http://localhost:9901/clusters

# Ver configuração atual
curl http://localhost:9901/config_dump

# Abrir no navegador
start http://localhost:9901
```

### 5. Testar Circuit Breaking

Simule falha derrubando uma instância:

```bash
# Parar uma instância do user service
docker-compose stop user-service-1

# Fazer requisições - o Envoy vai rotear apenas para instâncias saudáveis
for ($i=1; $i -le 5; $i++) { 
    curl http://localhost:10000/users | ConvertFrom-Json | Select-Object instance
}

# Reiniciar a instância
docker-compose start user-service-1
```

## 📊 Entendendo a Configuração do Envoy

### Estrutura do `envoy.yaml`

```yaml
admin:           # Interface administrativa
  address: 0.0.0.0:9901

static_resources:
  listeners:     # Onde o Envoy escuta requisições
    - name: main_listener
      address: 0.0.0.0:10000
      
  clusters:      # Grupos de backends
    - name: user_service_cluster
      endpoints:
        - user-service-1:8001
        - user-service-2:8002
```

### Conceitos Principais

#### **Listeners**
Definem onde o Envoy escuta por conexões (porta 10000).

#### **Routes**
Mapeiam requisições para clusters baseado em critérios:
- Path (`/users`, `/products`)
- Headers
- Query parameters

#### **Clusters**
Agrupamentos lógicos de endpoints (instâncias de serviços).

#### **Load Balancing Policy**
- `ROUND_ROBIN`: Distribui igualmente
- `LEAST_REQUEST`: Envia para instância menos ocupada
- `RANDOM`: Distribuição aleatória

#### **Health Checks**
Verificações periódicas para detectar instâncias não saudáveis.

## 📁 Estrutura do Projeto

```
envoy-demo/
├── docker-compose.yml          # Orquestração dos containers
├── services/
│   ├── Dockerfile              # Build dos serviços Go
│   ├── user-service/
│   │   ├── main.go            # API de usuários
│   │   └── go.mod
│   └── product-service/
│       ├── main.go            # API de produtos
│       └── go.mod
├── envoy/
│   └── envoy.yaml             # Configuração do Envoy
└── README.md
```

## 🔍 Logs e Debugging

### Ver logs de todos os serviços

```bash
docker-compose logs -f
```

### Ver logs apenas do Envoy

```bash
docker-compose logs -f envoy
```

### Ver logs de um serviço específico

```bash
docker-compose logs -f user-service-1
```

## 🎓 Próximos Passos

Depois de entender este exemplo básico, você pode:

1. **Adicionar autenticação**: Configurar JWT validation no Envoy
2. **Rate Limiting**: Limitar requisições por cliente
3. **TLS/HTTPS**: Configurar certificados SSL
4. **gRPC**: Adicionar serviços gRPC
5. **Observability**: Integrar com Prometheus e Grafana
6. **Service Mesh**: Usar Envoy como sidecar com Istio

## 📚 Recursos Adicionais

- [Documentação Oficial do Envoy](https://www.envoyproxy.io/docs)
- [Envoy Configuration Reference](https://www.envoyproxy.io/docs/envoy/latest/configuration/configuration)
- [Envoy Best Practices](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/intro/arch_overview)

## ⚠️ Troubleshooting

### Containers não iniciam
```bash
# Limpar containers e volumes
docker-compose down -v
docker-compose up --build
```

### Porta já em uso
```bash
# Verificar o que está usando a porta
netstat -ano | findstr :10000

# Parar o processo ou modificar a porta no docker-compose.yml
```

### Envoy não encontra os serviços
- Verifique que todos os containers estão na mesma rede
- Use `docker-compose ps` para ver o status
- Verifique os logs do Envoy para erros de DNS

## 📝 Licença

Este projeto é para fins educacionais e demonstração.

---

**Desenvolvido para demonstrar os recursos do Envoy Proxy** 🚀

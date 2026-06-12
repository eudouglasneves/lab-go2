# Distributed Weather Service with OpenTelemetry & Zipkin

Este projeto consiste em um sistema distribuído em Go composto por dois microsserviços (Serviço A e Serviço B) cooperando para consultar o clima de uma cidade baseado no CEP. O diferencial deste projeto é a implementação de Observabilidade utilizando OpenTelemetry (OTEL) e Zipkin para realizar o Distributed Tracing das requisições.

## Arquitetura do Sistema

```
                        +---------------------------------------+
                        |               Usuário                 |
                        +-------------------+-------------------+
                                            | POST /
                                            v
                        +-------------------+-------------------+
                        |             Serviço A                 |
                        +-------------------+-------------------+
                                            | GET /weather/{cep} (com trace context)
                                            v
                        +-------------------+-------------------+
                        |             Serviço B                 |
                        +---+-------------------------------+---+
                            |                               |
                            | manual span: fetch-cep        | manual span: fetch-weather
                            v                               v
                     +------+------+                 +------+------+
                     |   ViaCEP    |                 | WeatherAPI  |
                     +-------------+                 +-------------+
```

1. **Serviço A (Input)**: Recebe a requisição do usuário via `POST`, valida se o CEP possui formato correto (8 dígitos, string), inicia o trace principal e encaminha a requisição via HTTP para o Serviço B, propagando o contexto de tracing.
2. **Serviço B (Orquestração)**: Recebe o CEP, consulta a API do ViaCEP para obter a cidade e a API WeatherAPI para obter a temperatura atual. Em seguida, retorna a temperatura formatada em Celsius, Fahrenheit e Kelvin.
3. **OpenTelemetry Collector**: Recebe os dados de rastreamento (spans) de ambos os serviços via gRPC (porta 4317) e os exporta para o Zipkin.
4. **Zipkin**: Interface gráfica para visualização e análise de rastreamento distribuído (Distributed Tracing).

---

## Pré-requisitos

- Docker instalado.
- Opcional: Chave da [WeatherAPI](https://www.weatherapi.com/) para obter temperaturas reais. Caso não configurada, o Serviço B utilizará um mecanismo de **mock fallback** automático (retornando dados simulados consistentes), permitindo que você teste o fluxo de ponta a ponta e a propagação de traces sem precisar criar uma conta externa.

---

## Como Executar

### 1. Clonar e rodar o projeto com Docker Compose

Para rodar o projeto com dados **reais** da WeatherAPI, defina a variável de ambiente `WEATHER_API_KEY` antes de subir o compose:

**No Windows (PowerShell):**
```powershell
$env:WEATHER_API_KEY="sua_chave_aqui"
docker compose up --build
```

**No Linux/macOS:**
```bash
WEATHER_API_KEY="sua_chave_aqui" docker compose up --build
```

*Nota: Se você omitir a variável `WEATHER_API_KEY`, o sistema iniciará em modo de simulação (mock fallback).*

---

## Como Testar a API

### 1. Caso de Sucesso (CEP Válido)
```bash
curl -X POST http://localhost:8080/ \
     -H "Content-Type: application/json" \
     -d "{\"cep\":\"29902555\"}"
```

**Resposta HTTP 200 Esperada:**
```json
{
  "city": "Linhares",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

### 2. CEP Inválido (Formato Incorreto / Não String)
```bash
curl -X POST http://localhost:8080/ \
     -H "Content-Type: application/json" \
     -d "{\"cep\":\"2990\"}"
```
**Resposta HTTP 422 Esperada:**
```
invalid zipcode
```

### 3. CEP Válido, mas Não Encontrado
```bash
curl -X POST http://localhost:8080/ \
     -H "Content-Type: application/json" \
     -d "{\"cep\":\"99999999\"}"
```
**Resposta HTTP 404 Esperada:**
```
can not find zipcode
```

---

## Acessando o Zipkin para Visualizar os Traces

1. Abra o navegador e acesse a interface do Zipkin:
   `http://localhost:9411`
2. Clique no botão **"Run Query"** para buscar os traços gerados.
3. Você verá uma lista de traços correspondendo a requisição `POST /` que passa pelo `service-a` e depois pelo `service-b`.
4. Ao clicar em um traço, você verá a hierarquia completa de execução:
   - `POST /` (iniciado pelo `service-a`)
   - `GET /weather/{cep}` (iniciado pelo `service-b` ao ser chamado pelo `service-a`)
   - `fetch-cep` (Span manual dentro do `service-b` medindo a consulta à API ViaCEP)
   - `fetch-weather` (Span manual dentro do `service-b` medindo a consulta à API WeatherAPI)

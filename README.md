# Weather by CEP Service

Sistema em Go que recebe um CEP brasileiro e retorna as temperaturas atuais em Celsius, Fahrenheit e Kelvin.

### 🔗 **Acesso ao serviço em produção (Cloud Run)**

[https://weather-api-226429677194.us-central1.run.app/](https://weather-api-226429677194.us-central1.run.app/)

---

## Requisitos

* Go 1.21+
* Docker e Docker Compose
* Chave de API do WeatherAPI ([https://www.weatherapi.com/](https://www.weatherapi.com/))

## Configuração

1. Obtenha uma chave de API gratuita em [WeatherAPI](https://www.weatherapi.com/)

2. Copie o arquivo `env.example` para `.env`:

```bash
cp env.example .env
```

3. Configure sua chave de API do WeatherAPI no arquivo `.env`:

```
WEATHER_API_KEY=sua_chave_aqui
PORT=8080
```

## Executando com Docker

```bash
docker-compose up --build
```

Ou use o Makefile:

```bash
make docker-up
```

O serviço estará disponível em `http://localhost:8080`

## Executando localmente

```bash
go run cmd/api/main.go
```

Ou use o Makefile:

```bash
make run
```

## Testando

Executar todos os testes:

```bash
go test ./... -v
```

Ou use o Makefile:

```bash
make test
```

Para ver a cobertura de testes:

```bash
make test-coverage
```

## Comandos Makefile

Execute `make help` para ver todos os comandos disponíveis:

* `make build` - Compila a aplicação
* `make test` - Executa os testes
* `make test-coverage` - Executa os testes com relatório de cobertura
* `make run` - Executa a aplicação localmente
* `make docker-build` - Cria a imagem Docker
* `make docker-up` - Inicia os serviços com docker-compose
* `make docker-down` - Para os serviços
* `make clean` - Limpa os artefatos de build

## Uso

### 🔗 **URL em produção**

Você pode acessar a API hospedada no Cloud Run aqui:

```
https://weather-api-226429677194.us-central1.run.app/weather/{cep}
```

### Exemplos

#### Requisição de sucesso

```bash
curl https://weather-api-226429677194.us-central1.run.app/weather/01310100
```

Resposta (200 OK):

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

#### CEP inválido

```bash
curl https://weather-api-226429677194.us-central1.run.app/weather/123
```

Resposta (422 Unprocessable Entity):

```json
{
  "message": "invalid zipcode"
}
```

#### CEP não encontrado

```bash
curl https://weather-api-226429677194.us-central1.run.app/weather/99999999
```

Resposta (404 Not Found):

```json
{
  "message": "can not find zipcode"
}
```

## Arquitetura

O projeto segue os princípios de Clean Architecture, SOLID e DRY:

* `cmd/api`: Ponto de entrada da aplicação
* `internal/entity`: Entidades de domínio
* `internal/usecase`: Casos de uso (lógica de negócio)
* `internal/gateway`: Integrações com APIs externas (ViaCEP e WeatherAPI)
* `internal/controller`: Handlers HTTP
* `pkg/temperature`: Conversor de temperaturas
* `pkg/validator`: Validadores reutilizáveis

Para mais detalhes sobre a arquitetura, consulte [ARCHITECTURE.md](ARCHITECTURE.md).

Para documentação completa da API, consulte [API.md](API.md).

## Deploy no Google Cloud Run

### Pré-requisitos

1. Instalar o [Google Cloud SDK](https://cloud.google.com/sdk/docs/install)
2. Fazer login no Google Cloud:

```bash
gcloud auth login
```

3. Configurar o projeto:

```bash
gcloud config set project SEU_PROJECT_ID
```

4. Habilitar as APIs necessárias:

```bash
gcloud services enable cloudbuild.googleapis.com
gcloud services enable run.googleapis.com
```

### Deployment Manual

```bash
export PROJECT_ID=seu-project-id
export WEATHER_API_KEY=sua-chave-api

gcloud builds submit --config=cloudbuild.yaml --substitutions=_WEATHER_API_KEY="$WEATHER_API_KEY" --project="$PROJECT_ID"
```

Ou via script:

```bash
export PROJECT_ID=seu-project-id
export WEATHER_API_KEY=sua-chave-api
./deploy.sh
```

### Deployment Automático

O projeto está configurado com Cloud Build (`cloudbuild.yaml`) para CI/CD automático.

## Testes de Cobertura

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```


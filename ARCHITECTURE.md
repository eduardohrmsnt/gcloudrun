# Arquitetura do Sistema

## Visão Geral

Este projeto segue os princípios de **Clean Architecture**, **SOLID** e **DRY**, organizando o código em camadas bem definidas com responsabilidades claras.

## Estrutura de Diretórios

```
gcloudrun/
├── cmd/
│   └── api/
│       └── main.go              # Ponto de entrada da aplicação
├── internal/
│   ├── entity/                  # Entidades de domínio
│   │   ├── location.go
│   │   ├── weather.go
│   │   └── error.go
│   ├── usecase/                 # Casos de uso (regras de negócio)
│   │   ├── get_weather_by_cep.go
│   │   └── get_weather_by_cep_test.go
│   ├── gateway/                 # Interfaces e implementações de gateways
│   │   ├── interface.go
│   │   ├── viacep.go
│   │   └── weatherapi.go
│   └── controller/              # Handlers HTTP
│       ├── weather_controller.go
│       └── weather_controller_test.go
├── pkg/                         # Pacotes reutilizáveis
│   ├── temperature/
│   │   ├── converter.go
│   │   └── converter_test.go
│   └── validator/
│       ├── zipcode.go
│       └── zipcode_test.go
├── Dockerfile
├── docker-compose.yml
├── cloudbuild.yaml
└── deploy.sh
```

## Camadas da Arquitetura

### 1. Entities (Entidades de Domínio)

**Localização**: `internal/entity/`

Contém as entidades de negócio e erros de domínio. São independentes de qualquer framework ou tecnologia externa.

- `Location`: Representa uma localização obtida do CEP
- `Weather`: Representa as temperaturas em diferentes escalas
- Erros de domínio: `ErrInvalidZipcode`, `ErrZipcodeNotFound`

**Princípio**: Entities são o coração da aplicação e não devem depender de nada externo.

### 2. Use Cases (Casos de Uso)

**Localização**: `internal/usecase/`

Contém a lógica de negócio da aplicação. Orquestra o fluxo de dados entre gateways e entidades.

**Use Case Principal**: `GetWeatherByCEPUseCase`
- Valida o formato do CEP
- Busca a localização via gateway
- Busca o clima via gateway
- Retorna as temperaturas convertidas

**Princípio**: Use cases não conhecem detalhes de implementação, apenas interfaces.

### 3. Gateways (Adaptadores Externos)

**Localização**: `internal/gateway/`

Implementa as interfaces para comunicação com serviços externos.

**Interfaces**:
- `LocationGateway`: Interface para buscar localização
- `WeatherGateway`: Interface para buscar clima

**Implementações**:
- `ViaCEPGateway`: Implementa LocationGateway usando a API ViaCEP
- `WeatherAPIGateway`: Implementa WeatherGateway usando a WeatherAPI

**Princípio**: Dependency Inversion (SOLID) - camadas internas dependem de abstrações, não de implementações.

### 4. Controllers (Camada de Apresentação)

**Localização**: `internal/controller/`

Responsável por receber requisições HTTP, chamar os use cases e formatar as respostas.

**Controller Principal**: `WeatherController`
- Extrai parâmetros da requisição
- Chama o use case apropriado
- Trata erros e retorna respostas HTTP adequadas

**Princípio**: Single Responsibility - apenas adapta HTTP para a aplicação.

### 5. Main (Composição)

**Localização**: `cmd/api/main.go`

Ponto de entrada que:
- Carrega configurações
- Instancia todas as dependências
- Configura rotas HTTP
- Inicia o servidor

**Princípio**: Composition Root - todas as dependências são injetadas aqui.

## Princípios Aplicados

### Clean Architecture

```
┌─────────────────────────────────────────┐
│          Controllers (HTTP)              │
├─────────────────────────────────────────┤
│             Use Cases                    │
├─────────────────────────────────────────┤
│    Entities │ Gateways (Interfaces)     │
├─────────────────────────────────────────┤
│     External APIs (ViaCEP, Weather)     │
└─────────────────────────────────────────┘
```

**Regra de Dependência**: As camadas internas não conhecem as externas. As dependências apontam sempre para dentro.

### SOLID

#### Single Responsibility Principle (SRP)
Cada módulo tem uma única responsabilidade:
- `Entity`: Representa dados
- `UseCase`: Lógica de negócio
- `Gateway`: Comunicação externa
- `Controller`: Adaptação HTTP

#### Open/Closed Principle (OCP)
O sistema é aberto para extensão mas fechado para modificação. Por exemplo, podemos adicionar novos gateways sem modificar os use cases.

#### Liskov Substitution Principle (LSP)
As implementações de gateway podem ser substituídas sem quebrar o código, pois todas seguem as mesmas interfaces.

#### Interface Segregation Principle (ISP)
Interfaces pequenas e específicas (`LocationGateway`, `WeatherGateway`) em vez de uma interface grande.

#### Dependency Inversion Principle (DIP)
Use cases dependem de abstrações (interfaces) e não de implementações concretas.

### DRY (Don't Repeat Yourself)

- Conversões de temperatura centralizadas em `pkg/temperature`
- Validação de CEP reutilizável em `pkg/validator`
- Tratamento de erros padronizado nas entities
- Lógica de negócio não duplicada entre testes e código principal

## Fluxo de Dados

```
┌────────┐     ┌────────────┐     ┌─────────┐     ┌──────────┐     ┌────────┐
│ Client │────▶│ Controller │────▶│ UseCase │────▶│ Gateway  │────▶│  APIs  │
└────────┘     └────────────┘     └─────────┘     └──────────┘     └────────┘
                     │                  │                │
                     ▼                  ▼                ▼
                [HTTP Layer]      [Business]      [External]
```

### Exemplo de Requisição Bem-Sucedida

1. **Cliente** faz GET `/weather/01310100`
2. **Controller** extrai o CEP e chama `useCase.Execute("01310100")`
3. **UseCase** valida o CEP (8 dígitos)
4. **UseCase** chama `locationGateway.GetLocation("01310100")`
5. **ViaCEPGateway** faz HTTP GET para ViaCEP
6. **ViaCEPGateway** retorna `Location{City: "São Paulo"}`
7. **UseCase** chama `weatherGateway.GetWeather("São Paulo")`
8. **WeatherAPIGateway** faz HTTP GET para WeatherAPI
9. **WeatherAPIGateway** converte temperaturas e retorna `Weather`
10. **UseCase** retorna o `Weather` para o **Controller**
11. **Controller** serializa em JSON e retorna 200 OK

### Tratamento de Erros

```
CEP Inválido (formato)
    └─▶ UseCase detecta ─▶ ErrInvalidZipcode ─▶ Controller ─▶ 422

CEP Não Encontrado
    └─▶ Gateway detecta ─▶ ErrZipcodeNotFound ─▶ Controller ─▶ 404

Erro Interno
    └─▶ Gateway/UseCase ─▶ error genérico ─▶ Controller ─▶ 500
```

## Testabilidade

A arquitetura facilita testes em todos os níveis:

### Testes Unitários
- **Entities**: Testes de conversão de temperatura
- **UseCase**: Testes com mocks de gateways
- **Controller**: Testes de integração HTTP

### Mocks
Utilizamos `testify/mock` para criar mocks das interfaces:
- `MockLocationGateway`
- `MockWeatherGateway`

Isso permite testar use cases sem depender de APIs externas.

### Cobertura
Execute `make test-coverage` para ver a cobertura de testes.

## Extensibilidade

### Adicionar Novo Gateway

1. Criar interface em `internal/gateway/interface.go`
2. Implementar gateway em arquivo separado
3. Injetar no main.go
4. Use case não precisa mudar!

### Adicionar Nova API

1. Criar implementação alternativa do gateway existente
2. Configurar qual usar via variável de ambiente
3. Injetar no main.go

### Adicionar Novo Endpoint

1. Criar novo use case em `internal/usecase/`
2. Adicionar método no controller
3. Registrar rota no main.go

## Configuração e Deployment

### Variáveis de Ambiente

- `WEATHER_API_KEY`: Chave da WeatherAPI (obrigatória)
- `PORT`: Porta do servidor (padrão: 8080)

### Docker

O Dockerfile usa multi-stage build:
1. **Builder**: Compila o Go
2. **Runtime**: Imagem Alpine mínima

### Google Cloud Run

- Configurado via `cloudbuild.yaml`
- Deploy automático ou manual via `deploy.sh`
- Secrets gerenciados via substituições do Cloud Build

## Padrões de Código

### Sem Comentários
O código é auto-explicativo através de nomes descritivos.

### Nomenclatura
- Interfaces: sufixo `Gateway`
- Structs: PascalCase
- Métodos: PascalCase
- Variáveis: camelCase

### Tratamento de Erros
Sempre retornar erros de domínio quando possível, permitindo que camadas superiores tomem decisões apropriadas.

## Performance

### Otimizações
- Conexões HTTP reutilizáveis (http.Client padrão)
- Conversões de temperatura em tempo constante O(1)
- Validação de CEP com regex compilada

### Escalabilidade
- Stateless (pode escalar horizontalmente)
- Compatible com Cloud Run (escala automaticamente)
- Sem dependências de estado local


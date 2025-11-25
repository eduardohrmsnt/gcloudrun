# Guia de Testes

## Cobertura de Testes

O projeto possui 100% de cobertura nos módulos principais:

- ✅ `internal/controller`: 100%
- ✅ `internal/usecase`: 100%
- ✅ `pkg/temperature`: 100%
- ✅ `pkg/validator`: 100%

## Executando os Testes

### Todos os testes

```bash
go test ./... -v
```

Ou usando Makefile:

```bash
make test
```

### Com cobertura

```bash
go test ./... -v -cover
```

Ou:

```bash
make test-coverage
```

Isso gerará um arquivo `coverage.out` e abrirá um relatório HTML no navegador.

## Estrutura dos Testes

### Testes Unitários

#### Temperature Converter

**Arquivo**: `pkg/temperature/converter_test.go`

Testa as conversões de temperatura:
- Celsius para Fahrenheit
- Celsius para Kelvin
- Casos: zero, positivo, negativo, ponto de ebulição

```go
func TestCelsiusToFahrenheit(t *testing.T)
func TestCelsiusToKelvin(t *testing.T)
```

#### Validator

**Arquivo**: `pkg/validator/zipcode_test.go`

Testa a validação de CEP:
- CEP válido (8 dígitos)
- CEP com menos de 8 dígitos
- CEP com mais de 8 dígitos
- CEP com hífen
- CEP com letras
- CEP vazio

```go
func TestIsValidBrazilianZipcode(t *testing.T)
```

### Testes de Use Case

**Arquivo**: `internal/usecase/get_weather_by_cep_test.go`

Testa a lógica de negócio usando mocks:

#### Cenários Testados

1. **Sucesso**: CEP válido retorna temperaturas corretas
2. **CEP Inválido**: Diferentes formatos inválidos retornam `ErrInvalidZipcode`
3. **CEP Não Encontrado**: API retorna `ErrZipcodeNotFound`
4. **Erro na API de Clima**: Falha na WeatherAPI é propagada

#### Mocks Utilizados

```go
type MockLocationGateway struct {
    mock.Mock
}

type MockWeatherGateway struct {
    mock.Mock
}
```

Os mocks permitem testar sem dependências externas.

### Testes de Controller

**Arquivo**: `internal/controller/weather_controller_test.go`

Testa a camada HTTP usando `httptest`:

#### Cenários Testados

1. **200 OK**: Requisição bem-sucedida
   - Verifica status code
   - Verifica formato JSON da resposta
   - Verifica valores das temperaturas

2. **422 Unprocessable Entity**: CEP inválido
   - Verifica status code
   - Verifica mensagem de erro

3. **404 Not Found**: CEP não encontrado
   - Verifica status code
   - Verifica mensagem de erro

4. **500 Internal Server Error**: Erro genérico
   - Verifica status code
   - Verifica mensagem de erro

#### Setup de Router

```go
func setupRouter(controller *WeatherController) *chi.Mux
```

Cria um router isolado para testes.

## Estratégia de Testes

### Table-Driven Tests

Utilizamos table-driven tests para testar múltiplos cenários:

```go
tests := []struct {
    name     string
    celsius  float64
    expected float64
}{
    {"Zero Celsius", 0, 32},
    {"Positive Temperature", 25, 77},
    // ...
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        // test logic
    })
}
```

### Mocks com testify/mock

```go
locationGateway.On("GetLocation", "01001000").Return(location, nil)
weatherGateway.On("GetWeather", "São Paulo").Return(weather, nil)

// execute code

locationGateway.AssertExpectations(t)
weatherGateway.AssertExpectations(t)
```

### Testes HTTP com httptest

```go
req := httptest.NewRequest(http.MethodGet, "/weather/01001000", nil)
w := httptest.NewRecorder()

router.ServeHTTP(w, req)

assert.Equal(t, http.StatusOK, w.Code)
```

## Executando Testes Específicos

### Por pacote

```bash
go test ./internal/usecase/... -v
go test ./internal/controller/... -v
go test ./pkg/temperature/... -v
```

### Por função

```bash
go test ./internal/usecase/... -run TestGetWeatherByCEPUseCase_Execute_Success -v
```

### Com timeout

```bash
go test ./... -v -timeout 30s
```

## Testes de Integração

Para testar a integração completa (requer APIs funcionais):

```bash
export WEATHER_API_KEY=your_key
go run cmd/api/main.go
```

Em outro terminal:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/weather/01310100
```

## Testes de Carga

### Usando Apache Bench

```bash
ab -n 1000 -c 10 http://localhost:8080/weather/01310100
```

### Usando hey

```bash
hey -n 1000 -c 10 http://localhost:8080/weather/01310100
```

## CI/CD

Os testes são executados automaticamente no deploy para Google Cloud Run através do `cloudbuild.yaml`.

Para adicionar execução de testes no Cloud Build, adicione um step:

```yaml
steps:
  - name: 'golang:1.21'
    args: ['go', 'test', './...', '-v']
```

## Boas Práticas

### ✅ DO

- Teste todos os casos de sucesso e erro
- Use table-driven tests para múltiplos casos similares
- Use mocks para isolar dependências externas
- Teste os casos extremos (empty, nil, zero, etc)
- Mantenha testes rápidos (< 1s por teste)

### ❌ DON'T

- Não faça chamadas reais a APIs externas em testes unitários
- Não teste implementações internas, teste comportamentos
- Não crie dependências entre testes
- Não ignore erros nos testes
- Não use sleeps ou waits desnecessários

## Debug de Testes

### Verbose mode

```bash
go test ./... -v
```

### Com print statements

```go
t.Logf("Variable value: %v", variable)
```

### Executar teste específico com debug

```bash
go test -v -run TestSpecificTest ./path/to/package
```

## Métricas de Qualidade

### Cobertura Mínima

Mantemos 100% de cobertura nos seguintes pacotes:
- `internal/usecase`
- `internal/controller`
- `pkg/temperature`
- `pkg/validator`

### Verificar cobertura por arquivo

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

### Visualizar cobertura

```bash
go tool cover -html=coverage.out
```

## Troubleshooting

### Testes falhando

1. Verifique se todas as dependências estão instaladas:
   ```bash
   go mod download
   go mod tidy
   ```

2. Limpe o cache de testes:
   ```bash
   go clean -testcache
   ```

3. Verifique a versão do Go:
   ```bash
   go version  # deve ser 1.21+
   ```

### Mocks não funcionando

Certifique-se de chamar `AssertExpectations`:

```go
defer locationGateway.AssertExpectations(t)
defer weatherGateway.AssertExpectations(t)
```

### Testes lentos

Identifique testes lentos:

```bash
go test ./... -v | grep -E "PASS|FAIL" | grep -E "[0-9]+\.[0-9]+s"
```

## Conclusão

A suite de testes garante:
- ✅ Validação correta de CEPs
- ✅ Conversão precisa de temperaturas
- ✅ Tratamento adequado de erros
- ✅ Respostas HTTP corretas
- ✅ Integração entre camadas
- ✅ Isolamento de dependências externas


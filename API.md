# API Documentation

## Endpoints

### GET /weather/{cep}

Retorna as temperaturas atuais para a cidade correspondente ao CEP informado.

#### Parâmetros

- `cep` (string, required): CEP brasileiro com 8 dígitos numéricos

#### Respostas

##### 200 OK

Sucesso ao obter as temperaturas.

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

##### 422 Unprocessable Entity

CEP inválido (formato incorreto).

```json
{
  "message": "invalid zipcode"
}
```

Exemplos de CEPs inválidos:
- Menos de 8 dígitos: `0131010`
- Mais de 8 dígitos: `013101000`
- Com caracteres não numéricos: `01310-100`
- Com letras: `0131010a`

##### 404 Not Found

CEP não encontrado na base de dados.

```json
{
  "message": "can not find zipcode"
}
```

##### 500 Internal Server Error

Erro interno do servidor.

```json
{
  "message": "internal server error"
}
```

## Exemplos de Uso

### cURL

```bash
curl -X GET http://localhost:8080/weather/01310100
```

### HTTPie

```bash
http GET http://localhost:8080/weather/01310100
```

### JavaScript (Fetch)

```javascript
fetch('http://localhost:8080/weather/01310100')
  .then(response => response.json())
  .then(data => console.log(data));
```

### Python (requests)

```python
import requests

response = requests.get('http://localhost:8080/weather/01310100')
print(response.json())
```

## APIs Externas Utilizadas

### ViaCEP

Usado para consultar informações de localização a partir do CEP.

- URL: https://viacep.com.br/
- Endpoint: `https://viacep.com.br/ws/{cep}/json`
- Documentação: https://viacep.com.br/

### WeatherAPI

Usado para consultar as temperaturas atuais.

- URL: https://www.weatherapi.com/
- Endpoint: `https://api.weatherapi.com/v1/current.json`
- Documentação: https://www.weatherapi.com/docs/
- Requer chave de API (gratuita disponível)

## Conversões de Temperatura

### Celsius para Fahrenheit

```
F = C × 1.8 + 32
```

### Celsius para Kelvin

```
K = C + 273
```

Onde:
- F = Fahrenheit
- C = Celsius
- K = Kelvin


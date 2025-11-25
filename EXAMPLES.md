# Exemplos de Uso

Este documento contém exemplos práticos de como usar a API Weather by CEP.

## Pré-requisitos

Certifique-se de que a aplicação está rodando:

### Local
```bash
export WEATHER_API_KEY=sua_chave_aqui
make run
```

### Docker
```bash
make docker-up
```

## Exemplos de Requisições

### 1. Consulta Bem-Sucedida

**CEP: 01310100 (Av. Paulista, São Paulo)**

```bash
curl http://localhost:8080/weather/01310100
```

**Resposta (200 OK):**
```json
{
  "temp_C": 22.0,
  "temp_F": 71.6,
  "temp_K": 295.0
}
```

### 2. Outro CEP Válido

**CEP: 22640100 (Leblon, Rio de Janeiro)**

```bash
curl http://localhost:8080/weather/22640100
```

**Resposta (200 OK):**
```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

### 3. CEP Inválido - Formato Incorreto

**CEP com menos dígitos:**

```bash
curl http://localhost:8080/weather/0131010
```

**Resposta (422 Unprocessable Entity):**
```json
{
  "message": "invalid zipcode"
}
```

**CEP com mais dígitos:**

```bash
curl http://localhost:8080/weather/013101000
```

**Resposta (422 Unprocessable Entity):**
```json
{
  "message": "invalid zipcode"
}
```

**CEP com hífen:**

```bash
curl http://localhost:8080/weather/01310-100
```

**Resposta (422 Unprocessable Entity):**
```json
{
  "message": "invalid zipcode"
}
```

**CEP com letras:**

```bash
curl http://localhost:8080/weather/0131010a
```

**Resposta (422 Unprocessable Entity):**
```json
{
  "message": "invalid zipcode"
}
```

### 4. CEP Não Encontrado

**CEP inexistente:**

```bash
curl http://localhost:8080/weather/99999999
```

**Resposta (404 Not Found):**
```json
{
  "message": "can not find zipcode"
}
```

### 5. Health Check

```bash
curl http://localhost:8080/health
```

**Resposta (200 OK):**
```
OK
```

## Exemplos com Diferentes Ferramentas

### HTTPie

```bash
http GET http://localhost:8080/weather/01310100
```

**Saída formatada:**
```http
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 25 Nov 2025 20:00:00 GMT

{
    "temp_C": 22.0,
    "temp_F": 71.6,
    "temp_K": 295.0
}
```

### wget

```bash
wget -qO- http://localhost:8080/weather/01310100
```

### Postman

1. Crie uma nova requisição GET
2. URL: `http://localhost:8080/weather/01310100`
3. Clique em "Send"

### JavaScript (Fetch)

```javascript
fetch('http://localhost:8080/weather/01310100')
  .then(response => {
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
    return response.json();
  })
  .then(data => {
    console.log('Temperatura:', data.temp_C, '°C');
    console.log('Temperatura:', data.temp_F, '°F');
    console.log('Temperatura:', data.temp_K, 'K');
  })
  .catch(error => console.error('Erro:', error));
```

### JavaScript (Axios)

```javascript
const axios = require('axios');

axios.get('http://localhost:8080/weather/01310100')
  .then(response => {
    const { temp_C, temp_F, temp_K } = response.data;
    console.log(`${temp_C}°C = ${temp_F}°F = ${temp_K}K`);
  })
  .catch(error => {
    if (error.response) {
      console.error('Erro:', error.response.data.message);
    } else {
      console.error('Erro:', error.message);
    }
  });
```

### Python (requests)

```python
import requests

def get_weather(cep):
    try:
        response = requests.get(f'http://localhost:8080/weather/{cep}')
        response.raise_for_status()
        
        data = response.json()
        print(f"CEP: {cep}")
        print(f"Temperatura: {data['temp_C']}°C")
        print(f"Temperatura: {data['temp_F']}°F")
        print(f"Temperatura: {data['temp_K']}K")
        
    except requests.exceptions.HTTPError as e:
        error = response.json()
        print(f"Erro: {error['message']}")
    except Exception as e:
        print(f"Erro: {e}")

get_weather('01310100')
```

### Python (httpx - async)

```python
import httpx
import asyncio

async def get_weather(cep):
    async with httpx.AsyncClient() as client:
        try:
            response = await client.get(
                f'http://localhost:8080/weather/{cep}'
            )
            response.raise_for_status()
            
            data = response.json()
            return data
            
        except httpx.HTTPError as e:
            return {'error': str(e)}

async def main():
    result = await get_weather('01310100')
    print(result)

asyncio.run(main())
```

### Go

```go
package main

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

type WeatherResponse struct {
    TempC float64 `json:"temp_C"`
    TempF float64 `json:"temp_F"`
    TempK float64 `json:"temp_K"`
}

type ErrorResponse struct {
    Message string `json:"message"`
}

func getWeather(cep string) {
    resp, err := http.Get(fmt.Sprintf("http://localhost:8080/weather/%s", cep))
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)

    if resp.StatusCode == http.StatusOK {
        var weather WeatherResponse
        json.Unmarshal(body, &weather)
        fmt.Printf("Temperature: %.1f°C = %.1f°F = %.1fK\n", 
            weather.TempC, weather.TempF, weather.TempK)
    } else {
        var errResp ErrorResponse
        json.Unmarshal(body, &errResp)
        fmt.Println("Error:", errResp.Message)
    }
}

func main() {
    getWeather("01310100")
}
```

### Java (HttpClient)

```java
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import com.google.gson.Gson;

public class WeatherClient {
    
    static class WeatherResponse {
        double temp_C;
        double temp_F;
        double temp_K;
    }
    
    static class ErrorResponse {
        String message;
    }
    
    public static void main(String[] args) throws Exception {
        HttpClient client = HttpClient.newHttpClient();
        
        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("http://localhost:8080/weather/01310100"))
            .GET()
            .build();
        
        HttpResponse<String> response = client.send(
            request, 
            HttpResponse.BodyHandlers.ofString()
        );
        
        Gson gson = new Gson();
        
        if (response.statusCode() == 200) {
            WeatherResponse weather = gson.fromJson(
                response.body(), 
                WeatherResponse.class
            );
            System.out.printf("Temperature: %.1f°C = %.1f°F = %.1fK%n",
                weather.temp_C, weather.temp_F, weather.temp_K);
        } else {
            ErrorResponse error = gson.fromJson(
                response.body(), 
                ErrorResponse.class
            );
            System.out.println("Error: " + error.message);
        }
    }
}
```

### Ruby

```ruby
require 'net/http'
require 'json'

def get_weather(cep)
  uri = URI("http://localhost:8080/weather/#{cep}")
  response = Net::HTTP.get_response(uri)
  
  data = JSON.parse(response.body)
  
  if response.code == '200'
    puts "Temperature: #{data['temp_C']}°C"
    puts "Temperature: #{data['temp_F']}°F"
    puts "Temperature: #{data['temp_K']}K"
  else
    puts "Error: #{data['message']}"
  end
rescue => e
  puts "Error: #{e.message}"
end

get_weather('01310100')
```

### PHP

```php
<?php

function getWeather($cep) {
    $url = "http://localhost:8080/weather/{$cep}";
    $response = file_get_contents($url);
    
    if ($response === false) {
        echo "Error: Failed to fetch data\n";
        return;
    }
    
    $data = json_decode($response, true);
    
    if (isset($data['temp_C'])) {
        echo "Temperature: {$data['temp_C']}°C\n";
        echo "Temperature: {$data['temp_F']}°F\n";
        echo "Temperature: {$data['temp_K']}K\n";
    } else {
        echo "Error: {$data['message']}\n";
    }
}

getWeather('01310100');
?>
```

### Shell Script

```bash
#!/bin/bash

get_weather() {
    local cep=$1
    local response=$(curl -s http://localhost:8080/weather/$cep)
    local status=$?
    
    if [ $status -eq 0 ]; then
        echo $response | jq '.'
        
        local temp_c=$(echo $response | jq -r '.temp_C')
        if [ "$temp_c" != "null" ]; then
            echo "✓ Temperature: ${temp_c}°C"
        fi
    else
        echo "✗ Failed to fetch weather"
    fi
}

get_weather "01310100"
```

## Testes em Produção (Cloud Run)

Após o deploy no Cloud Run, obtenha a URL:

```bash
SERVICE_URL=$(gcloud run services describe weather-api \
  --platform managed \
  --region us-central1 \
  --format 'value(status.url)')

echo $SERVICE_URL
```

Teste a API em produção:

```bash
curl $SERVICE_URL/weather/01310100
```

## Testes de Carga

### Apache Bench

```bash
ab -n 1000 -c 10 http://localhost:8080/weather/01310100
```

Resultado esperado:
```
Requests per second:    XXX [#/sec] (mean)
Time per request:       XX.XXX [ms] (mean)
```

### hey

```bash
hey -n 1000 -c 10 http://localhost:8080/weather/01310100
```

### wrk

```bash
wrk -t4 -c100 -d30s http://localhost:8080/weather/01310100
```

## Monitoramento

### Verificar Logs

```bash
docker-compose logs -f api
```

Ou no Cloud Run:

```bash
gcloud run services logs read weather-api --limit 50
```

### Métricas

Acesse o Cloud Run Console para ver:
- Requests por segundo
- Latência (p50, p95, p99)
- Taxa de erro
- CPU e memória

## Troubleshooting

### Aplicação não responde

```bash
curl -I http://localhost:8080/health
```

Se retornar 200 OK, a aplicação está funcionando.

### Erro 500

Verifique os logs:
```bash
docker-compose logs api
```

### Timeout

Aumente o timeout se necessário (apenas para testes):
```bash
curl --max-time 60 http://localhost:8080/weather/01310100
```

## CEPs para Teste

Lista de CEPs válidos para teste:

| CEP | Cidade | UF |
|-----|--------|-----|
| 01310100 | São Paulo | SP |
| 20040020 | Rio de Janeiro | RJ |
| 30130100 | Belo Horizonte | MG |
| 40010000 | Salvador | BA |
| 80010000 | Curitiba | PR |
| 60010000 | Fortaleza | CE |
| 50010000 | Recife | PE |
| 70040902 | Brasília | DF |
| 90010000 | Porto Alegre | RS |
| 66010000 | Belém | PA |

## Integração com Frontend

### HTML + JavaScript Simples

```html
<!DOCTYPE html>
<html>
<head>
    <title>Consulta de Clima por CEP</title>
</head>
<body>
    <h1>Consulta de Clima</h1>
    
    <input type="text" id="cep" placeholder="Digite o CEP (8 dígitos)" />
    <button onclick="consultarClima()">Consultar</button>
    
    <div id="resultado"></div>
    
    <script>
        async function consultarClima() {
            const cep = document.getElementById('cep').value;
            const resultado = document.getElementById('resultado');
            
            try {
                const response = await fetch(`http://localhost:8080/weather/${cep}`);
                const data = await response.json();
                
                if (response.ok) {
                    resultado.innerHTML = `
                        <h2>Temperatura</h2>
                        <p>${data.temp_C}°C</p>
                        <p>${data.temp_F}°F</p>
                        <p>${data.temp_K}K</p>
                    `;
                } else {
                    resultado.innerHTML = `<p>Erro: ${data.message}</p>`;
                }
            } catch (error) {
                resultado.innerHTML = `<p>Erro: ${error.message}</p>`;
            }
        }
    </script>
</body>
</html>
```

## Conclusão

Este documento fornece exemplos práticos em diversas linguagens e ferramentas para integração com a API Weather by CEP.

Para mais informações:
- [README.md](README.md) - Documentação principal
- [API.md](API.md) - Especificação da API
- [TESTING.md](TESTING.md) - Guia de testes


# Guia de Deployment

## Visão Geral

Este guia cobre o deployment da aplicação no Google Cloud Run, incluindo configuração, deployment manual e automático.

## Pré-requisitos

### 1. Conta Google Cloud

- Crie uma conta em [cloud.google.com](https://cloud.google.com)
- Crie um novo projeto ou use um existente
- Ative o billing (o Cloud Run tem free tier generoso)

### 2. Google Cloud SDK

Instale o gcloud CLI:

**macOS** (via Homebrew):
```bash
brew install --cask google-cloud-sdk
```

**Linux**:
```bash
curl https://sdk.cloud.google.com | bash
exec -l $SHELL
```

**Windows**:
Baixe o instalador em [cloud.google.com/sdk/docs/install](https://cloud.google.com/sdk/docs/install)

### 3. Autenticação

```bash
gcloud auth login
```

### 4. Configurar Projeto

```bash
gcloud config set project SEU_PROJECT_ID
```

Liste seus projetos:
```bash
gcloud projects list
```

### 5. Habilitar APIs

```bash
gcloud services enable cloudbuild.googleapis.com
gcloud services enable run.googleapis.com
gcloud services enable containerregistry.googleapis.com
```

### 6. WeatherAPI Key

Obtenha uma chave gratuita em [weatherapi.com](https://www.weatherapi.com/):
1. Crie uma conta
2. Acesse o dashboard
3. Copie sua API key

## Deployment Manual

### Opção 1: Via Cloud Build

1. Configure as variáveis de ambiente:

```bash
export PROJECT_ID=seu-project-id
export WEATHER_API_KEY=sua-weather-api-key
```

2. Execute o deployment:

```bash
gcloud builds submit \
  --config=cloudbuild.yaml \
  --substitutions=_WEATHER_API_KEY="$WEATHER_API_KEY" \
  --project="$PROJECT_ID"
```

### Opção 2: Via Script

Use o script fornecido:

```bash
export PROJECT_ID=seu-project-id
export WEATHER_API_KEY=sua-weather-api-key
chmod +x deploy.sh
./deploy.sh
```

### Opção 3: Deployment Direto

1. Build da imagem:

```bash
gcloud builds submit --tag gcr.io/$PROJECT_ID/weather-api
```

2. Deploy no Cloud Run:

```bash
gcloud run deploy weather-api \
  --image gcr.io/$PROJECT_ID/weather-api \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars WEATHER_API_KEY=$WEATHER_API_KEY
```

## Configuração Avançada

### Escolher Região

Regiões disponíveis:
```bash
gcloud run regions list
```

Deploy em região específica:
```bash
--region southamerica-east1  # São Paulo
--region us-east1            # Carolina do Sul
--region europe-west1        # Bélgica
```

### Configurar Recursos

```bash
gcloud run deploy weather-api \
  --image gcr.io/$PROJECT_ID/weather-api \
  --platform managed \
  --region us-central1 \
  --memory 256Mi \
  --cpu 1 \
  --max-instances 10 \
  --min-instances 0 \
  --timeout 60s \
  --concurrency 80
```

### Variáveis de Ambiente

Via comando:
```bash
--set-env-vars WEATHER_API_KEY=abc123,PORT=8080
```

Via arquivo:
```bash
--env-vars-file .env.yaml
```

Arquivo `.env.yaml`:
```yaml
WEATHER_API_KEY: "your-key-here"
PORT: "8080"
```

### Secrets Manager (Recomendado)

Para produção, use o Secret Manager:

1. Criar secret:
```bash
echo -n "your-weather-api-key" | gcloud secrets create weather-api-key --data-file=-
```

2. Deploy com secret:
```bash
gcloud run deploy weather-api \
  --image gcr.io/$PROJECT_ID/weather-api \
  --platform managed \
  --region us-central1 \
  --update-secrets WEATHER_API_KEY=weather-api-key:latest
```

## Verificação do Deployment

### 1. Obter URL do Serviço

```bash
gcloud run services describe weather-api \
  --platform managed \
  --region us-central1 \
  --format 'value(status.url)'
```

### 2. Testar Health Check

```bash
SERVICE_URL=$(gcloud run services describe weather-api --platform managed --region us-central1 --format 'value(status.url)')
curl $SERVICE_URL/health
```

### 3. Testar Endpoint Principal

```bash
curl $SERVICE_URL/weather/01310100
```

### 4. Ver Logs

```bash
gcloud run services logs read weather-api \
  --platform managed \
  --region us-central1 \
  --limit 50
```

Ou em tempo real:
```bash
gcloud run services logs tail weather-api \
  --platform managed \
  --region us-central1
```

## Monitoramento

### Cloud Console

Acesse: [console.cloud.google.com/run](https://console.cloud.google.com/run)

Métricas disponíveis:
- Requests por segundo
- Latência (p50, p95, p99)
- Taxa de erro
- CPU e memória
- Instâncias ativas

### Cloud Monitoring

Configure alertas:

1. Acesse Cloud Monitoring
2. Crie uma política de alerta
3. Configure condições (ex: taxa de erro > 5%)
4. Configure notificações (email, SMS, webhook)

### Cloud Trace

Ver trace de requisições:
```bash
gcloud services enable cloudtrace.googleapis.com
```

### Cloud Logging

Filtrar logs:
```bash
gcloud logging read "resource.type=cloud_run_revision AND resource.labels.service_name=weather-api" --limit 10
```

## Troubleshooting

### Deployment Falha

1. Verificar logs do build:
```bash
gcloud builds log $(gcloud builds list --limit 1 --format="value(id)")
```

2. Verificar permissões:
```bash
gcloud projects get-iam-policy $PROJECT_ID
```

3. Verificar cotas:
```bash
gcloud compute project-info describe --project=$PROJECT_ID
```

### Serviço Não Responde

1. Verificar se está rodando:
```bash
gcloud run services list
```

2. Verificar revisões:
```bash
gcloud run revisions list --service weather-api
```

3. Ver logs de erro:
```bash
gcloud run services logs read weather-api --limit=50
```

### Erro 500

1. Verificar variável de ambiente:
```bash
gcloud run services describe weather-api --format="value(spec.template.spec.containers[0].env)"
```

2. Verificar WeatherAPI key está válida:
```bash
curl "https://api.weatherapi.com/v1/current.json?key=YOUR_KEY&q=London"
```

### Timeout

Aumentar timeout:
```bash
gcloud run services update weather-api --timeout 300s
```

## CI/CD com GitHub Actions

Exemplo de workflow (`.github/workflows/deploy.yml`):

```yaml
name: Deploy to Cloud Run

on:
  push:
    branches:
      - main

env:
  PROJECT_ID: ${{ secrets.GCP_PROJECT_ID }}
  SERVICE_NAME: weather-api
  REGION: us-central1

jobs:
  deploy:
    runs-on: ubuntu-latest
    
    steps:
    - name: Checkout
      uses: actions/checkout@v3
    
    - name: Setup Cloud SDK
      uses: google-github-actions/setup-gcloud@v1
      with:
        service_account_key: ${{ secrets.GCP_SA_KEY }}
        project_id: ${{ secrets.GCP_PROJECT_ID }}
    
    - name: Configure Docker
      run: gcloud auth configure-docker
    
    - name: Build
      run: docker build -t gcr.io/$PROJECT_ID/$SERVICE_NAME:$GITHUB_SHA .
    
    - name: Push
      run: docker push gcr.io/$PROJECT_ID/$SERVICE_NAME:$GITHUB_SHA
    
    - name: Deploy
      run: |
        gcloud run deploy $SERVICE_NAME \
          --image gcr.io/$PROJECT_ID/$SERVICE_NAME:$GITHUB_SHA \
          --platform managed \
          --region $REGION \
          --allow-unauthenticated \
          --set-env-vars WEATHER_API_KEY=${{ secrets.WEATHER_API_KEY }}
```

## Rollback

### Para Revisão Anterior

```bash
gcloud run services update-traffic weather-api \
  --to-revisions PREVIOUS_REVISION=100
```

Listar revisões:
```bash
gcloud run revisions list --service weather-api
```

### Rollback Automático

Configure health checks para rollback automático em caso de falha.

## Custos

### Free Tier (sempre gratuito)

- 2 milhões de requisições por mês
- 360,000 GB-segundos de memória
- 180,000 vCPU-segundos de tempo de computação

### Estimativa de Custos

Para 10 milhões de requisições/mês:
- ~$12-15 USD/mês

Use a calculadora: [cloud.google.com/products/calculator](https://cloud.google.com/products/calculator)

### Otimizar Custos

1. Configure `--min-instances=0` (cold start ok)
2. Use `--memory 256Mi` (suficiente para esta API)
3. Configure `--concurrency 80` (máximo por instância)
4. Configure `--timeout 60s` (limita tempo de execução)

## Segurança

### Autenticação

Para requerer autenticação:

```bash
gcloud run services remove-iam-policy-binding weather-api \
  --member="allUsers" \
  --role="roles/run.invoker"
```

### HTTPS

Cloud Run fornece HTTPS automaticamente.

### Custom Domain

1. Verificar domínio:
```bash
gcloud domains verify DOMAIN
```

2. Mapear domínio:
```bash
gcloud run domain-mappings create --service weather-api --domain api.seudominio.com
```

### Rate Limiting

Configure via Cloud Armor ou API Gateway.

## Backup e Disaster Recovery

### Backup de Configuração

```bash
gcloud run services describe weather-api --format yaml > backup.yaml
```

### Restaurar de Backup

```bash
gcloud run services replace backup.yaml
```

### Multi-Region

Deploy em múltiplas regiões para alta disponibilidade:

```bash
for region in us-central1 europe-west1 asia-east1; do
  gcloud run deploy weather-api \
    --image gcr.io/$PROJECT_ID/weather-api \
    --platform managed \
    --region $region
done
```

## Conclusão

Com este guia você pode:
- ✅ Fazer deploy manual no Cloud Run
- ✅ Configurar CI/CD automático
- ✅ Monitorar e debugar a aplicação
- ✅ Otimizar custos e performance
- ✅ Implementar práticas de segurança
- ✅ Fazer rollback quando necessário

Para mais informações:
- [Documentação Cloud Run](https://cloud.google.com/run/docs)
- [Best Practices](https://cloud.google.com/run/docs/best-practices)
- [Pricing](https://cloud.google.com/run/pricing)


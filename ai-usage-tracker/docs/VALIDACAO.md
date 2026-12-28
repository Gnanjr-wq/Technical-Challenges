# Validação local do AI Usage Tracker

Em 28/12/2026, um clone do commit `f3aa73e` iniciou os três serviços com `docker compose up`. O teste usou um projeto Compose separado no mesmo computador, com possibilidade de reutilizar o cache do Docker.

## Reproduzir a carga

Na pasta `ai-usage-tracker`, com as portas 4200, 8080 e 4566 livres, execute `docker compose up`. Deixe o terminal aberto. Em outro PowerShell, na mesma pasta, confira os serviços e a contagem inicial.

```powershell
docker compose ps
Invoke-RestMethod http://localhost:8080/health
docker compose exec -T localstack awslocal dynamodb scan --table-name ai_usage_events --select COUNT --consistent-read
```

O teste começou com a tabela criada automaticamente e zero registros. O frontend respondeu HTTP 200. Para repetir os totais abaixo, use uma base vazia. No Git Bash, execute `bash scripts/seed.sh`. No Windows com Git instalado no caminho padrão, também é possível chamar o Bash pelo PowerShell.

```powershell
& "C:\Program Files\Git\bin\bash.exe" "./scripts/seed.sh"
if ($LASTEXITCODE -ne 0) { throw "Falha na carga" }
docker compose exec -T localstack awslocal dynamodb scan --table-name ai_usage_events --select COUNT --consistent-read
Invoke-RestMethod http://localhost:4200/api/developers | ConvertTo-Json
```

Foram aceitos 18 eventos (HTTP 201) e rejeitados três (HTTP 400). A tabela terminou com 18 registros. O proxy retornou os três IDs esperados.

## Reconciliação por desenvolvedor e mês UTC

Os custos e as contagens foram comparados entre o arquivo `scripts/seed-valid.jsonl`, o DynamoDB e o resumo da API via Nginx. A contagem dos detalhes mensais também coincidiu. A comparação é agregada.

| Desenvolvedor | Mês | Eventos | Origem (USD) | Banco (USD) | API (USD) |
|---|---|---:|---:|---:|---:|
| dev-123 | 2026-11 | 3 | 0,69 | 0,69 | 0,69 |
| dev-123 | 2026-12 | 3 | 1,59 | 1,59 | 1,59 |
| dev-456 | 2026-11 | 3 | 2,49 | 2,49 | 2,49 |
| dev-456 | 2026-12 | 3 | 3,39 | 3,39 | 3,39 |
| dev-789 | 2026-11 | 3 | 4,29 | 4,29 | 4,29 |
| dev-789 | 2026-12 | 3 | 5,19 | 5,19 | 5,19 |
| **Total** | | **18** | **17,64** | **17,64** | **17,64** |

Para conferir um grupo e a ordem do histórico, execute:

```powershell
Invoke-RestMethod 'http://localhost:4200/api/developers/dev-123/summary?month=2026-12&include=events' | ConvertTo-Json -Depth 8
Invoke-RestMethod 'http://localhost:4200/api/developers/dev-123/events?limit=2' | ConvertTo-Json -Depth 8
```

## Falha e recuperação

1. Abra [o painel](http://localhost:4200) e consulte `dev-123` em dezembro de 2026.
2. No segundo terminal, execute `docker compose stop api`. Mantenha o LocalStack e o frontend ativos.
3. Atualize a lista e consulte o ID manualmente. A interface exibiu “Lista indisponível” e “Erro na consulta”.
4. Execute `docker compose up -d --no-deps --wait api`. Confira o endpoint de saúde e repita a contagem da tabela.
5. Atualize a lista e consulte o mesmo período. A API voltou a responder com status `ok`. A tabela manteve 18 registros e a tela exibiu três eventos, US$ 1,59 e última atividade em 10/12/2026 às 10h30 UTC.

Em outro teste, após a parada também do LocalStack, a tabela voltou vazia. A configuração local não garante retenção entre execuções.

## Testes e limites das evidências

- Backend — oito testes passaram, incluindo validação acumulada, precisão decimal, ordenação e respostas HTTP.
- Frontend — três testes passaram, incluindo troca de desenvolvedor, alternância do histórico e mês sem consumo.
- Para repetir os testes durante a compilação, execute `docker compose build --no-cache api` e depois `docker compose build --no-cache frontend`. Esses comandos adicionais são opcionais.
- Um ID inexistente retornou 404 nas duas consultas e a interface exibiu “Nenhum evento encontrado”. Para um ID existente em mês vazio, a API retornou 200, totais zerados e última atividade nula.
- A consulta de `dev-123` em outubro de 2026 apresentou custo e quantidade de eventos zerados, última atividade ausente e seis eventos recentes de outros períodos.
- A simulação de rede 3G no Chrome DevTools confirmou respostas HTTP 200 nas consultas de resumo e histórico. A verificação visual do indicador durante o carregamento permanece pendente.
- A indisponibilidade temporária da API foi tratada pela interface, com recuperação da consulta após o restabelecimento do serviço.
- Na revisão das dependências, a auditoria do npm sem dependências de desenvolvimento reportou zero ocorrências. A auditoria completa reportou 13 moderadas e cinco altas. Os resultados podem variar à medida que novos avisos são publicados.

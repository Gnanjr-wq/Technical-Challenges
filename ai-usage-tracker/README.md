# AI Usage Tracker

Aplicação desenvolvida como exercício prático de Engenharia de Software para registrar, armazenar e consultar eventos de consumo de ferramentas de Inteligência Artificial por desenvolvedor.

O projeto explora a integração entre uma API REST em Go, uma aplicação Angular e um banco de dados NoSQL, utilizando serviços AWS simulados localmente com LocalStack.

**Versão:** 0.1.0

**Status:** Em desenvolvimento, com compilação e validação integrada pendentes.

## Arquitetura

```text
Cliente (curl / seed.sh / seed.ps1)
     | POST /events
     v
Go API :8080 -----> DynamoDB no LocalStack :4566
     ^                    |
     | GET /developers   | PK + SK, Query
     |
Angular :4200 (Nginx /api)
```

- Go 1.26, biblioteca net/http, AWS SDK Go v2 e shopspring/decimal.
- Angular 21 standalone e TypeScript.
- LocalStack 4.14.0, DynamoDB; Docker Compose.
- O backend cria automaticamente a tabela no startup. O frontend usa proxy /api para evitar CORS; no Docker o Nginx encaminha para http://api:8080/. O proxy de desenvolvimento aponta para localhost:8080.
- Todas as portas publicadas ficam limitadas a 127.0.0.1. Credenciais app-local fictícias, sem acesso à AWS real.

## Rodar

Requisitos: Docker com plugin Compose, conexão para baixar imagens/dependências no primeiro build. O repositório não exige conta AWS.
Na raiz do projeto ai-usage-tracker:

```sh
docker compose up
```

Aguarde os serviços. Para reconstruir: `docker compose up --build`. Frontend: http://localhost:4200. API: http://localhost:8080. LocalStack: http://localhost:4566.

Popular a aplicação:

```sh
bash scripts/seed.sh
```

No Windows (PowerShell): `powershell -NoProfile -File .\scripts\seed.ps1`.
O seed envia 18 eventos válidos com três desenvolvedores, três ferramentas e novembro/dezembro de 2026; também envia três inválidos. Na tela, pesquise dev-123 e 2026-12 (3 eventos; USD 1,59). Os IDs e timestamps do seed são fixos para tornar a demonstração repetível.

Consulte [docs/VALIDACAO.md](docs/VALIDACAO.md) para passos, resultados esperados e checklist; os resultados esperados não são evidências de testes já realizados.

## Contrato HTTP

| Método | Endpoint | Resultado |
|---|---|---|
| POST | /events | 201 Created; 400 com todos os erros dos campos |
| GET | /developers/{developer_id}/events?limit=20 | 200, ordenação decrescente, limite padrão 20 (1–100); 404 sem dados |
| GET | /developers/{developer_id}/summary?month=2026-12 | 200, resumo mensal; mês atual UTC se omitido; 404 sem desenvolvedor |
| GET | /health | 200 ao acessar a tabela ativa; 503 se indisponível |

Exemplo de POST:

```json
{
  "event_id": "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
  "developer_id": "dev-123",
  "tool": "devin",
  "quantity": 12.5,
  "cost_usd": 28.13,
  "timestamp": "2026-12-15T10:30:00Z"
}
```

Em PowerShell:
```powershell
$event = @{event_id=[guid]::NewGuid().ToString(); developer_id="dev-123"; tool="devin"; quantity=12.5; cost_usd=28.13; timestamp=(Get-Date).ToUniversalTime().ToString("o")} | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri http://localhost:8080/events -ContentType "application/json" -Body $event
Invoke-RestMethod 'http://localhost:8080/developers/dev-123/summary?month=2026-12'
Invoke-RestMethod 'http://localhost:8080/developers/dev-123/events?limit=20'
```

Valores de resposta são números JSON. Se o mês não tiver eventos mas o desenvolvedor existir, retorna resumo zerado (última atividade nula); se ele nunca tiver registrado eventos, retorna 404. Argumentos inválidos retornam 400. Erro de armazenamento retorna 503 e gera log.

## Escolhas técnicas

**DynamoDB:** a partition key `developer_id` agrupa os eventos por desenvolvedor. A sort key `event_key` combina timestamp UTC em formato fixo de nanossegundos e UUID, por exemplo `2026-12-15T10:30:00.000000000Z#8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c`. O formato fixo garante ordenação lexicográfica temporal e o UUID diferencia dois eventos com mesmo timestamp. A listagem usa Query com a partition key, ordem decrescente e limite. O resumo usa Query com a mesma partition key e prefixo do mês na sort key; percorre todas as páginas internas. Não é preciso Scan da tabela inteira. Todas as consultas usam leitura consistente para facilitar uma demonstração após POST. O mês e a última atividade são definidos em UTC.

O identificador do desenvolvedor é aparado; UUID é canônico e normalizado em minúsculas; tool aceita somente os três valores válidos; números são validados separadamente, inclusive tipos e limites de representação do DynamoDB. A API retorna todos os erros de campo num objeto JSON válido. JSON estruturalmente inválido retorna erro de corpo. O timestamp deve ter fuso horário e não estar no futuro.

**Cálculo de custo:** decimais exatos no backend (não float64), inclusive subcentavos. Quantidades são agrupadas por unidade/ferramenta; não somamos ACUs, requisições e tokens entre si. O frontend trabalha com números JavaScript e formatação visual; a fonte de verdade é o resumo da API. Não modela valores monetários extremos no navegador.

**Separação:** handler trata HTTP; domain contém validação e regras puras; repository acessa DynamoDB; cmd/api conecta tudo. Angular separa service, interfaces e componente.

**Infra:** versão Community anterior do LocalStack fixada para tentativa de execução local sem token. Desde março de 2026 as versões atuais requerem autenticação LocalStack; a tag antiga é uma concessão de compatibilidade para este exercício local e precisa ser testada. Não é uma recomendação para produção. [Comunicado oficial](https://blog.localstack.cloud/localstack-single-image-next-steps/). Sem autenticação, autorização ou implantação em produção: aplicação estritamente local, com dados sintéticos. Dados podem ser perdidos ao recriar o container LocalStack; repetir seed. 
Configuração por variáveis de ambiente do serviço API: `DYNAMODB_ENDPOINT`, `DYNAMODB_TABLE`, `AWS_REGION`, `PORT`.

## Testes

Backend: testes da validação acumulada, data UTC, precisão decimal, chave temporal, resumo e status HTTP com repositório fake.

Frontend: testes de service com HttpTestingController, verificando URL, parâmetros e resposta.

Os Dockerfiles executam os testes e builds. Para gerar lockfiles e executar os testes no notebook, siga [docs/VALIDACAO.md](docs/VALIDACAO.md).

**Status de validação:** O ambiente Docker e a configuração do Compose foram verificados. A compilação, os testes automatizados e a integração entre os serviços permanecem pendentes.

## Limitações e próximos passos

- Não há deduplicação global por event_id: envio do mesmo developer/timestamp/UUID sobrescreve a mesma chave; UUID repetido com timestamp ou developer diferente seria outro item. Uma implementação futura usaria gravação transacional de uma chave de idempotência independente e responderia 409.
- Sem paginação explícita no frontend; a API limita listagem a 100, e percorre todas as páginas para resumo.
- Não há CI nem OpenAPI e teste real de integração automatizado ainda. Logs JSON e encerramento controlado foram implementados, mas precisam de teste local.
- Lockfiles (go.sum e package-lock.json) precisam ser gerados no primeiro ambiente que tenha dependências disponíveis.
- Interface inicial utilizável após build; design pode ser refinado a partir de protótipo Lovable.
- Validar a compatibilidade entre LocalStack, AWS SDK e Angular, incluindo os testes de integração.

## Inteligência Artificial no desenvolvimento

O desenvolvimento deste projeto contou com o auxílio do ChatGPT
(OpenAI) nas seguintes atividades:

- Interpretação e organização dos requisitos.
- Proposição da arquitetura da solução.
- Geração da estrutura inicial do backend em Go.
- Geração da estrutura inicial do frontend em Angular.
- Modelagem de dados e regras de negócio.
- Elaboração de testes automatizados.
- Configuração inicial do Docker Compose.
- Criação de dados sintéticos para testes.
- Elaboração e revisão da documentação técnica.

O processo de aprendizado contempla a revisão do código gerado,
a compreensão das decisões de arquitetura, a execução dos testes
e a identificação de oportunidades de melhoria.

As validações realizadas e os ajustes implementados serão
documentados ao longo da evolução do projeto.

A aplicação utiliza dados sintéticos e não depende de chamadas
a serviços de inteligência artificial para seu funcionamento.

## Referências
- [Go](https://go.dev/doc/)
- [Angular 21: testes](https://v21.angular.dev/guide/testing)
- [Docker Compose](https://docs.docker.com/compose/)
- [DynamoDB Query](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Query.KeyConditionExpressions.html)
- [LocalStack: DynamoDB](https://docs.localstack.cloud/aws/services/dynamodb/)


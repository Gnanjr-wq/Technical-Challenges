# AI Usage Tracker

Aplicação desenvolvida como exercício prático de Engenharia de Software para registrar, armazenar e consultar eventos de consumo de ferramentas de Inteligência Artificial por desenvolvedor.

O projeto explora a integração entre uma API REST em Go, uma aplicação Angular e um banco de dados NoSQL, utilizando serviços AWS simulados localmente com LocalStack.

**Versão:** 0.1.0

**Validação local em 28/12/2026** · Os seis resumos mensais conferiram com os 18 registros do seed no DynamoDB. [Resultados e roteiro de reprodução](docs/VALIDACAO.md).

## Arquitetura

O script envia eventos à API na porta 8080. O Angular consulta o caminho `/api` pela porta 4200. O Nginx encaminha as consultas à API, que lê e grava no DynamoDB do LocalStack.

- Go 1.26, biblioteca net/http, AWS SDK Go v2 e shopspring/decimal.
- Angular 21 standalone e TypeScript.
- LocalStack 4.14.0, DynamoDB; Docker Compose.
- O backend cria automaticamente a tabela no startup. O frontend usa proxy /api para evitar CORS; no Docker o Nginx encaminha para http://api:8080/. O proxy de desenvolvimento aponta para localhost:8080.
- Todas as portas publicadas ficam limitadas a 127.0.0.1. Credenciais app-local fictícias, sem acesso à AWS real.

## Execução local

Use Docker com Compose e containers Linux. O primeiro build precisa de internet. A partir da raiz do repositório, execute em um terminal:

```sh
cd ai-usage-tracker
docker compose up
```

Mantenha o terminal aberto. Quando [a API](http://localhost:8080/health) responder com status `ok`, abra outro terminal na pasta `ai-usage-tracker` e execute uma das opções de carga.

- Bash ou Git Bash — `bash scripts/seed.sh`
- PowerShell — `powershell.exe -NoProfile -File .\scripts\seed.ps1`

Acesse [o painel](http://localhost:4200), clique em **Atualizar lista**, selecione `dev-123` e dezembro de 2026 e clique em **Consultar**. O resumo esperado contém três eventos e US$ 1,59. **Recentes** mostra até 20 eventos de todos os meses, mantendo o resumo do mês selecionado. Expanda **Detalhes** para conferir o identificador e o horário original.

A carga tem datas fixas de novembro e dezembro de 2026. O painel inicia no mês corrente em UTC. Escolha explicitamente o período da carga.

## Contrato HTTP

| Método | Endpoint | Resultado |
|---|---|---|
| POST | /events | 201 Created; 400 com todos os erros dos campos |
| GET | /developers/{developer_id}/events?limit=20 | 200, ordenação decrescente, limite padrão 20 (1–100); 404 sem dados |
| GET | /developers/{developer_id}/summary?month=2026-12 | 200, resumo mensal; mês atual UTC se omitido; 404 sem desenvolvedor |
| GET | `/developers` | 200 com IDs distintos em ordem alfabética |
| GET | `/developers/{developer_id}/summary?month=2026-12&include=events` | 200 com resumo e eventos do mês em `items` |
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

Para gravar um evento de teste separado dos dados do seed e consultar o mês em UTC, use o PowerShell. Execute após a reconciliação, pois a gravação altera a contagem total.
```powershell
$event = @{event_id=[guid]::NewGuid().ToString(); developer_id="dev-exemplo"; tool="devin"; quantity=12.5; cost_usd=28.13; timestamp=(Get-Date).ToUniversalTime().ToString("o")} | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri http://localhost:8080/events -ContentType "application/json" -Body $event
Invoke-RestMethod 'http://localhost:8080/developers/dev-exemplo/summary'
Invoke-RestMethod 'http://localhost:8080/developers/dev-exemplo/events?limit=20'
```

Valores de resposta são números JSON. Se o mês não tiver eventos mas o desenvolvedor existir, retorna resumo zerado (última atividade nula); se ele nunca tiver registrado eventos, retorna 404. Argumentos inválidos retornam 400. Erro de armazenamento retorna 503 e gera log.

## Escolhas técnicas

**DynamoDB:** a partition key `developer_id` agrupa os eventos por desenvolvedor. A sort key `event_key` combina timestamp UTC em formato fixo de nanossegundos e UUID, por exemplo `2026-12-15T10:30:00.000000000Z#8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c`. O formato fixo garante ordenação lexicográfica temporal e o UUID diferencia dois eventos com mesmo timestamp. A listagem usa Query com a partition key, ordem decrescente e limite. O resumo usa Query com a mesma partition key e prefixo do mês na sort key; percorre todas as páginas internas. Essas duas consultas dispensam a leitura da tabela inteira. A rota adicional `GET /developers` usa um `Scan` paginado, projeta `developer_id` e remove repetições. Para uma base maior, avaliaria manter um cadastro de desenvolvedores separado. Todas as consultas usam leitura consistente para facilitar uma demonstração após POST. O mês e a última atividade são definidos em UTC.

O identificador do desenvolvedor é aparado; UUID é canônico e normalizado em minúsculas; tool aceita somente os três valores válidos; números são validados separadamente, inclusive tipos e limites de representação do DynamoDB. A API retorna todos os erros de campo num objeto JSON válido. JSON estruturalmente inválido retorna erro de corpo. O timestamp deve ter fuso horário e não estar no futuro.

**Cálculo de custo:** decimais exatos no backend (não float64), inclusive subcentavos. Quantidades são agrupadas por unidade/ferramenta; não somamos ACUs, requisições e tokens entre si. O frontend trabalha com números JavaScript e formatação visual; a fonte de verdade é o resumo da API. Não modela valores monetários extremos no navegador.

**Separação:** handler trata HTTP; domain contém validação e regras puras; repository acessa DynamoDB; cmd/api conecta tudo. Angular separa service, interfaces e componente.

**Ambiente local.** O teste usou LocalStack Community 4.14.0 com dados sintéticos. A API cria a tabela ao iniciar. Após uma parada do LocalStack, a tabela voltou vazia. Reexecute o seed se necessário. A aplicação não implementa autenticação nem autorização.

Configuração por variáveis de ambiente do serviço API: `DYNAMODB_ENDPOINT`, `DYNAMODB_TABLE`, `AWS_REGION`, `PORT`.

## Testes e dependências

Os Dockerfiles executam os testes de Go e Angular antes de gerar as imagens finais. O backend verifica os módulos com `go mod verify` e usa `-mod=readonly`. O frontend usa npm 11.21.3 e `npm ci` com o lockfile versionado. Veja [como repetir os testes](docs/VALIDACAO.md).

## Limitações e próximos passos

- A mesma combinação de desenvolvedor, instante e UUID sobrescreve o item. Alterar o instante ou o desenvolvedor permite contar o mesmo UUID novamente. Uma chave de idempotência gravada em transação permitiria recusar duplicatas com HTTP 409.
- A interface não oferece paginação do histórico. Uma continuação por cursor permitiria buscar eventos anteriores.
- Gráficos de evolução mensal e distribuição de custos por ferramenta facilitariam a comparação entre períodos.
- A auditoria completa ainda apontou 18 ocorrências na validação local. Os detalhes estão no roteiro. A automação dos testes em CI permanece como melhoria futura.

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

Também usei o ChatGPT para investigar conflitos de dependências, revisar a seleção de desenvolvedores e preparar a reconciliação dos custos. Executei os testes localmente e comparei os resultados com os dados sintéticos.

A aplicação utiliza dados sintéticos e não depende de chamadas
a serviços de inteligência artificial para seu funcionamento.

## Referências
- [Go](https://go.dev/doc/)
- [Angular 21: testes](https://v21.angular.dev/guide/testing)
- [Docker Compose](https://docs.docker.com/compose/)
- [DynamoDB Query](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Query.KeyConditionExpressions.html)
- [LocalStack: DynamoDB](https://docs.localstack.cloud/aws/services/dynamodb/)


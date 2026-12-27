# Roteiro de validação local (pendente de execução)

## Antes do build
No terminal PowerShell do VS Code, na raiz do projeto:
```powershell
git --version
docker --version
docker compose version
docker compose config
```
Docker Desktop deve estar iniciado com containers Linux. A aplicação não exige conta AWS real. A tag LocalStack 4.14.0 foi escolhida para teste local sem autenticação (disponibilidade/funcionamento precisam ser confirmados). Não use `latest`: as imagens atuais exigem token LocalStack.

## Executar
```powershell
docker compose up --build -d
docker compose ps
docker compose logs --tail 80 api
Invoke-RestMethod http://localhost:8080/health
```
Esperado: localstack e api healthy; frontend running; health com status ok.

```powershell
pwsh -NoProfile -File .\scripts\seed.ps1
```
Se usa Windows PowerShell, execute `powershell -NoProfile -ExecutionPolicy RemoteSigned -File .\scripts\seed.ps1`. Se a execução de script estiver bloqueada e não quiser mudar políticas, use Git Bash: `bash scripts/seed.sh`.

18 POSTs válidos devem retornar 201 e três inválidos, 400. Abra http://localhost:4200, informe dev-123 e 2026-12 e pressione Consultar.

## Confirmação independente
| Developer | Mês UTC | Eventos | Custo USD |
|---|---|---:|---:|
| dev-123 | 2026-11 | 3 | 0.69 |
| dev-123 | 2026-12 | 3 | 1.59 |
| dev-456 | 2026-11 | 3 | 2.49 |
| dev-456 | 2026-12 | 3 | 3.39 |
| dev-789 | 2026-11 | 3 | 4.29 |
| dev-789 | 2026-12 | 3 | 5.19 |

```powershell
Invoke-RestMethod 'http://localhost:8080/developers/dev-123/summary?month=2026-12' | ConvertTo-Json -Depth 8
Invoke-RestMethod 'http://localhost:8080/developers/dev-123/events?limit=2' | ConvertTo-Json -Depth 8
```
Confirme: 3 ferramentas, 3 eventos no mês, USD 1.59 no resumo, e os dois últimos timestamps decrescentes.

## Testes de erro e estados
- Dev inexistente → 404; UI exibe estado sem dados.
- Dev existente com mês sem eventos → 200, resumo zerado e eventos recentes de todos os meses.
- `month=abc`, `limit=101`, `limit=0` → 400.
- POST inválido → 400 e todos os erros dos campos.
- Derrube somente LocalStack para testar saúde/erro da API, depois reexecute o ambiente.
- Reexecute o seed: IDs e timestamps idênticos devem sobrescrever as mesmas chaves, sem aumentar as contagens; isto não é deduplicação global por UUID.
- Validar logs, responsividade da interface, execução dos serviços e organização do código-fonte.
- Rode `docker compose down`; posteriormente `docker compose up --build` e repita a validação. Dados são de demonstração e devem ser semeados novamente.

## Testes e lockfiles
O Dockerfile do backend executa `go test ./...`; o do frontend executa `npm test` e `npm run build`. Para gerar os arquivos de lock no host antes do commit (Docker Desktop iniciado):
```powershell
$apiPath = (Resolve-Path .\api).Path
docker run --rm --mount "type=bind,source=$apiPath,target=/src" -w /src golang:1.26-bookworm go mod tidy
$frontendPath = (Resolve-Path .\frontend).Path
docker run --rm --mount "type=bind,source=$frontendPath,target=/app" -w /app node:22-bookworm-slim npm install --package-lock-only
```
Confirme `api/go.sum` e `frontend/package-lock.json`. Se preferir, com Go e Node instalados localmente, use `cd api; go mod tidy; go test ./...` e `cd ../frontend; npm install; npm test; npm run build`. Revisar os resultados antes do versionamento.

## Checklist final
- [ ] Build do Go e Angular sem erro
- [ ] Testes de backend e frontend passam
- [ ] Compose inicia três serviços automaticamente
- [ ] DynamoDB criou tabela e grava/lê eventos
- [ ] 18 válidos com HTTP 201, 3 inválidos com 400
- [ ] Resumo mensal, ordenação e limites corretos
- [ ] Interface Angular com estados de carga, erro e vazio
- [ ] README atualizado com evidências, limitações e uso real de IA
- [ ] Lockfiles versionados
- [ ] Repositório GitHub atualizado e documentação revisada
- [ ] Demonstração funcional da aplicação em ambiente local

Não marque como aprovado um teste que ainda não foi executado.


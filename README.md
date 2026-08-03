# Ranked Dating API

Fundação do backend para uma plataforma de relacionamento com perfis, fotos, preferências, swipes, matches, chat e reputação pós-match.

## Stack

- Go 1.26
- Gin 1.12
- PostgreSQL 17
- pgx v5
- sqlc
- Supabase Auth com validação local de JWT por JWKS
- golang-migrate
- Docker Compose para o banco local

## O que já está implementado

- Health checks de vida e prontidão
- Middleware de autenticação Supabase
- Cache de chaves JWKS com suporte a RSA e ECDSA
- Criação e atualização do perfil do usuário autenticado
- Validação de idade mínima de 18 anos na aplicação e no banco
- Registro e exclusão dos metadados das fotos
- Criação e atualização das preferências de descoberta
- Schema completo para interesses, swipes, matches, mensagens, avaliações, ranking, bloqueios e denúncias
- Cálculo bayesiano do ranking com categorias
- Respostas de erro padronizadas e identificador por requisição
- Graceful shutdown, timeouts HTTP e pool de conexões
- Testes unitários iniciais e pipeline de CI

## Arquitetura

```text
cmd/api
   └── composição e inicialização

internal/http
   ├── handlers: tradução HTTP ↔ domínio
   ├── middleware: autenticação e request ID
   └── response: contrato padronizado de erros

internal/domain
   ├── profile: regras de perfil e preferências
   └── ranking: cálculo da reputação

internal/repository/postgres
   └── adaptação entre domínio e queries

internal/database/sqlc
   └── código tipado de acesso ao PostgreSQL
```

O domínio não depende do Gin. Assim, as mesmas regras poderão ser usadas pelo site, pelo aplicativo React Native e por workers futuros.

## Fluxo de autenticação

1. O site cria a conta usando Supabase Auth.
2. O Supabase devolve um access token.
3. O site envia `Authorization: Bearer <token>` para esta API.
4. A API valida assinatura, emissor, audiência, expiração e `sub` usando o JWKS do projeto.
5. O `sub` do JWT se torna o `user_id` do perfil.

A API nunca aceita um `user_id` enviado pelo cliente para operações em `/v1/me`.

## Nome do módulo

O projeto usa `github.com/your-org/ranked-dating-api` como caminho provisório. Depois de criar o repositório, substitua pelo endereço real:

```bash
go mod edit -module github.com/SEU_USUARIO/ranked-dating-api
grep -RIl "github.com/your-org/ranked-dating-api" --include='*.go' . | xargs sed -i.bak 's#github.com/your-org/ranked-dating-api#github.com/SEU_USUARIO/ranked-dating-api#g'
find . -name '*.bak' -delete
```

## Executando localmente

### Requisitos

- Go 1.26
- Docker Desktop
- Um projeto Supabase configurado com chave de assinatura assimétrica

### 1. Configure o ambiente

```bash
cp .env.example .env
```

Preencha pelo menos:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/ranked_dating?sslmode=disable
SUPABASE_URL=https://SEU_PROJECT_REF.supabase.co
```

### 2. Suba o PostgreSQL

```bash
docker compose up -d
```

Na primeira criação do volume, a migration inicial será executada automaticamente.

### 3. Instale dependências e execute

```bash
go mod tidy
go run ./cmd/api
```

A API ficará disponível em `http://localhost:8080`.

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

## Ferramentas de desenvolvimento

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Comandos úteis:

```bash
make fmt
make vet
make test
make sqlc
make migrate-up
```

## Endpoints atuais

| Método | Rota | Função |
|---|---|---|
| GET | `/healthz` | Verifica se o processo está vivo |
| GET | `/readyz` | Verifica acesso ao banco |
| GET | `/v1/me/profile` | Retorna o perfil autenticado |
| PUT | `/v1/me/profile` | Cria ou atualiza o perfil |
| POST | `/v1/me/photos` | Registra uma foto já enviada ao Storage |
| DELETE | `/v1/me/photos/:photoID` | Exclui o registro da foto |
| GET | `/v1/me/preferences` | Retorna preferências |
| PUT | `/v1/me/preferences` | Cria ou atualiza preferências |

A especificação está em `docs/openapi.yaml`.

## Exemplo: criar perfil

```bash
curl -X PUT http://localhost:8080/v1/me/profile \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "display_name": "Pedro",
    "birth_date": "1996-05-29",
    "gender": "homem",
    "looking_for": ["mulher"],
    "bio": "Gosto de tecnologia, futebol e viagens.",
    "zodiac_sign": "Gêmeos",
    "occupation": "Profissional de TI",
    "education": "Sistemas de Informação",
    "free_time": "Futebol, academia e projetos pessoais",
    "city": "Rio de Janeiro"
  }'
```

## Fotos

O endpoint atual registra apenas `storage_path`. O arquivo deve ser enviado primeiro ao Supabase Storage. Não salve URL pública permanente no banco.

Fluxo recomendado para a próxima etapa:

1. API gera URL assinada para upload.
2. Cliente envia o arquivo diretamente ao Storage.
3. Cliente confirma o `storage_path` na API.
4. Worker de moderação avalia a imagem.
5. API gera URLs temporárias de leitura.

## Ranking

O cálculo já está em `internal/domain/ranking/calculator.go`.

```text
score = (n × média_do_usuário + peso_prévio × média_global)
        ÷ (n + peso_prévio)
```

Regras iniciais:

- A categoria permanece `new` antes de cinco avaliações válidas.
- Uma avaliação só será liberada após match e interação mínima.
- Cada pessoa poderá avaliar uma única vez por match.
- A nota exata não precisa ser pública; o produto pode mostrar apenas a categoria.
- Avaliações bloqueadas, fraudulentas ou retaliatórias não entram no cálculo.

Categorias iniciais: `new`, `bronze`, `silver`, `gold` e `diamond`.

## Próximas entregas

1. URLs assinadas para upload e leitura de fotos
2. Catálogo e seleção de interesses
3. Descoberta de perfis com paginação por cursor
4. Swipe transacional e criação idempotente de match
5. Chat em tempo real
6. Bloqueio, denúncia e painel de moderação
7. Elegibilidade para avaliação e atualização assíncrona do ranking
8. Frontend Next.js e, depois, aplicativo Expo/React Native

## Decisões de segurança

- Somente maiores de 18 anos
- Identidade extraída exclusivamente do JWT validado
- Sem confiança em sessão armazenada no cliente
- Chaves públicas do Supabase mantidas em cache e atualizadas automaticamente
- Banco com constraints contra autoavaliação, autoswipe e duplicidades
- Localização exata não deve ser exibida aos outros usuários
- Fotos devem ficar em bucket privado
- Service role e credenciais do banco nunca devem chegar ao frontend

# Accessra Tenant API

Esta é a API para gerenciamento Multi-tenant SaaS com capacidade de escalabilidade de servidores. O projeto foi desenvolvido em Go, utilizando os princípios de Clean Architecture e isolamento completo de banco de dados por inquilino.

## Tecnologias Utilizadas

- **Linguagem**: Go (1.25.0)
- **Framework Web**: Gin
- **Banco de Dados**: PostgreSQL
- **ORM**: GORM
- **Documentação da API**: Swagger (`swaggo/gin-swagger`)
- **Migrações de Banco**: Goose
- **Infraestrutura**: Docker, Docker Compose e Devcontainers
- **Hot Reload**: Air

## Princípios de Arquitetura e Regras de Negócio (Baseado no `rules.md`)

O sistema segue regras rígidas de segurança, LGPD e modularização para lidar de forma consistente com os clientes do modelo SaaS:

- **Clean Architecture:** O código foi estruturado com as camadas independentes `Domain` (entidades puras), `Application` (casos de uso), `Infrastructure` (persitência via GORM e configurações) e `Delivery` (HTTP e roteadores Gin).
- **Multi-Tenancy por Isolamento Físico:** Cada Tenant no sistema (*ins_, mun_, dep_*) possui seu próprio schema isolado no PostgreSQL. A injeção do schema atual é feita por middleware HTTP (`SET LOCAL search_path`) e o acesso ao db é lido do contexto pelas rotinas de infraestrutura.
- **Isolamento de Domínio e GORM:** Entidades de domínio ficam livres de anotações do framework (`json`, `gorm`). Apenas as structs injetadas na pasta `infrastructure/persistence` herdam do banco, passando pelo processo de conversão Entity<->Model no repositório.
- **Padrão de Resposta da API:** As rotas geram uma resposta HTTP única:
  ```json
  {
    "success": true,
    "data": { ... },
    "error": null
  }
  ```
- **Rotinas Inclusivas (REST / MCP):** A mesma lógica do Service (UseCases) atende tanto requisições Web tradicionais quanto processos do Model Context Protocol (MCP) para uso focado em Inteligência Artificial.
- **Deleção (Soft & Hard Delete):** Toda remoção de dado altera um indicativo booleano lógico (`deleted=true`). Hard Delete ocorre através de rota própria terminada em `/trash`, exigindo papéis robustos do sistema e validação de `audit_log`.
- **Proteção Sensível (LGPD):** Dados como CPF, CNPJ e RG nunca trafegam livres de mascaramento e toda infraestrutura de pesquisa os submete com o protocolo de Hash Irreversível (SHA-256 + SALT de ambiente).

## Como Executar o Projeto

Para rodar o projeto localmente, siga os passos abaixo.

### Opção 1: Devcontainer (Recomendado)
O projeto acompanha configurações de **Devcontainer**. Basta utilizar a extensão do VS Code _"Dev Containers: Reopen in Container"_ para subir o ambiente automatizado contendo Go, ferramentas (Air, Goose, Swag) e Docker embarcado.

### Opção 2: Docker Compose Padrão
Suba a infraestrutura e a API via linha de comando:
```bash
docker-compose up --build
```
> O serviço configurado usará o `air` para hot reload e o servidor escutará na porta `8080`.

*(Alternativa)* Para rodar a aplicação localmente sem Docker (necessita de um banco PostgreSQL rodando):
```bash
go mod tidy
go run cmd/migrate/main.go # Executa as migrações Goose (Se conectadas no Management)
go run cmd/api/main.go     # Inicia a API
```

## Variáveis de Ambiente

O sistema utiliza as seguintes variáveis (`.env` ou ambiente):

- `DB_HOST`: Host do banco de dados (ex: `localhost`, `postgres`)
- `DB_USER`: Usuário do banco
- `DB_PORT`: Porta do banco
- `DB_PASSWORD`: Senha do banco
- `DB_MANAGEMENT_NAME`: Nome do banco centralizador (ex: `accessra_management`)
- `DB_TENANTS_NAME`: Nome do banco principal para inquilinos
- `JWT_SECRET`: Chave secreta para assinatura dos tokens JWT

## Documentação Interativa (Swagger)

A aplicação gera um portal web em padrão OpenAPI 2.0 (Swagger):
```
http://localhost:8080/swagger/index.html
```

## Funcionalidades e Endpoints da API

A maior parte dos endpoints requer as devidas permissões repassadas através do contexto multi-tenant atido dentro do JSON Web Token injetado no cabeçalho `Authorization: Bearer <TOKEN>`.
A raiz base das transações é aglutinada através das diretrizes de `/sistema/api/`.

### Regras / Cargos (Role) - *Refatorado para Clean Architecture*
Rotas que gerenciam a modelagem de cargos e escopos hierárquicos:
- `GET /sistema/api/roles`: Retorna todas as roles criadas.
- `POST /sistema/api/roles`: Registra uma nova hierarchy role.

### Contatos (Contact)
Rotas de gerência e cadastro de indivíduos vinculados ao tenant.
- `GET /sistema/api/contacts` / `POST /sistema/api/contacts`
- `GET`, `PUT`, `DELETE /sistema/api/contacts/{id}`
- `DELETE /sistema/api/contacts/trash/{id}`: *Hard delete LGPD-first.*

### Mensagens (Message)
Gestão de contatos internos e recebimento de informações assíncronas do provedor.
- `GET /sistema/api/messages` / `POST /sistema/api/messages`
- `GET`, `PUT`, `DELETE /sistema/api/messages/{id}`

### Recursos Web (Resource)
Regras transacionais de liberação/visualização de módulos front-end.
- `GET /sistema/api/resources` / `POST /sistema/api/resources`
- `GET`, `PUT`, `DELETE /sistema/api/resources/{id}`

### Matriz de Privilégios (Privilege)
Tabela transacional que conecta Cargos (*Roles*) a Recursos (*Resources*).
- `GET`, `POST /sistema/api/user-privilege-matrix`
- `GET`, `PUT`, `DELETE /sistema/api/user-privilege-matrix/{roleId}/{resourceId}`

### Servidores e Clientes Locais (Server / Tenant)
Diretrizes administrativas delegadas comumente ao microsserviço de **Autenticação**, listadas no Tenant para consulta de informações pontuais da gestão de esquemas.
- `GET /sistema/api/servers`
- `GET /sistema/api/tenants`

# Rate Limiter em Go

Este projeto implementa um Rate Limiter em Go, projetado para atuar como um middleware em um servidor web. Ele controla o número de requisições por segundo com base no endereço IP do cliente ou em um token de acesso fornecido.

## Funcionalidades

- **Limitação por IP**: Restringe o número de requisições de um único endereço IP.
- **Limitação por Token**: Restringe requisições com base em um token de acesso (`API_KEY` header).
- **Prioridade de Token**: As configurações de limite por token sempre se sobrepõem às de IP.
- **Configuração Flexível**: Todas as configurações são feitas via variáveis de ambiente ou um arquivo `.env`.
- **Armazenamento em Redis**: Utiliza Redis para armazenar dados de contagem e bloqueio.
- **Arquitetura desacoplada**: A lógica do limiter é separada do middleware e a camada de persistência é baseada em uma `interface`, permitindo futuras trocas.
- **Resposta Padrão**: Retorna `HTTP 429 Too Many Requests` com uma mensagem padrão quando o limite é excedido.
- **Dockerização**: O projeto é totalmente containerizado com Docker e Docker Compose para facilitar a execução e os testes.

## Como Executar

### Pré-requisitos

- [Docker](https://www.docker.com/get-started)
- [Docker Compose](https://docs.docker.com/compose/install/)

### Passos

1. **Clone o repositório**
   ```bash
   git clone git@github.com:rudsonsouzas/pos-fullcycle-rate-limiter.git
   cd pos-fullcycle-rate-limiter
   ```

2. **Suba os containers**

   Na raiz do projeto, execute o seguinte comando para construir a imagem da aplicação Go e iniciar os serviços (aplicação e Redis):

   ```bash
   docker-compose up --build
   ```
   
   O servidor web estará disponível na porta `8080`.

## Como Configurar

As configurações são gerenciadas através do arquivo `.env` na raiz do projeto.

- `REDIS_ADDR`: Endereço do servidor Redis. (Padrão: `redis:6379` no ambiente Docker).
- `IP_MAX_REQUESTS`: Máximo de requisições por segundo para um IP.
- `IP_BLOCK_DURATION`: Duração do bloqueio para um IP que excede o limite (ex: `1m`, `30s`, `1h`).
- `DEFAULT_TOKEN_MAX_REQUESTS`: Máximo de requisições padrão para tokens não listados.
- `DEFAULT_TOKEN_BLOCK_DURATION`: Duração do bloqueio padrão para tokens.
- `TOKEN_CONFIG`: Configurações específicas para tokens.
  - Formato: `"token1:max_requests:duration,token2:max_requests:duration"`
  - Exemplo: `TOKEN_CONFIG="my-secret-token:100:2m,another-token:50:5m"`

## Como Testar

Você pode usar ferramentas como `curl` para testar o rate limiter.

### Teste de Limite por IP

Abra um terminal e execute o comando a seguir 6 vezes rapidamente. A configuração padrão no `.env` é de 5 requisições por segundo para IP.

```bash
curl http://localhost:8080
```

- As 5 primeiras requisições devem retornar `HTTP 200 OK` com a mensagem `Hello! Your request was successful.`.
- A 6ª requisição (e as seguintes) deve retornar `HTTP 429 Too Many Requests` com a mensagem `you have reached the maximum number of requests or actions allowed within a certain time frame`.
- Após 1 minuto (duração do bloqueio `IP_BLOCK_DURATION`), novas requisições serão aceitas.

### Teste de Limite por Token

O token `my-secret-token` está configurado para 10 requisições/segundo. Execute o comando a seguir 11 vezes.

```bash
curl -H "API_KEY: my-secret-token" http://localhost:8080
```

- As 10 primeiras requisições devem ser bem-sucedidas.
- A 11ª deve ser bloqueada com `HTTP 429`. O bloqueio durará 2 minutos (`2m`).

### Teste com um token não configurado

Este teste usará os limites padrão para tokens (20 requisições/segundo).

```bash
curl -H "API_KEY: some-other-token" http://localhost:8080
```
- As 20 primeiras requisições serão bem-sucedidas. A 21ª será bloqueada.

## Executando os Testes Automatizados

Para rodar os testes unitários da lógica do limiter, você pode entrar no container da aplicação ou executar localmente se tiver o Go instalado.

**Com Go local:**
```bash
go test ./...
```

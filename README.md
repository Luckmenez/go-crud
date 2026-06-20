# go-user-crud

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go)

API REST de CRUD de usuários construída em Go para fins de estudo. O projeto cobre os fundamentos de criação de APIs HTTP em Go sem frameworks pesados, utilizando apenas o roteador [chi](https://github.com/go-chi/chi) e armazenamento em memória.

## Sobre o projeto

O objetivo é aprender na prática como funcionam os blocos fundamentais de uma API REST em Go:

- Como criar handlers HTTP e registrá-los em rotas
- Como receber e decodificar JSON no body da requisição
- Como usar um `map` como banco de dados em memória
- Como gerar e usar UUIDs como identificadores únicos
- Como tratar campos opcionais em updates usando ponteiros

## Tecnologias

| Tecnologia | Versão | Uso |
|---|---|---|
| Go | 1.26 | Linguagem principal |
| [chi](https://github.com/go-chi/chi) | v5.3.0 | Roteador HTTP |
| [google/uuid](https://github.com/google/uuid) | v1.6.0 | Geração de UUIDs |

## Estrutura do projeto

```
go-user-crud/
├── main.go          # Ponto de entrada: inicializa o db e sobe o servidor na porta 3333
├── go.mod           # Dependências do módulo
├── go.sum           # Checksums das dependências
└── api/
    └── handler.go   # Handlers HTTP, DTOs, modelos e registro das rotas
```

## Endpoints

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/users` | Cria um novo usuário |
| `GET` | `/users/list` | Lista todos os usuários |
| `GET` | `/users/{id}` | Busca um usuário pelo ID |
| `PUT` | `/users/{id}` | Atualiza campos de um usuário (todos opcionais) |

## Como rodar

**Pré-requisitos:** Go 1.22+

```bash
# Clone o repositório
git clone https://github.com/seu-usuario/go-user-crud.git
cd go-user-crud

# Instale as dependências
go mod tidy

# Rode o servidor
go run main.go
```

O servidor sobe na porta `3333`.

## Exemplos com curl

### Criar usuário

```bash
curl -X POST http://localhost:3333/users \
  -H "Content-Type: application/json" \
  -d '{"first_name": "Lucas", "last_name": "Menezes", "biography": "Dev Go"}'
```

### Listar todos os usuários

```bash
curl http://localhost:3333/users/list
```

### Buscar usuário por ID

```bash
curl http://localhost:3333/users/{id}
```

### Atualizar usuário (campos opcionais)

Apenas os campos enviados serão atualizados. Os demais são preservados.

```bash
curl -X PUT http://localhost:3333/users/{id} \
  -H "Content-Type: application/json" \
  -d '{"biography": "Dev Go Senior"}'
```

## Conceitos abordados

### HTTP Handlers em Go

Em Go, um handler é qualquer função que satisfaz a interface `http.Handler` ou tem a assinatura `func(w http.ResponseWriter, r *http.Request)`. Neste projeto, os handlers são closures que recebem o `db` como dependência:

```go
func handleCreateUser(db map[string]User) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // ...
    }
}
```

### Roteamento com chi

O chi permite registrar rotas com parâmetros de URL usando `{param}` e recuperá-los com `chi.URLParam(r, "param")`:

```go
r.Get("/users/{id}", handleGetUserById(db))

// Dentro do handler:
id := chi.URLParam(r, "id")
```

### In-memory database com map

O "banco de dados" é um simples `map[string]User` passado por referência para os handlers. Maps em Go são tipos de referência, então todas as funções compartilham o mesmo estado.

### UUIDs como chave

Ao invés de IDs sequenciais, o projeto usa UUIDs v4 gerados com `uuid.New().String()`. Isso evita colisões e é uma boa prática para sistemas distribuídos.

### Campos opcionais com `*string`

Para o update parcial, os campos do DTO usam ponteiros (`*string`). Isso permite distinguir "campo não enviado" (`nil`) de "campo enviado vazio" (`""`):

```go
type UpdateUserByIdDTO struct {
    FirstName *string `json:"first_name"`
    LastName  *string `json:"last_name"`
    Biography *string `json:"biography"`
}

// Só atualiza se o campo foi enviado
if body.FirstName != nil {
    user.FirstName = *body.FirstName
}
```

### JSON encode/decode

A decodificação do body usa `json.NewDecoder(r.Body).Decode(&body)` e a resposta é serializada com `json.Marshal`. As struct tags `json:"campo"` controlam os nomes das chaves no JSON.

# Ecommerce API em Golang

Esta é uma API RESTful para e-commerce desenvolvida em Go, utilizando SQLite como banco de dados.

## Funcionalidades

- **Cadastro de Clientes**: Registro de novos usuários.
- **Autenticação**: Login com geração de token JWT.
- **Gerenciamento de Produtos**: CRUD completo de produtos (Cadastro, Listagem, Exclusão).
- **Configurações do Site**: Gerenciamento das partes principais do site (banners, textos, etc).

## Como rodar

1. Certifique-se de ter o Go instalado.
2. Instale as dependências:
   ```bash
   go mod tidy
   ```
3. Execute a aplicação:
   ```bash
   go run cmd/api/main.go
   ```

## Endpoints Principais

- `POST /register`: Cadastro de usuário.
- `POST /login`: Login e obtenção de token.
- `GET /products`: Listar produtos.
- `POST /products`: Cadastrar produto.
- `DELETE /products/{id}`: Deletar produto.
- `GET /site-config`: Obter configurações do site.
- `POST /site-config`: Atualizar configurações do site.

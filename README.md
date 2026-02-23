# **Multithreading**

Este repositório foi criado para mostrar o poder do multithreading em **ação**.


## Descrição do Objetivo

Neste projeto, você verá como usar o poder do multithreading em APIs para obter o resultado mais rápido entre duas APIs distintas.

As duas requisições serão feitas simultaneamente para as seguintes APIs:

https://brasilapi.com.br/api/cep/v1/{cep}

http://viacep.com.br/ws/{cep}/json/

Os requisitos para este projeto foram:

- Acatar a API que entregar a resposta mais rápida e descartar a resposta mais lenta.

- O resultado da requisição deverá ser exibido na linha de comando com os dados do endereço, bem como qual API a enviou.

- Limitar o tempo de resposta em 1 segundo. Caso contrário, o erro de timeout deve ser exibido.

## Informações sobre a Implementação

O projeto foi reorganizado para manter simplicidade e aplicar os conceitos de **SOLID**, **Clean Code** e **Clean Architecture**:

- `internal/domain`: entidades e contratos (sem dependências de infraestrutura).
- `internal/application/usecase`: regra de negócio para disputar a resposta mais rápida entre os provedores.
- `internal/infra/clients`: integração com APIs externas (`BrasilAPI` e `ViaCEP`).
- `internal/infra/webserver/handlers`: camada HTTP que apenas adapta request/response.

### Formatos de CEP aceitos

- `xxxxxxxx`
- `xx.xxx-xxx`
- `xxxxx-xxx`

Os formatos com pontuação são normalizados internamente para 8 dígitos antes da consulta.

## Como usar

### Pré-requisitos

- Go `1.25.5` (ou compatível)

### Executar a aplicação (CLI)

```bash
# Executa com um CEP válido
go run main.go 01153000

# Também aceita CEP com pontuação
go run main.go 01.153-000
go run main.go 01153-000
```

### Gerar binário e executar

```bash
go build -o multithreading .

./multithreading 01153000
```

### Rodar os testes

```bash
go test ./...
```

### Exemplos de erro esperados

```bash
# Sem parâmetro
go run main.go

# CEP inválido
go run main.go 123
```

O desafio foi implementado para ser utilizado diretamente no shell, onde o CEP é passado como parâmetro. Abaixo segue um exemplo da execução:

```bash
wander@bsnote283:~$ go run main.go 01.153-000
API vencedora: brasilapi
CEP: 01153000
Estado: SP
Cidade: São Paulo
Bairro: Barra Funda
Rua: Rua Vitorino Carmilo

wander@bsnote283:~$ 
```

Também há uma pasta de `test`, mas ela contém apenas as chamadas às APIs do https://brasilapi.com.br e do https://viacep.com.br. Essas chamadas foram utilizadas para testar essas APIs e verificar o retorno dos dados.


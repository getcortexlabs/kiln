# Dashboard

```go
mux.Handle("/kiln/", dashboard.New(client, dashboard.Options{
	Prefix:    "/kiln",
	Authorize: func(r *http.Request) dashboard.Access { return dashboard.ReadOnly },
}))
```

`Authorize` roda a cada requisição e retorna `Denied`, `ReadOnly` ou `ReadWrite`. Conecte a função à
autenticação da sua aplicação. Para desenvolvimento local, `dashboard.AllowAll` concede acesso de
leitura e escrita apenas a requisições endereçadas a `localhost` ou a um IP de loopback.

A visão geral mostra a ocupação dos workers, a atividade das filas e a vazão na última hora ou nas
últimas 24 horas. Clique em uma métrica para ocultá-la no gráfico e na tabela. Ocultar os jobs
concluídos facilita a leitura de picos menores de falhas e retentativas.

Filtre os jobs por fila, tipo, lote ou tag. Clique no ícone de olho para conferir argumentos,
tentativas e erros. Use as setas para a esquerda e para a direita para percorrer os resultados
sem perder os filtros. A página do job também mostra progresso, console ao vivo, metadados e
saída. Use `Options.Redact` para ocultar dados sensíveis. Você também pode gerenciar jobs em
massa, revisar retentativas e agendamentos recorrentes e consultar filas, servidores, lotes e limites.

O binário Go inclui toda a interface e a serve com uma CSP restrita. O dashboard requer JavaScript
no navegador. Scripts podem usar a API JSON em `<prefix>/api/...`. Para incluir `queue_list`,
`server_list` e `kinds` no resumo, use `GET <prefix>/api/overview?detail=1`.

O seletor de idioma lembra a escolha de cada pessoa entre inglês e português brasileiro.
`Options.Language` define o idioma padrão. Se a opção estiver vazia, o dashboard usa o idioma do
navegador. Para adicionar um idioma, crie um arquivo JSON em `dashboard/locales`.

# mini-credito

Proyecto de aprendizaje de backend en 12 sprints: un mini sistema de crédito en Go y TypeScript, solo con datos ficticios.

## Estructura

- `go/`: código y pruebas en Go.
- `ts/`: código y pruebas en TypeScript (Node 24).
- `docs/dibujos/`: diagramas.
- `docs/bitacora-ia.md`: bitácora de revisiones hechas con IA.

## Pruebas

```sh
cd go && go test ./...
cd ts && npm test
```

`go test` falla hasta que exista `Calendario`: es el primer ejercicio.

## Flujo de trabajo

Cada cambio va en una rama y entra a `main` por pull request, con CI en verde.

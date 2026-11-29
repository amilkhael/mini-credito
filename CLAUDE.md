# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Proyecto

Mini sistema de crédito en Go (`go/`) y TypeScript (`ts/`), en 12 sprints, para aprender backend. El autor escribe la lógica: no implementes ejercicios ni lógica de ningún sprint salvo que lo pida de forma explícita.

## Comandos

- Pruebas Go: `cd go && go test ./...`
- Una sola prueba Go: `cd go && go test -run '^TestCalendario$' ./...`
- Pruebas TS: `cd ts && npm test` (`node --test`, sin dependencias; no verifica tipos)
- Un solo archivo TS: `cd ts && node --test ruta/al/archivo.test.ts`

Todavía no hay linter configurado.

## Flujo de trabajo

- No trabajes directo en `main`: usa una rama y abre un PR.
- No fusiones PRs; eso lo hace el autor.
- Solo datos ficticios; nada de código ni datos de un empleo real.

## Reglas de revisión

- El dinero se maneja en centavos (int64); nunca float en saldos.
- Todo cambio de lógica incluye su prueba.
- Sin secretos ni datos personales reales.
- Prioriza correctitud y seguridad; del formato se encarga el linter.
- Comenta en español.

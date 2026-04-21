# golfenstein3d

[![codecov](https://codecov.io/gh/GrrriiiM/golfenstein3d/branch/master/graph/badge.svg?token=TREHO7M461)](https://codecov.io/gh/GrrriiiM/golfenstein3d)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
![CI](https://github.com/GrrriiiM/golfenstein3d/workflows/CI/badge.svg)

Implementacao em Go de um raycaster estilo Wolfenstein 3D para terminal, com renderizacao ANSI e sprites.

## Origem do projeto

Este repositorio e uma migracao para Go do projeto original em Python, [pyfenstein3d](https://github.com/GrrriiiM/pyfenstein3d).

A migracao foi feita de forma incremental, com apoio de IA para acelerar traducao de comportamento, cobertura de testes e revisoes de consistencia entre as duas versoes.

## Principios adotados em Go

- Modulo Go simples e reproduzivel (go.mod)
- Codigo organizado por pacote e responsabilidade
- Executavel em src/cmd
- Regras de negocio em src/internal
- Testes unitarios por pacote
- Build e execucao por comandos nativos do toolchain Go

## Estrutura

- src/cmd/golfenstein3d: ponto de entrada da aplicacao
- src/internal/engine: logica de raycasting, mapa, entidades e simulacao
- src/internal/game: renderizacao terminal, entrada e loop do jogo
- src/imgs: sprites e hud
- src/maps_pattern: mapas

## Requisitos

- Go 1.25+
- Windows para experiencia completa de entrada de teclado via GetAsyncKeyState

## Como executar

Executar direto com go run:

```shell
go run ./src/cmd/golfenstein3d
```

Ou gerar binario:

```shell
go build -o golfenstein3d.exe ./src/cmd/golfenstein3d
./golfenstein3d.exe
```

## Desenvolvimento

Rodar todos os testes:

```shell
go test ./...
```

Rodar testes por pacote:

```shell
go test ./src/internal/engine
go test ./src/internal/game
```

## Controles

| Comando | Tecla |
|---|---|
| Andar para frente | W |
| Andar para tras | S |
| Andar para esquerda | A |
| Andar para direita | D |
| Virar para esquerda | Seta esquerda |
| Virar para direita | Seta direita |
| Atirar | Seta cima |
| Abrir porta | Espaco |

## Status

- [x] Renderizacao no terminal
- [x] Raycasting 2D/3D
- [x] Textura de parede
- [x] Sprites
- [x] Animacao
- [x] Portas
- [x] Arma e tiro
- [ ] Interacao avancada de itens
- [ ] IA de inimigos

![](docs/readme_gif1.gif)

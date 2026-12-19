# testes-jogos

Gamedev por hobby, pra praticar código. Nada aqui vai ser publicado.

## Divisão de trabalho
- **Código: o Gabs escreve.** O Claude explica conceitos, revisa e dá dicas, mas **não entrega o jogo pronto**.
- **Arte: o Claude faz.** Pixel art simples (16x16/32x32, paleta pequena), gerada por script como PNG/spritesheet. Alternativa: assets gratuitos da Kenney.nl.

## Stack
- **Go 1.27** (instalado via mise) + **Ebitengine v2.10** (`github.com/hajimehoshi/ebiten/v2`)
- Mac M1 Pro. Desde a v2.10, o build desktop é pure Go, sem Cgo.

### Por que Ebitengine
- O objetivo é praticar código. Num framework só de código, o tempo vai pra lógica, e não pra clicar em editor.
- O Gabs já domina Go, então o esforço fica nos conceitos de jogo, não na linguagem.
- **Descartadas:**
  - **Godot:** muito tempo no editor visual.
  - **LÖVE (Lua):** boa opção, mas exigiria linguagem nova.
  - **Phaser:** traz as chatices do browser.

## Roadmap de conceitos
1. [x] Game loop: `Update()` / `Draw()` / `Layout()`
2. [x] Input e movimento: posição, velocidade, vetores
3. [x] Colisão AABB
4. [ ] Estados do jogo: menu / jogando / game over
5. [ ] Sprites e animação: spritesheet, frame por tempo
6. [ ] Tilemap e câmera
7. [ ] Organização de entidades
8. [ ] Polimento: som, partículas, screen shake

## Projetos (um de cada vez, em ordem)
1. [x] **Pong**: loop, input, colisão básica (pasta `pongo/`; polimento opcional pendente)
2. [ ] **Breakout**: muitos objetos, remover entidades, estados
3. [ ] **Snake ou Asteroids**: grid ou rotação/vetores, wrap de tela
4. [ ] **Plataforma simples**: gravidade, pulo, tilemap, câmera, animação
5. [ ] **Projeto próprio**: ex.: roguelite top-down pequeno

Cada projeto fica numa pasta própria (`pong/`, `breakout/`...), com o seu próprio `go.mod`.

## Decisões e gotchas
- **Retorno nomeado no `Layout` sombreia constantes**: `(screenWidth, screenHeight int)` cria
  variáveis locais zeradas que escondem as consts → panic "Layout must return positive numbers".
  Nem o compilador nem o `go vet` pegam. Usar `(int, int)`.
- **Clamp depois de mover, nunca antes**: senão o objeto passa do limite por 1 tick.
- **Ao colidir, empurrar pra fora além de inverter a velocidade**: senão o objeto colide de novo
  no tick seguinte e fica "grudado" tremendo.
- **Hitbox ≠ desenho**: a bola é quadrada pra colisão AABB ser direta (círculo usa centro+raio).
- **Regras do jogo ficam no `Game`** (colisão entre entidades, placar); cada entidade só cuida
  do próprio movimento.

<p align="center">
  <img src="assets/logo.svg" width="120" alt="Logo do ARA 828 · Arte Generativa: moldura dourada com campo de fluxo e plaqueta de museu">
</p>

# ARA 828 · Arte Generativa

> **Sistemas que criam arte ao vivo — mesma semente, mesma obra.**

![Demonstração do ARA 828 · Arte Generativa: a galeria com as quatro obras emolduradas e o destaque passeando entre elas](assets/demo.gif)

`Go (só stdlib)` · `100% local e privado` · `127.0.0.1:8280` · `sem dependências` · `MIT`

Quatro sistemas generativos clássicos rodando inteiros na sua máquina,
cada um gerando **SVG de verdade** a partir de uma semente: **campo de
fluxo** com ruído próprio, **L-system** de planta fractal, **autômato
celular** (Regras 30 e 110 de Wolfram) e **Voronoi** por força bruta.
Troque a semente e nasce uma obra nova; repita a semente e ela volta
idêntica, **byte a byte** — sem nuvem, sem conta, sem telemetria, sem
fonte externa.

![Print da galeria do ARA 828: quatro molduras douradas, plaqueta de museu e banco central](assets/print.png)

![Obra demo emoldurada em SVG gerado pelo próprio código: “Correnteza”, campo de fluxo de semente 828](assets/grafico.svg)

## Os quatro sistemas

| Sistema | Como a arte nasce | Parâmetros |
|---|---|---|
| **Campo de fluxo** (`fluxo`) | Um ruído de valor próprio (grade 9×7 interpolada com smoothstep) vira o "vento"; 220 partículas seguem o campo por até 46 passos, deixando trilhas | semente, paleta |
| **L-system** (`lsystem`) | Gramática `X → F+[[X]-X]-F[-FX]+X`, `F → FF` expandida 5 vezes (6.263 símbolos) e desenhada por uma tartaruga com pilha de estados — uma planta fractal | semente (ângulo de ramificação 18°–34°), paleta |
| **Autômato celular** (`automato`) | Regra elementar de Wolfram sobre 152 células por 104 gerações, a partir de uma célula viva central (semente par = Regra 30, ímpar = Regra 110) | semente, paleta |
| **Voronoi** (`voronoi`) | 26 pontos-semente; cada célula de uma grade 95×65 pertence ao ponto mais próximo (força bruta), com fronteiras riscadas e sementes marcadas | semente, paleta |

Paletas: **oceano**, **pôr do sol**, **floresta** e **tinta e papel**
(fundo + 5 cores cada). O gerador pseudoaleatório é um splitmix64
próprio: determinístico em qualquer máquina, sem relógio nem rede.

## Exposição de demonstração (valores reais)

`./bin/ara828 demo` pendura sempre as mesmas quatro obras:

```text
ARA 828 · Arte Generativa — exposição de demonstração
Quatro sistemas, quatro sementes fixas — a mesma arte em qualquer máquina:
[1] "Correnteza" — Campo de fluxo · semente 828 · paleta Oceano
    220 elementos · 220 partículas seguindo o ruído de valor (grade 9×7), até 46 passos cada
[2] "Samambaia de inverno" — L-system (planta fractal) · semente 42 · paleta Floresta
    1488 elementos · axioma X, 5 iterações, ângulo de 29,9°, 6263 símbolos no programa
[3] "Regra trinta" — Autômato celular · semente 30 · paleta Tinta e papel
    7393 elementos · Regra 30 de Wolfram, 104 gerações × 152 células, 7393 células vivas desenhadas
[4] "Territórios do entardecer" — Voronoi · semente 7 · paleta Pôr do sol
    26 elementos · 26 pontos-semente, grade 95×65 por força bruta, 452 faixas de células fundidas
Total: 9127 elementos desenhados pelos quatro sistemas
Troque a semente e a obra muda; repita a semente e ela volta idêntica, byte a byte.
```

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar). O
lançador `bin/ara828` compila o binário na primeira chamada.

```sh
./bin/ara828 demo        # exposição de demonstração
./bin/ara828 serve       # galeria em http://127.0.0.1:8280/
./bin/ara828 help        # todos os comandos
```

Ou pelo Makefile: `make demo`, `make serve`, `make test`, `make grafico`,
`make assets`, `make check` (testes + gráfico conferido byte a byte).

### Gerar uma obra

```sh
./bin/ara828 gerar --sistema fluxo --semente 828 --saida correnteza.svg
# "Campo de fluxo" gravada em correnteza.svg — 220 elementos · ...

./bin/ara828 gerar --sistema lsystem  --semente 42 --paleta floresta   --saida planta.svg
./bin/ara828 gerar --sistema automato --semente 31 --paleta tinta      --saida regra110.svg
./bin/ara828 gerar --sistema voronoi  --semente 7  --paleta por-do-sol --saida territorios.svg
```

Sem `--saida`, o SVG sai na tela (pronto para redirecionar) e o resumo
vai para o stderr. O arquivo `exemplo/obras.txt` traz os comandos das
quatro obras da exposição.

## A galeria web

`./bin/ara828 serve` abre uma **galeria de arte** em
`http://127.0.0.1:8280/`: parede com luz de spot, moldura dourada
principal com passe-partout, plaqueta de museu ao lado (título,
sistema, semente, paleta, elementos), as outras obras em molduras
menores clicáveis, piso de tábuas e banco central. Na **mesa do
curador** você escolhe sistema, semente e paleta e pendura uma obra
nova na hora — regenerada pela API local. Tudo inline, sem CDN; o
servidor escuta só em `127.0.0.1`.

## API JSON (local)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara828","nome":"Arte Generativa","porta":8280}` |
| `GET /api/demo` | as 4 obras da exposição com estatísticas (sem o SVG) |
| `GET /api/obra?sistema=fluxo&semente=828&paleta=oceano` | a obra completa: sistema, semente, paleta, elementos, detalhe e o SVG |

## Testes

```sh
go vet ./... && go test ./... -count=1
```

14 testes cobrem os quatro sistemas (SVG válido, contagens exatas:
220 partículas, 26 pontos de Voronoi, segmentos do L-system),
determinismo por semente (mesma semente = mesmo SVG; semente vizinha =
obra diferente), Regras 30/110 conferidas célula a célula, demo fixa,
gráfico emoldurado determinístico e as rotas do servidor (health,
página da galeria, obra, demo e erros 400/404).

## Privacidade

100% local: sem rede, sem conta, sem telemetria. O servidor escuta
apenas em `127.0.0.1:8280` e nada é gravado em disco além do SVG que
você pedir explicitamente. É o agente **828** da família ARA, na
família 8xx Criação & Mídia.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja `LICENSE`.

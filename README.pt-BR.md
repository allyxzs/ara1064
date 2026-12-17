<p align="center"><img src="assets/demo.gif" alt="ARA 1064 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1064 logo" width="120"></p>

# ARA 1064 — Laboratório de Mobilidade Urbana

**Arraste os sliders de faixa de ônibus, ciclovia e pedágio urbano e veja tempo de viagem, emissões e participação modal reagirem — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1064/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1064 simula cenários e experimentos de mobilidade urbana. Um cenário diz quantos quilômetros de faixas exclusivas de ônibus e de ciclovias a cidade constrói, qual pedágio urbano cobra por viagem de carro e qual demanda atende (viagens por dia, distância média). Um modelo determinístico projeta:

- Tempo médio de viagem, além dos tempos de ônibus / carro / bike
- Emissões em kg de CO2/dia
- Participação modal estimada (ônibus / bike / carro)
- Arrecadação diária do pedágio urbano
- Um índice de fluidez (0–100)

Toda projeção é comparada com uma cidade base de mesma demanda, mas sem faixas e sem pedágio, com deltas em minutos, percentuais e pontos percentuais.

- Sliders-herói de faixa de ônibus, ciclovia e pedágio urbano, atualizando números grandes ao vivo pela API local
- Barra empilhada de participação modal e pílulas de delta contra o cenário base
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1064](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só a biblioteca padrão do Go.

```bash
./bin/ara1064 demo
./bin/ara1064 demo --lang pt        # também --lang es
./bin/ara1064 simulate exemplo/cenario.json
./bin/ara1064 grafico assets/grafico.svg
./bin/ara1064 serve   # http://127.0.0.1:10640
make check
```

## Demo determinística

```text
ARA 1064 — Laboratório de Mobilidade Urbana (demo, 2026-12-17)
cenário: 45 km de faixas de ônibus · 60 km de ciclovias · pedágio 8.00 · 120000 viagens/dia · viagem média 7.5 km
viagem média 24.3 min · viagem de ônibus 25.1 min · viagem de carro 18.1 min · viagem de bike 32.1 min
emissões 54702.5 kg CO2/dia · participação modal: ônibus 47.7% · bike 20.7% · carro 31.6%
arrecadação 303530.18/dia · índice de fluidez 71.7/100
vs cenário base (sem faixas, sem pedágio): viagem média -3.0 min (-10.9%) · emissões -36557.5 kg CO2/dia (-40.1%) · carro -30.4 pp · índice de fluidez +26.4
```

## Entrada de exemplo

Veja [`exemplo/cenario.json`](exemplo/cenario.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline:

```json
{
  "bus_lane_km": 70,
  "bike_lane_km": 85,
  "congestion_charge": 12,
  "base_trips_per_day": 85000,
  "avg_trip_km": 6.2
}
```

Faixas: faixas/ciclovias 0–100 km, pedágio 0–30, viagens 1–10.000.000/dia, viagem média até 100 km.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1064","porta":10640}` |
| GET | `/api/demo` | projeção determinística da demo |
| POST | `/api/simulate` | projeta um cenário JSON como o acima |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

Os testes cobrem o modelo (monotonicidade: mais faixas de ônibus/ciclovias nunca aumentam o tempo de ônibus nem as emissões; pedágio maior nunca aumenta a participação do carro), validação, a API e a página e os READMEs trilíngues (mesmo conjunto de chaves i18n em EN/PT/ES).

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Este é um **modelo ilustrativo de brinquedo**, com elasticidades e fatores de emissão fixos, para explorar trocas e compromissos e criar intuição. **Não** é um estudo oficial de transporte e não substitui o órgão municipal de trânsito, contagens de tráfego, pesquisas origem–destino nem planejamento profissional. Cidades reais diferem em renda, geografia, qualidade do transporte e comportamento; trate cada número aqui como um esboço de "e se", não como previsão.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).

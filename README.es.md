<p align="center"><img src="assets/demo.gif" alt="ARA 1064 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1064 logo" width="120"></p>

# ARA 1064 — Laboratorio de Movilidad Urbana

**Arrastra los controles de carril bus, ciclovía y peaje urbano y mira cómo reaccionan el tiempo de viaje, las emisiones y el reparto modal — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1064/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1064 simula escenarios y experimentos de movilidad urbana. Un escenario dice cuántos kilómetros de carriles bus exclusivos y de ciclovías construye la ciudad, qué peaje urbano cobra por viaje en coche y qué demanda atiende (viajes por día, distancia media). Un modelo determinista proyecta:

- Tiempo medio de viaje, además de los tiempos en bus / coche / bici
- Emisiones en kg de CO2/día
- Reparto modal estimado (bus / bici / coche)
- Recaudación diaria del peaje urbano
- Un índice de fluidez (0–100)

Cada proyección se compara con una ciudad base con la misma demanda pero sin carriles y sin peaje, con diferencias en minutos, porcentajes y puntos porcentuales.

- Controles principales de carril bus, ciclovía y peaje urbano, actualizando números grandes en vivo mediante la API local
- Barra apilada de reparto modal y píldoras de diferencia contra el escenario base
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1064](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo la biblioteca estándar de Go.

```bash
./bin/ara1064 demo
./bin/ara1064 demo --lang es        # también --lang pt
./bin/ara1064 simulate exemplo/cenario.json
./bin/ara1064 grafico assets/grafico.svg
./bin/ara1064 serve   # http://127.0.0.1:10640
make check
```

## Demo determinista

```text
ARA 1064 — Laboratorio de Movilidad Urbana (demo, 2026-12-17)
escenario: 45 km de carriles bus · 60 km de ciclovías · peaje 8.00 · 120000 viajes/día · viaje medio 7.5 km
viaje medio 24.3 min · viaje en bus 25.1 min · viaje en coche 18.1 min · viaje en bici 32.1 min
emisiones 54702.5 kg CO2/día · reparto modal: bus 47.7% · bici 20.7% · coche 31.6%
recaudación 303530.18/día · índice de fluidez 71.7/100
vs escenario base (sin carriles, sin peaje): viaje medio -3.0 min (-10.9%) · emisiones -36557.5 kg CO2/día (-40.1%) · coche -30.4 pp · índice de fluidez +26.4
```

## Entrada de ejemplo

Mira [`exemplo/cenario.json`](exemplo/cenario.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión:

```json
{
  "bus_lane_km": 70,
  "bike_lane_km": 85,
  "congestion_charge": 12,
  "base_trips_per_day": 85000,
  "avg_trip_km": 6.2
}
```

Rangos: carriles/ciclovías 0–100 km, peaje 0–30, viajes 1–10.000.000/día, viaje medio hasta 100 km.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1064","porta":10640}` |
| GET | `/api/demo` | proyección determinista de la demo |
| POST | `/api/simulate` | proyecta un escenario JSON como el de arriba |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

Las pruebas cubren el modelo (monotonicidad: más carriles bus/ciclovías nunca aumentan el tiempo en bus ni las emisiones; un peaje mayor nunca aumenta la cuota del coche), la validación, la API y la página y los README trilingües (mismo conjunto de claves i18n en EN/PT/ES).

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Este es un **modelo ilustrativo de juguete**, con elasticidades y factores de emisión fijos, para explorar compensaciones y crear intuición. **No** es un estudio oficial de transporte y no sustituye a la autoridad municipal de transporte, los conteos de tráfico, las encuestas origen–destino ni la planificación profesional. Las ciudades reales difieren en ingresos, geografía, calidad del transporte y comportamiento; trata cada número aquí como un boceto de «qué pasaría si», no como una previsión.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).

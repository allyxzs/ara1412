<p align="center"><img src="assets/demo.gif" alt="ARA 1412 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1412 logo" width="120"></p>

# ARA 1412 — Línea de Tiempo de Misiones

**28 misiones espaciales emblemáticas, siete agencias, una cinta: del Sputnik a Europa Clipper, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1412/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1412 es un explorador local de misiones espaciales emblemáticas entre agencias (NASA, URSS, Roscosmos, ESA, JAXA, CNSA, ISRO) y eras (Amanecer, Expansión, Estaciones y telescopios, Renacimiento). Filtra por agencia, tipo (tripulada / robótica / estación / telescopio), era o texto libre; cada misión trae resumen trilingüe, fecha de lanzamiento, destino, tripulación y estado, y el motor calcula totales, conteos de tripuladas/activas, desgloses por agencia/tipo/era/década y el período cubierto.

- UI de cinta de misiones: bandas por década, nodos alternados, toca para inspeccionar
- Filtros por agencia, tipo, era y búsqueda, servidos por la API JSON local
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1412](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo la biblioteca estándar de Go.

```bash
./bin/ara1412 demo
./bin/ara1412 explore exemplo/filtros.json
./bin/ara1412 grafico assets/grafico.svg
./bin/ara1412 serve   # http://127.0.0.1:14120
make check
```

## Demo determinista

```text
ARA 1412 — Mission Timeline (demo, 2026-12-18)
- 1957-10-04  Sputnik 1          USSR       robotic    earth-orbit  crew 0  First artificial satellite; its beep opened the space age.
- 1958-01-31  Explorer 1         NASA       robotic    earth-orbit  crew 0  First US satellite; detected the Van Allen radiation belts.
- 1961-04-12  Vostok 1           USSR       crewed     earth-orbit  crew 1  Yuri Gagarin became the first human in space.
- 1962-02-20  Mercury-Atlas 6    NASA       crewed     earth-orbit  crew 1  John Glenn orbited Earth three times, first American in orbit.
...
28 missions · 7 agencies (CNSA 1 · ESA 2 · ISRO 1 · JAXA 1 · NASA 18 · Roscosmos 1 · USSR 4) · 6 crewed · 9 active · 1957-2024 (67 years)
```

## Ejemplo de entrada

Mira [`exemplo/filtros.json`](exemplo/filtros.json): un objeto de filtro (`agency`, `type`, `era`, `query`, `from_year`, `to_year`). El catálogo es curado y fijo; la demo es totalmente sin conexión (fecha de referencia 2026-12-18).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1412","porta":14120}` |
| GET | `/api/demo` | catálogo completo con estadísticas |
| POST | `/api/explore` | misiones filtradas + estadísticas para un objeto de filtro |

El servidor escucha solo en `127.0.0.1:14120`. Agencia/tipo/era desconocidos o un rango de años invertido devuelven HTTP 400.

## Privacidad

Local y privado: sin llamadas de red, sin CDN, sin telemetría, sin cuentas. Tus filtros nunca salen de tu máquina.

## Límites honestos

Catálogo curado de 28 misiones emblemáticas con datos públicos redondeados: no es un registro completo de lanzamientos ni una fuente oficial de agencia. Los estados reflejan la fecha de referencia. Para datos autorizados, consulta NASA, ESA, JAXA, ISRO, CNSA o Roscosmos.

## Pruebas

```bash
make check
```

Las pruebas en Go cubren el catálogo (ordenado, resúmenes trilingües), límites de era, cada filtro, errores de validación, estadísticas de la demo, determinismo del gráfico, contrato de la API, página trilingüe (mismas claves EN/PT/ES, selector, EN predeterminado, preferencia guardada, sin recursos externos) y los tres README. `make check` también compara el gráfico generado y ejecuta la demo y el ejemplo.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA de allyxzs.

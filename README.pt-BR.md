<p align="center"><img src="assets/demo.gif" alt="ARA 1412 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1412 logo" width="120"></p>

# ARA 1412 — Linha do Tempo de Missões

**28 missões espaciais marcantes, sete agências, uma fita — do Sputnik à Europa Clipper, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1412/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1412 é um explorador local de missões espaciais marcantes entre agências (NASA, URSS, Roscosmos, ESA, JAXA, CNSA, ISRO) e eras (Aurora, Expansão, Estações e telescópios, Renascimento). Filtre por agência, tipo (tripulada / robótica / estação / telescópio), era ou texto livre; cada missão traz resumo trilíngue, data de lançamento, destino, tripulação e status, e o motor calcula totais, contagens de tripuladas/ativas, quebras por agência/tipo/era/década e o período coberto.

- UI em fita de missões: faixas de décadas, nós alternados, toque para inspecionar
- Filtros por agência, tipo, era e busca, servidos pela API JSON local
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1412](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só a biblioteca padrão do Go.

```bash
./bin/ara1412 demo
./bin/ara1412 explore exemplo/filtros.json
./bin/ara1412 grafico assets/grafico.svg
./bin/ara1412 serve   # http://127.0.0.1:14120
make check
```

## Demo determinística

```text
ARA 1412 — Mission Timeline (demo, 2026-12-18)
- 1957-10-04  Sputnik 1          USSR       robotic    earth-orbit  crew 0  First artificial satellite; its beep opened the space age.
- 1958-01-31  Explorer 1         NASA       robotic    earth-orbit  crew 0  First US satellite; detected the Van Allen radiation belts.
- 1961-04-12  Vostok 1           USSR       crewed     earth-orbit  crew 1  Yuri Gagarin became the first human in space.
- 1962-02-20  Mercury-Atlas 6    NASA       crewed     earth-orbit  crew 1  John Glenn orbited Earth three times, first American in orbit.
...
28 missions · 7 agencies (CNSA 1 · ESA 2 · ISRO 1 · JAXA 1 · NASA 18 · Roscosmos 1 · USSR 4) · 6 crewed · 9 active · 1957-2024 (67 years)
```

## Exemplo de entrada

Veja [`exemplo/filtros.json`](exemplo/filtros.json) — um objeto de filtro (`agency`, `type`, `era`, `query`, `from_year`, `to_year`). O catálogo é curado e fixo; a demo é totalmente offline (data de referência 2026-12-18).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1412","porta":14120}` |
| GET | `/api/demo` | catálogo completo com estatísticas |
| POST | `/api/explore` | missões filtradas + estatísticas para um objeto de filtro |

O servidor escuta só em `127.0.0.1:14120`. Agência/tipo/era desconhecidos ou faixa de anos invertida retornam HTTP 400.

## Privacidade

Local e privado: sem chamadas de rede, sem CDN, sem telemetria, sem contas. Seus filtros nunca saem da sua máquina.

## Limites honestos

Catálogo curado de 28 missões marcantes com fatos públicos arredondados — não é um registro completo de lançamentos nem fonte oficial de agência. Os status refletem a data de referência. Para dados autoritativos, consulte NASA, ESA, JAXA, ISRO, CNSA ou Roscosmos.

## Testes

```bash
make check
```

Os testes em Go cobrem o catálogo (ordenado, resumos trilíngues), fronteiras de era, cada filtro, erros de validação, estatísticas da demo, determinismo do gráfico, contrato da API, página trilíngue (mesmas chaves EN/PT/ES, seletor, EN padrão, preferência salva, sem recursos externos) e os três READMEs. O `make check` também compara o gráfico gerado e roda a demo e o exemplo.

## Licença

MIT © 2026 allyxzs. Parte da família ARA de allyxzs.

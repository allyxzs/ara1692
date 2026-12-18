# ara1692 — Laboratório de Ciência Cidadã

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Cada observação voluntária, conferida com cuidado.

## O que faz

Laboratório de Ciência Cidadã: rastreador de projetos de ciência cidadã e qualidade de dados: taxa de verificação, completude, duplicatas e nota de qualidade por projeto. Trilingual interface (English default, Português, Español) with saved preference, dark premium UI (volunteer lab badge, accent #e879f9), local-first on `127.0.0.1:16920`, standard library only (Go), zero dependencies.

## Saída real da demonstração

```bash
./bin/ara1692 demo
./bin/ara1692 analyze exemplo/exemplo.json
```

```json
{
  "agent": "ara1692",
  "complete_percent": 60,
  "count": 5,
  "duplicates": 2,
  "metrics": [
    {
      "label": "observations",
      "value": 5
    },
    {
      "label": "verified %",
      "value": 80
    },
    {
      "label": "complete %",
      "value": 60
    },
    {
      "label": "duplicates",
      "value": 2
    },
    {
      "label": "score",
      "value": 54
    }
  ],
  "notes": [
    "duplicate = same project+species seen again; score = 0.5*verified% + 0.4*complete% - 5*duplicates"
  ],
  "projects": [
    {
      "complete": 2,
      "project": "Night sky",
      "total": 2,
      "verified": 2
    },
    {
      "complete": 1,
      "project": "River birds",
      "total": 3,
      "verified": 2
    }
  ],
  "score": 54,
  "verified_percent": 80
}
```

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1692 serve   # http://127.0.0.1:16920
./bin/ara1692 --version
make check
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1692","porta":16920}`
- `GET /api/demo` → demo input + result
- `POST /api/analyze` → JSON input (see `exemplo/exemplo.json`) → result JSON

## Testes

`make check` runs the test suite (including EN/PT/ES dictionary parity and README links), regenerates the chart and diffs it byte-for-byte, and runs demo + analyze on the example. Offline and deterministic.

## Privacidade

Binds only to `127.0.0.1:16920`. No external network, CDN, accounts or telemetry; your JSON never leaves your machine.

## Limites honestos

Ferramenta local educacional/organizacional com dados fictícios determinísticos (data de referência 2026-12-18). Não substitui orientação profissional, laboratorial, acadêmica ou oficial; confira entradas e conclusões de forma independente. Sem rede externa, contas ou telemetria.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).

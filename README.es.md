# ara1692 — Laboratorio de Ciencia Ciudadana

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Cada observación voluntaria, revisada con cuidado.

## Qué hace

Laboratorio de Ciencia Ciudadana: rastreador de proyectos de ciencia ciudadana y calidad de datos: tasa de verificación, completitud, duplicados y nota de calidad por proyecto. Trilingual interface (English default, Português, Español) with saved preference, dark premium UI (volunteer lab badge, accent #e879f9), local-first on `127.0.0.1:16920`, standard library only (Go), zero dependencies.

## Salida real de la demostración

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

## Captura de la interfaz

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

```bash
./bin/ara1692 serve   # http://127.0.0.1:16920
./bin/ara1692 --version
make check
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1692","porta":16920}`
- `GET /api/demo` → demo input + result
- `POST /api/analyze` → JSON input (see `exemplo/exemplo.json`) → result JSON

## Pruebas

`make check` runs the test suite (including EN/PT/ES dictionary parity and README links), regenerates the chart and diffs it byte-for-byte, and runs demo + analyze on the example. Offline and deterministic.

## Privacidad

Binds only to `127.0.0.1:16920`. No external network, CDN, accounts or telemetry; your JSON never leaves your machine.

## Límites honestos

Herramienta local educativa/organizativa con datos ficticios deterministas (fecha de referencia 2026-12-18). No sustituye orientación profesional, de laboratorio, académica u oficial; verifica entradas y conclusiones de forma independiente. Sin red externa, cuentas ni telemetría.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).

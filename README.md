[Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 1038 — Solar Energy Guardian

![logo](assets/logo.svg)

> Spot shading, soiling, inverter and storm risks early.

## What it does

A preventive risk matrix for an installed system: shading, days since cleaning, inverter age, storms per year and grounding become traffic-light levels, an overall risk score, an estimated production loss and concrete prevention actions.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Deterministic demo

```console
$ ./bin/ara1038 demo
{
  "agent": "ara1038",
  "input": {
    "shade_pct": 10,
    "days_since_cleaning": 90,
    "inverter_age_years": 4,
    "storms_per_year": 6,
    "grounded": "yes"
  },
  "reference_date": "2026-12-17",
  "result": {
    "overall_score": 36.3,
    "overall_level": "moderate",
    "shade_level": "moderate",
    "soiling_level": "moderate",
    "inverter_level": "moderate",
    "storm_level": "high",
    "grounding_level": "low",
    "estimated_loss_pct": 9.7,
    "actions": [
      "check_mounting_and_spd"
    ]
  }
}
```

## {
  "shade_pct": 10,
  "days_since_cleaning": 90,
  "inverter_age_years": 4,
  "storms_per_year": 6,
  "grounded": "yes"
}

`exemplo/exemplo.json`:

```json
{
  "shade_pct": 10,
  "days_since_cleaning": 90,
  "inverter_age_years": 4,
  "storms_per_year": 6,
  "grounded": "yes"
}
```

```console
$ ./bin/ara1038 assess exemplo/exemplo.json
```

## Run it

Local and private: the server binds only to `127.0.0.1:10380`, standard library only, zero dependencies, no network calls, no telemetry. The web UI is fully trilingual (English by default, Português and Español in the selector, preference saved in localStorage).

```console
$ make demo
$ make serve   # http://127.0.0.1:10380
$ ./bin/ara1038 --version
$ ./bin/ara1038 grafico assets/grafico.svg
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1038","porta":10380}` · `GET /api/demo` · `POST /api/assess` with the example JSON below.

## Tests

`make check` runs the test suite (including trilingual dictionary/README checks), verifies `assets/grafico.svg` byte-for-byte against the `grafico` command, and runs the demo and the main command on the example.

```console
$ make check
```

## Privacy

Everything runs on your machine. Inputs are processed locally and never sent anywhere.

## Preventive checklist, not an electrical inspection. Anything involving wiring, grounding or the inverter must be done by a qualified electrician; never open energized equipment.

Preventive checklist, not an electrical inspection. Anything involving wiring, grounding or the inverter must be done by a qualified electrician; never open energized equipment.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).

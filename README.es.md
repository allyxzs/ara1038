[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

# ARA 1038 — Guardián de Energía Solar

![logo](assets/logo.svg)

> Detecta temprano riesgos de sombra, suciedad, inversor y tormenta.

## Qué hace

Una matriz preventiva de riesgos para un sistema instalado: sombreado, días desde la limpieza, edad del inversor, tormentas por año y puesta a tierra se convierten en niveles de semáforo, una puntuación general de riesgo, pérdida estimada de producción y acciones concretas de prevención.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demostración determinista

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

## Cómo ejecutarlo

Local y privado: el servidor escucha solo en `127.0.0.1:10380`, solo biblioteca estándar, cero dependencias, sin llamadas de red, sin telemetría. La interfaz web es totalmente trilingüe (inglés por defecto, portugués y español en el selector, preferencia guardada en localStorage).

```console
$ make demo
$ make serve   # http://127.0.0.1:10380
$ ./bin/ara1038 --version
$ ./bin/ara1038 grafico assets/grafico.svg
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1038","porta":10380}` · `GET /api/demo` · `POST /api/assess` con el JSON de ejemplo siguiente.

## Pruebas

`make check` ejecuta la suite de pruebas (incluida la verificación trilingüe de diccionarios/README), comprueba `assets/grafico.svg` byte a byte contra el comando `grafico` y ejecuta la demo y el comando principal con el ejemplo.

```console
$ make check
```

## Privacidad

Todo se ejecuta en tu máquina. Las entradas se procesan localmente y nunca se envían a ningún sitio.

## Lista preventiva, no una inspección eléctrica. Todo trabajo en cableado, puesta a tierra o inversor debe hacerlo un electricista calificado; nunca abras equipos energizados.

Lista preventiva, no una inspección eléctrica. Todo trabajo en cableado, puesta a tierra o inversor debe hacerlo un electricista calificado; nunca abras equipos energizados.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).

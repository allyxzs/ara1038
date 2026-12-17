[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 1038 — Guardião de Energia Solar

![logo](assets/logo.svg)

> Detecte cedo riscos de sombra, sujeira, inversor e tempestade.

## O que faz

Uma matriz preventiva de riscos para um sistema instalado: sombreamento, dias desde a limpeza, idade do inversor, tempestades por ano e aterramento viram níveis de semáforo, um escore geral de risco, perda estimada de produção e ações concretas de prevenção.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demonstração determinística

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

## Como rodar

Local e privado: o servidor escuta só em `127.0.0.1:10380`, só biblioteca padrão, zero dependências, sem chamadas de rede, sem telemetria. A interface web é totalmente trilíngue (inglês por padrão, português e espanhol no seletor, preferência salva em localStorage).

```console
$ make demo
$ make serve   # http://127.0.0.1:10380
$ ./bin/ara1038 --version
$ ./bin/ara1038 grafico assets/grafico.svg
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1038","porta":10380}` · `GET /api/demo` · `POST /api/assess` com o JSON de exemplo abaixo.

## Testes

`make check` roda a suíte de testes (incluindo conferência trilíngue de dicionários/READMEs), verifica `assets/grafico.svg` byte a byte contra o comando `grafico` e executa a demo e o comando principal no exemplo.

```console
$ make check
```

## Privacidade

Tudo roda na sua máquina. As entradas são processadas localmente e nunca enviadas para lugar nenhum.

## Checklist preventivo, não uma inspeção elétrica. Qualquer serviço em fiação, aterramento ou inversor deve ser feito por eletricista qualificado; nunca abra equipamento energizado.

Checklist preventivo, não uma inspeção elétrica. Qualquer serviço em fiação, aterramento ou inversor deve ser feito por eletricista qualificado; nunca abra equipamento energizado.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).

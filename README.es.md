# AI Music Futures Notebook · ARA 2092

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Compone con IA, mantén los derechos claros.**

Un cuaderno local que evalúa cada pista de un proyecto musical asistido por IA en originalidad, riesgo de derechos y preparación en vivo, señalando samples sin liberar, alta participación de IA (divulgación) y canciones poco ensayadas antes de la noche del lanzamiento.

![print](assets/print.png)

## Qué hace

- Originalidad por pista según participación de IA y ediciones humanas
- Riesgo de derechos con alertas de sample sin liberar y divulgación
- Preparación en vivo por minutos ensayados
- Demo determinística y gráfico SVG generado por el propio código
- Interfaz trilingüe (EN/PT/ES), panel oscuro de ondas de partitura

## Demo y ejemplo

```bash
./bin/ara2092 demo
./bin/ara2092 analyze exemplo/projeto.json
./bin/ara2092 grafico assets/grafico.svg
./bin/ara2092 serve   # http://127.0.0.1:20920
```

La demo fija sin conexión analiza cuatro pistas ficticias (Neon Requiem, Glass Choir, Paper Drums, Solar Etude) (nota de la demo: **69.0**).

```json
{
  "tracks": [
    {
      "title": "Neon Requiem",
      "aiShare": 55,
      "humanEdits": 18,
      "samplesCleared": true,
      "liveMinutes": 42
    },
    {
      "title": "Glass Choir",
      "aiShare": 80,
      "humanEdits": 6,
      "samplesCleared": false,
      "liveMinutes": 20
    }
  ]
}
```

![grafico](assets/grafico.svg)

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2092","porta":20920}`
- `GET /api/demo`
- `POST /api/analyze` — cuerpo `{"tracks":[...]}` → nota del proyecto, ítems por pista y alertas

## Cómo ejecutar

Go 1.22+, solo biblioteca estándar. El lanzador compila en el primer uso.

```bash
make check
make serve
```

## Pruebas

`make check` ejecuta `go vet`, la suite Go (matemática del núcleo, validación, API HTTP, paridad de claves i18n, enlaces de los README), regenera el gráfico y lo compara, y ejecuta demo + análisis del ejemplo.

## Privacidad

Escucha solo en 127.0.0.1:20920. Sin red externa, telemetría ni cuentas; el JSON del proyecto nunca sale de la máquina.

## Límites honestos

Las notas son una heurística transparente de cuaderno, no una liberación de derechos, cálculo de regalías ni opinión legal. La licencia de samples, las reglas de divulgación de IA y los requisitos de las sociedades de gestión varían por país y plataforma: confírmalo con un profesional calificado y la sociedad pertinente antes de publicar.

## Licencia

MIT © 2026 allyxzs

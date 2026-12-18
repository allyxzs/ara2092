# AI Music Futures Notebook · ARA 2092

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Componha com IA, mantenha os direitos claros.**

Um caderno local que avalia cada faixa de um projeto musical assistido por IA em originalidade, risco de direitos e preparo ao vivo, sinalizando samples não liberados, alta participação de IA (divulgação) e músicas pouco ensaiadas antes da noite do lançamento.

![print](assets/print.png)

## O que faz

- Originalidade por faixa a partir da participação de IA e edições humanas
- Risco de direitos com alertas de sample não liberado e divulgação
- Preparo ao vivo pelos minutos ensaiados
- Demo determinística e gráfico SVG gerado pelo próprio código
- Interface trilíngue (EN/PT/ES), painel escuro de ondas de partitura

## Demo e exemplo

```bash
./bin/ara2092 demo
./bin/ara2092 analyze exemplo/projeto.json
./bin/ara2092 grafico assets/grafico.svg
./bin/ara2092 serve   # http://127.0.0.1:20920
```

A demo fixa offline analisa quatro faixas fictícias (Neon Requiem, Glass Choir, Paper Drums, Solar Etude) (nota da demo: **69.0**).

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
- `POST /api/analyze` — corpo `{"tracks":[...]}` → nota do projeto, itens por faixa e alertas

## Como rodar

Go 1.22+, só biblioteca padrão. O lançador compila no primeiro uso.

```bash
make check
make serve
```

## Testes

`make check` roda `go vet`, a suíte Go (matemática do núcleo, validação, API HTTP, paridade de chaves i18n, links dos READMEs), regenera o gráfico e compara, e executa demo + análise do exemplo.

## Privacidade

Escuta só em 127.0.0.1:20920. Sem rede externa, telemetria ou contas; o JSON do projeto nunca sai da máquina.

## Limites honestos

As notas são uma heurística transparente de caderno, não liberação de direitos, cálculo de royalties nem parecer jurídico. Licenciamento de samples, regras de divulgação de IA e exigências de sociedades arrecadadoras variam por país e plataforma — confirme com profissional qualificado e a sociedade relevante antes de lançar.

## Licença

MIT © 2026 allyxzs

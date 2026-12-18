# ara1944 · Brazilian Regional Cuisine Atlas

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Cinco regiões, quinze pratos-assinatura, um mapa saboroso do Brasil.**

## O que faz

Explora um atlas fixo de pratos regionais brasileiros: escolha região, porções, tolerância a pimenta e tempo disponível, e ele monta um cardápio de pratos-assinatura com ingredientes, tempo total e estimativa de custo de ingredientes.

## Demo (determinística, offline)

```bash
./bin/ara1944 demo
./bin/ara1944 atlas exemplo/atlas.json
```

```json
{
  "region": "northeast",
  "dishes": "baião de dois, moqueca baiana",
  "dishes_count": 2,
  "signature_ingredients": "green beans, queijo coalho; dendê oil, coconut milk",
  "shopping": "baião de dois: rice, green beans, queijo coalho, dried meat | moqueca baiana: fish, coconut milk, dendê oil, peppers, tomato, coriander",
  "total_minutes": 130,
  "est_cost_total": 124,
  "cost_per_serving": 31,
  "heat_peak": 1,
  "warnings": [
    "heat_adjust",
    "regional_sourcing"
  ]
}
```

![Captura de tela](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1944 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1944 serve        # http://127.0.0.1:19440
./bin/ara1944 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês por padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1944","porta":19440}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/atlas` | cálculo principal, corpo JSON como `exemplo/atlas.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos centrais, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

Pratos, tempos e custos são um atlas fixo e simplificado, não uma autoridade sobre a cozinha regional brasileira; receitas variam muito e alguns ingredientes exigem origem e preparo cuidadosos (por exemplo tucupi e maniçoba). Siga receitas confiáveis por segurança.

## Licença

MIT — veja [LICENSE](LICENSE). Parte da família ARA (allyxzs).

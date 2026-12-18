# ara1944 · Brazilian Regional Cuisine Atlas

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Cinco regiones, quince platos insignia, un mapa sabroso de Brasil.**

## Qué hace

Explora un atlas fijo de platos regionales brasileños: elige región, porciones, tolerancia al picante y tiempo, y arma un menú de platos insignia con ingredientes, tiempo total y costo estimado.

## Demo (determinista, sin conexión)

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

![Captura de pantalla](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1944 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1944 serve        # http://127.0.0.1:19440
./bin/ara1944 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1944","porta":19440}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/atlas` | cálculo principal, cuerpo JSON como `exemplo/atlas.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos centrales, validación, determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Platos, tiempos y costos son un atlas fijo y simplificado, no una autoridad sobre la cocina regional brasileña; las recetas varían mucho y algunos ingredientes exigen origen y preparación cuidadosos (por ejemplo tucupí y maniçoba). Sigue recetas confiables por seguridad.

## Licencia

MIT — ver [LICENSE](LICENSE). Parte de la familia ARA (allyxzs).

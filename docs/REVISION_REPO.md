# Revisión de MAS-MadridBusTwin (commit bbfb481, v1.3.0)

## Alcance
- Leídos: documentación, configuración (mensajes, reactores, solución, despliegue) y el núcleo del plugin de tráfico/ML. El gateway, el visor, las herramientas y el plugin de buses, solo por partes. No es una auditoría línea a línea.
- Tests con `-race`: **pasan** en `tools` y en `bindu-traffic-graph-plugin`. Con Go 1.24 (el repo pide 1.26) y un SDK de Bindu simulado.
- **No ejecutados:** tests de `bindu-madridbus-plugin` (necesitan el SDK real), E2E, `--dry-run`, auditorías de Bindu. No hay datos, así que no se ha visto el visor funcionando.

## Crítico (afecta a lo que dice el artículo sobre ML)

### 1. Las etiquetas de entrenamiento no miden retraso
`bindu-traffic-graph-plugin/main.go`, `recordArrivalObservation`:
`obsDelay = estimate_arrive_sec - pred.ScheduledETASec`, recortado a >= 0.
- `estimate_arrive_sec` = segundos hasta que un bus llega a una parada.
- `ScheduledETASec` = duración programada del recorrido **completo** hasta la última parada.
Con un recorrido de 2.700 s, llegadas a 60, 600 o 1.800 s dan etiqueta 0. El residuo queda en `-BPR`: al reentrenar, el modelo aprende a anular la física.
Además, `estimate_arrive_sec` es una estimación (o el horario interpolado sin credenciales), no una llegada observada.
**Arreglo:** guardar la hora de llegada real por vehículo y parada y compararla con la hora programada de esa misma parada.

### 2. Escalas distintas entre entrenamiento y predicción
El prior sintético (`ml_trainer.go`, `generateBootstrapSamples`) usa cargas de **0 a 1**. En producción (`graph_engine.go`) van de **0 a 100**; `delta_carga_15m` igual.
Comprobado ejecutando el modelo: con carga 5, 20, 50 o 90 la corrección es la misma (50 s).
**Arreglo:** generar el prior en 0–100, ajustar sus umbrales y su término BPR, y regenerar `delay_ml_model.json`. Añadir un test de sensibilidad a la carga.

### 3. La mejora BPR vs GBDT del arranque es circular
En `prior_only` la validación usa datos generados por la misma fórmula sintética. Sale un 83 % de mejora que no dice nada del mundo real. No lo publiques.

## Importante para publicar el repositorio
- No hay fichero `LICENSE`.
- No compila fuera de tu máquina: `go.mod` apunta a `/home/dtorreci/.bindu/...` y hay rutas por defecto `/home/dtorreci/...`. Conviene documentar que hace falta Bindu.
- Las métricas ML se emiten al entrenar o migrar el modelo, no en cada ciclo.
- Las predicciones son por línea y sentido (`EMT-CORRIDOR-*`), no por autobús.

## Documentación desactualizada
- `docs/ARCHITECTURE.md`: título "17-Feature Vector" (son 19) y diagrama con "6 CEL Reactors" (son 7).
- `deploy_mas_solution.sh`: mensaje final "v1.2.0" y "6 views" (son v1.3.0 y 7).

## Cambios en el artículo y por qué
| Texto original | Motivo |
|---|---|
| "se reentrena, se autoevalúa y se vigila él solo" | Ver puntos 1–3 |
| "tiempos reales de parada" | Sin credenciales salen del horario interpolado |
| "100 % autocontenida" | Depende de OpenFreeMap, EMT e Informo |
| "3,42 MB de heap" | El informe lo atribuye al motor de Bindu, no a esta aplicación |
| "0,10 µs por evento" | Es una sonda de evaluación CEL, no el proceso completo |
| "conformidad 6/6 ISO/IEC" | Auditoría automática centrada en la plataforma; no es una certificación |

## Sin poder comprobar desde el repo
- Las cifras de edificios, tiles, líneas y paradas (los datos no están en git).
- "4 h 27 min, 6 conversaciones, 3 días": git muestra commits el 11 y 12 de diciembre. Se mantiene como dato tuyo.

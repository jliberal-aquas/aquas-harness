# Las definiciones y el backlog son JSON validado, y nada arranca sin pruebas escritas

Cada initiative vive en `product/work/initiatives/<initiative-id>/initiative.json` y cada feature en `features/<feature-id>/feature.json`, que contiene sus slices. El backlog vive en `product/work/backlog.json` y guarda solo filas abiertas; las cerradas pasan a `backlog-archive.json`. Todos se validan con schema (`initiative`, `feature`, `backlog`). Se decidió así para que «todo se define antes» sea una regla que el código hace cumplir, y para que el backlog cargado en contexto no crezca con historia.

## Status

accepted (2026-11-29, turno `20261129-022738`; sin implementar)

## Consequences

- Una feature no valida sin al menos una prueba integral, ni con un slice sin criterios de aceptación y pruebas escritas.
- `feature.json` declara `depends_on` con las features de las que depende.
- Cada fila lleva `id`, `type`, `initiative`, `feature`, `slice`, `created_at`, `priority`, `status` y `paths`. `status` es `pending`, `in_progress`, `paused`, `done` o `cancelled`.
- Una fila `inbox` lleva vacíos `initiative`, `feature` y `slice`; `paused` exige `pause_reason`; un `bug` exige el slice que corrige.

# Diseño T1 · AQUAS Driven Development (ADR 0011 a 0017)

Guía única para T2 (schemas y Go) y T3 (roles, skills y canon), y base para T4 (docs). Todo nombre técnico en inglés; prosa, comentarios y mensajes en castellano.

## 0. Decisiones de base

| Tema | Decisión | Porqué |
|---|---|---|
| Reglas condicionales de fila (inbox vacío, paused exige motivo, bug exige slice) | **JSON Schema** (`backlog.schema.json`) | Una sola fuente; Go no las duplica: `aquas backlog` valida contra el schema antes de escribir y rechaza. |
| A lo sumo una fila `in_progress` | **JSON Schema** (`contains` + `minContains: 0` + `maxContains: 1`) **y** Go (`ErrBusy` en `start`) | El schema cubre AC2 y detecta ediciones a mano; Go da el error claro de AC5. Verificado con `santhosh-tekuri/jsonschema/v6`: dos `in_progress` → «max 1 items required to match contains schema, but matched 2 items». Sin `minContains: 0`, un backlog sin fila en curso fallaría (el valor por defecto es 1). |
| Orden, salto por dependencias, certificación automática, transiciones | **Go** (`tools/internal/backlog`) | Un schema no ordena ni recorre grafos (ADR 0015). |
| Identidad de initiative y feature | El **nombre de su carpeta** (slug `^[a-z0-9]+(-[a-z0-9]+)*$`); `initiative.json` y `feature.json` no llevan campo `id` | Quita la pieza «id ≠ carpeta». |
| Ids de feature | Únicos en todo `product/work/initiatives/`; `depends_on` lista ids de feature | `depends_on` se resuelve sin rutas; Go rechaza ids duplicados. |
| Id de fila del backlog | Entero desde 1; nuevo id = 1 + máximo de `backlog.json` ∪ `backlog-archive.json` | Se escribe en la terminal (`aquas backlog start 7`) sin prefijo ambiguo con `bug`. |
| `created_at` | `AAAA-MM-DDTHH:MM:SSZ` UTC, mismo patrón que `raw.schema.json` | Orden lexicográfico = orden temporal. |
| Raíz de `aquas backlog` | `-root` = raíz del repositorio: de ahí salen los schemas (`canon.Merged`) y los datos (`product/work/...`) | Igual que `validate`. |
| Contratos en `atlas.json` | **No** se agregan `feature` ni `initiative` a `contracts` | `aquas compile` falla si un contrato del atlas no tiene schema; T3 correría antes que T2. Las skills nombran el schema y su validación. |

Fuera de pedido (no se hace): `aquas backlog need <id>` que arme el need de forma determinista; crear la fila `certification` también al cancelar el último slice; comprobar que el `slice` de una fila exista en `feature.json`.

## 1. Archivos de datos (`product/work/`)

```
product/work/
  backlog.json                 filas abiertas (pending, in_progress, paused); arreglo JSON
  backlog-archive.json         filas cerradas (done, cancelled); arreglo JSON
  needs/<row-id>.json          el need que el human-gate arma para la fila en curso
  initiatives/<initiative-id>/initiative.json
  initiatives/<initiative-id>/features/<feature-id>/feature.json
```

Archivo ausente = backlog vacío. Formato de escritura: `json.MarshalIndent(rows, "", "  ")` + `"\n"`; vacío se escribe `[]`.

Ejemplo de `backlog.json`:

```json
[
  {
    "id": 3,
    "type": "slice",
    "initiative": "aquas-driven-development",
    "feature": "backlog",
    "slice": "S2",
    "created_at": "2026-11-29T03:10:00Z",
    "priority": 1,
    "status": "in_progress",
    "paths": [
      "product/work/initiatives/aquas-driven-development/features/backlog/feature.json",
      "product/work/turns/20261129-022738/turn.json"
    ]
  },
  {
    "id": 4,
    "type": "inbox",
    "initiative": "",
    "feature": "",
    "slice": "",
    "created_at": "2026-11-29T03:20:00Z",
    "priority": 2,
    "status": "pending",
    "paths": ["product/work/turns/20261129-032000/turn.json"]
  }
]
```

## 2. Schemas (T2) en `.aquas-governance/config/contracts/`

No hay registro aparte: `aquas validate` reconoce todo `<tipo>.schema.json` de las capas. Las referencias entre schemas usan el `$id` común (`https://schemas.aquas.local/contracts/`); los punteros JSON (`need.schema.json#/properties/turn_path`) funcionan (verificado).

### 2.1 `initiative.schema.json` (nuevo)

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://schemas.aquas.local/contracts/initiative.schema.json",
  "title": "initiative",
  "description": "Definición de una initiative de AQUAS Driven Development. Vive en product/work/initiatives/<initiative-id>/initiative.json; su id es el nombre de la carpeta.",
  "type": "object",
  "additionalProperties": false,
  "required": ["goal", "capability"],
  "properties": {
    "goal": { "type": "string", "minLength": 1 },
    "capability": {
      "description": "Página de la capacidad de esta initiative en docs/.",
      "type": "string",
      "pattern": "^docs/[a-z0-9]+(-[a-z0-9]+)*/README\\.md$"
    }
  },
  "$defs": {
    "id": { "type": "string", "pattern": "^[a-z0-9]+(-[a-z0-9]+)*$" }
  }
}
```

### 2.2 `feature.schema.json` (nuevo)

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://schemas.aquas.local/contracts/feature.schema.json",
  "title": "feature",
  "description": "Definición de una feature: diseño del architect, pruebas integrales, dependencias y slices. Vive en product/work/initiatives/<initiative-id>/features/<feature-id>/feature.json; su id es el nombre de la carpeta.",
  "type": "object",
  "additionalProperties": false,
  "required": ["goal", "design", "depends_on", "integration_tests", "slices"],
  "properties": {
    "goal": { "type": "string", "minLength": 1 },
    "design": { "type": "string", "minLength": 1, "description": "Diseño del architect y partición en slices, aprobados por el humano antes del primer slice." },
    "depends_on": { "type": "array", "uniqueItems": true, "items": { "$ref": "initiative.schema.json#/$defs/id" } },
    "integration_tests": { "type": "array", "minItems": 1, "items": { "type": "string", "minLength": 1 }, "description": "Comandos o pruebas que certifican la feature completa." },
    "slices": { "type": "array", "minItems": 1, "items": { "$ref": "#/$defs/slice" } }
  },
  "$defs": {
    "slice_id": { "type": "string", "pattern": "^S[0-9]+$" },
    "slice": {
      "type": "object",
      "additionalProperties": false,
      "required": ["id", "turn_path", "goal", "scope_in", "scope_out", "acceptance_criteria", "tests"],
      "properties": {
        "id": { "$ref": "#/$defs/slice_id" },
        "turn_path": { "$ref": "need.schema.json#/properties/turn_path" },
        "goal": { "type": "string", "minLength": 1 },
        "scope_in": { "type": "array", "minItems": 1, "items": { "type": "string", "minLength": 1 } },
        "scope_out": { "type": "array", "items": { "type": "string", "minLength": 1 } },
        "acceptance_criteria": { "type": "array", "minItems": 1, "items": { "$ref": "need.schema.json#/properties/acceptance_criteria/items" } },
        "tests": { "type": "array", "minItems": 1, "items": { "type": "string", "minLength": 1 }, "description": "Pruebas escritas antes de implementar: nombre de la prueba o comando." }
      }
    }
  }
}
```

El slice trae exactamente los campos de un `need` (`turn_path`, `goal`, `scope_in`, `scope_out`, `acceptance_criteria`) para que el need del slice sea una copia, sin redactar (ADR 0013). `turn_path` va por slice porque un cambio de alcance agrega slices desde otro turno.

### 2.3 `backlog.schema.json` (nuevo; vale para `backlog.json` y `backlog-archive.json`)

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://schemas.aquas.local/contracts/backlog.schema.json",
  "title": "backlog",
  "description": "Filas del backlog de AQUAS Driven Development. backlog.json guarda las abiertas y backlog-archive.json las cerradas. Solo aquas backlog los escribe.",
  "type": "array",
  "items": { "$ref": "#/$defs/item" },
  "contains": { "type": "object", "properties": { "status": { "const": "in_progress" } }, "required": ["status"] },
  "minContains": 0,
  "maxContains": 1,
  "$defs": {
    "item": {
      "type": "object",
      "additionalProperties": false,
      "required": ["id", "type", "initiative", "feature", "slice", "created_at", "priority", "status", "paths"],
      "properties": {
        "id": { "type": "integer", "minimum": 1 },
        "type": { "enum": ["bug", "inbox", "certification", "slice"] },
        "initiative": { "type": "string" },
        "feature": { "type": "string" },
        "slice": { "type": "string" },
        "created_at": { "type": "string", "pattern": "^\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}Z$" },
        "priority": { "type": "integer", "minimum": 1, "description": "1 es la más alta." },
        "status": { "enum": ["pending", "in_progress", "paused", "done", "cancelled"] },
        "paths": { "type": "array", "minItems": 1, "items": { "type": "string", "minLength": 1 } },
        "pause_reason": { "type": "string", "minLength": 1 }
      },
      "allOf": [
        {
          "if": { "properties": { "type": { "const": "inbox" } }, "required": ["type"] },
          "then": { "properties": { "initiative": { "const": "" }, "feature": { "const": "" }, "slice": { "const": "" } } },
          "else": { "properties": { "initiative": { "$ref": "initiative.schema.json#/$defs/id" }, "feature": { "$ref": "initiative.schema.json#/$defs/id" } } }
        },
        {
          "if": { "properties": { "type": { "enum": ["slice", "bug"] } }, "required": ["type"] },
          "then": { "properties": { "slice": { "$ref": "feature.schema.json#/$defs/slice_id" } } }
        },
        {
          "if": { "properties": { "type": { "const": "certification" } }, "required": ["type"] },
          "then": { "properties": { "slice": { "const": "" } } }
        },
        {
          "if": { "properties": { "status": { "const": "paused" } }, "required": ["status"] },
          "then": { "required": ["pause_reason"] }
        }
      ]
    }
  }
}
```

### 2.4 `turn.schema.json` (cambio)

- `properties.status`: `"enum": ["refining", "ready"]`; `description`: «refining: aún hay preguntas abiertas o la necesidad espera en el inbox del backlog. ready: el refinamiento terminó; trae el need (turnos anteriores a AQUAS Driven Development) o outputs (rutas de initiative.json y feature.json que produjo).»
- Nueva propiedad:
  ```json
  "outputs": {
    "description": "Rutas de initiative.json y feature.json que escribió el refinamiento.",
    "type": "array",
    "minItems": 1,
    "items": { "type": "string", "pattern": "^product/work/initiatives/[a-z0-9]+(-[a-z0-9]+)*/(initiative\\.json|features/[a-z0-9]+(-[a-z0-9]+)*/feature\\.json)$" }
  }
  ```
- Regla `ready` en `allOf[0]`: `"then": { "anyOf": [ { "required": ["need"] }, { "required": ["outputs"] } ] }`. El error de un `ready` sin ninguno sigue nombrando `need` (verificado: «missing property 'need'» y «missing property 'outputs'»), así que el caso existente «turn ready without need» de `validate_test.go` sigue pasando.
- `description` raíz: cambiar «una necesidad, su refinamiento y la respuesta final» por «una necesidad, su refinamiento, lo que produjo y la respuesta final».

### 2.5 `need.schema.json` (cambio)

Dos propiedades opcionales y una dependencia:

```json
"feature_path": { "type": "string", "pattern": "^product/work/initiatives/[a-z0-9]+(-[a-z0-9]+)*/features/[a-z0-9]+(-[a-z0-9]+)*/feature\\.json$", "description": "feature.json de la fila en curso: con slice_id, un slice o un bug; sin slice_id, una certification." },
"slice_id": { "$ref": "feature.schema.json#/$defs/slice_id" }
```
y en la raíz: `"dependentRequired": { "slice_id": ["feature_path"] }`.

## 3. Go (T2)

### 3.1 Archivos

| Archivo | Qué cambia |
|---|---|
| `tools/internal/backlog/backlog.go` (nuevo) | Núcleo en memoria: tipos, orden, transiciones, certificación. Sin disco. |
| `tools/internal/backlog/io.go` (nuevo) | Borde: leer y escribir los dos archivos, descubrir features, validar contra schemas. Funciones exportadas que usa `main`. |
| `tools/internal/backlog/backlog_test.go` (nuevo) | AC4, AC5, AC6, AC7 (núcleo) en memoria. |
| `tools/internal/backlog/io_test.go` (nuevo) | AC7 (mover al archivo) y AC8 sobre `t.TempDir()`. |
| `tools/cmd/aquas/main.go` | Subcomando `backlog`; ayuda; extraer `loadSchemas`. |
| `tools/cmd/aquas/main_test.go` | Casos de código de salida de `backlog`. |
| `tools/internal/contract/validate.go` | Solo el comentario del paquete: agregar `initiative, feature, backlog` a la lista de tipos. |
| `tools/internal/contract/validate_test.go` | Casos de AC2 y AC3. |

### 3.2 `backlog.go` · núcleo

```go
// Package backlog ordena y hace cumplir el backlog de AQUAS Driven Development:
// un solo ítem en curso, orden por tipo, priority y created_at, salto por
// dependencias sin certificar y fila certification automática.
package backlog

// Item es una fila de backlog.json o backlog-archive.json.
type Item struct {
	ID          int      `json:"id"`
	Type        string   `json:"type"`
	Initiative  string   `json:"initiative"`
	Feature     string   `json:"feature"`
	Slice       string   `json:"slice"`
	CreatedAt   string   `json:"created_at"`
	Priority    int      `json:"priority"`
	Status      string   `json:"status"`
	Paths       []string `json:"paths"`
	PauseReason string   `json:"pause_reason,omitempty"`
}
```

Constantes sin exportar: `typeBug = "bug"`, `typeInbox = "inbox"`, `typeCertification = "certification"`, `typeSlice = "slice"`; `statusPending`, `statusInProgress`, `statusPaused`, `statusDone`, `statusCancelled`. Rango de tipo: `typeRank = map[string]int{bug: 0, inbox: 1, certification: 2, slice: 3}`.

```go
// feature es lo que el núcleo necesita de un feature.json.
type feature struct {
	path      string   // ruta desde la raíz, con «/»
	dependsOn []string
}

// state es el backlog en memoria.
type state struct {
	open     []Item             // backlog.json
	archive  []Item             // backlog-archive.json
	features map[string]feature // por id de feature
}
```

Errores (todos envuelven `ErrRejected`, para que `main` salga con 1; cada uno es centinela para `errors.Is` en las pruebas):

```go
var ErrRejected = errors.New("rechazado")
var (
	ErrNotFound            = fmt.Errorf("%w: no hay fila abierta con ese id", ErrRejected)
	ErrBusy                = fmt.Errorf("%w: ya hay un ítem en curso", ErrRejected)
	ErrOutOfOrder          = fmt.Errorf("%w: no es el siguiente ítem del backlog", ErrRejected)
	ErrNoReason            = fmt.Errorf("%w: pausar exige un motivo", ErrRejected)
	ErrNotInProgress       = fmt.Errorf("%w: la fila no está en curso", ErrRejected)
	ErrManualCertification = fmt.Errorf("%w: la fila certification la crea aquas backlog al cerrar el último slice o bug de una feature", ErrRejected)
	ErrUnknownFeature      = fmt.Errorf("%w: la feature no tiene feature.json", ErrRejected)
	ErrDuplicateFeature    = fmt.Errorf("%w: dos initiatives tienen una feature con el mismo id", ErrRejected)
	ErrInvalidFeature      = fmt.Errorf("%w: feature.json no cumple el schema feature", ErrRejected)
	ErrInvalidBacklog      = fmt.Errorf("%w: el backlog no cumple el schema backlog", ErrRejected)
)
```
Al devolverlos, agregar contexto con `%w`: p. ej. `fmt.Errorf("%w: fila %d (en curso: %d)", ErrBusy, id, cur.ID)`, `fmt.Errorf("%w: el siguiente es %d, no %d", ErrOutOfOrder, nx.ID, id)`.

Métodos sin exportar sobre `*state` (receptor `s`):

| Método | Regla |
|---|---|
| `compare(a, b Item) int` (función) | `cmp.Or(cmp.Compare(rank[a.Type], rank[b.Type]), cmp.Compare(a.Priority, b.Priority), strings.Compare(a.CreatedAt, b.CreatedAt), cmp.Compare(a.ID, b.ID))`. El id final solo desempata para que el orden sea siempre el mismo. |
| `certified(f string) bool` | `true` si `archive` tiene una fila `type == certification`, `feature == f`, `status == done`, **y** `open` no tiene ninguna fila con `feature == f`. Sin campo de estado aparte. |
| `blocked(it Item) (bool, error)` | Solo para `slice` y `bug`: `ErrUnknownFeature` si `it.Feature` no está en `features`; `true` si alguna feature de `dependsOn` no está `certified` (solo dependencias directas, como dice el need; una id inexistente cuenta como no certificada). |
| `next() (Item, bool, error)` | Candidatas: filas de `open` con `status == pending` (las `paused` y la `in_progress` no compiten). Ordena con `compare` (`slices.SortStableFunc` sobre una copia), devuelve la primera que no esté `blocked`. `false` si no hay ninguna. |
| `start(id int) error` | `ErrNotFound` si no está en `open`. `ErrBusy` si hay otra (o esa misma) fila `in_progress`. Si la fila está `paused`, se reanuda sin mirar el orden. Si está `pending`, debe ser la que devuelve `next()`; si no, `ErrOutOfOrder`. Efecto: `status = in_progress`, `PauseReason = ""`. |
| `pause(id int, reason string) error` | `ErrNoReason` si `strings.TrimSpace(reason) == ""`. `ErrNotFound`. `ErrNotInProgress` si no está en curso. Efecto: `status = paused`, `PauseReason = reason`. Libera el lugar: otra fila puede arrancar. |
| `cancel(id int) error` | Cualquier fila de `open`; `ErrNotFound` si no está. Efecto: `status = cancelled`, se quita de `open` y se agrega al final de `archive`. No crea certification. |
| `done(id int, now string) (*Item, error)` | `ErrNotFound`; `ErrNotInProgress` si no está en curso. Efecto: `status = done`, se mueve a `archive`. Luego, si la fila era `slice` o `bug` y `open` ya no tiene **ninguna** fila de esa feature (ni slice, ni bug, ni certification pendiente), crea y agrega a `open` la fila certification y la devuelve; si no, `nil`. |
| `add(it Item, now string) (Item, error)` | `ErrManualCertification` si `it.Type == certification`. Asigna `ID = newID()`, `Status = pending`, `CreatedAt = now`, quita `PauseReason`. Para `slice` y `bug` pone `featurePath(it.Initiative, it.Feature)` como primera ruta de `Paths` (si no estaba). Agrega a `open`. Las reglas de campos (inbox vacío, bug con slice, priority ≥ 1, paths ≥ 1) las rechaza el schema al guardar. |
| `newID() int` | 1 + máximo id de `open` ∪ `archive` (1 si ambos vacíos). |
| `dependents(f string) []string` | Recorrido en anchura sobre el grafo inverso de `depends_on` de todas las `features`, con conjunto de visitados (protege de ciclos); devuelve los ids alcanzados, sin `f`, ordenados con `slices.Sort`. Recorre también a través de features no certificadas. |
| `certificationPaths(f string) []string` | `[features[f].path]` + `features[d].path` por cada `d` de `dependents(f)` con `certified(d)`, en ese orden. Se calcula después de mover la fila cerrada al archivo. |

Fila certification creada por `done`: `Type = certification`, `Initiative`/`Feature` = los de la fila cerrada, `Slice = ""`, `Priority` = la de la fila cerrada, `Status = pending`, `CreatedAt = now`, `ID = newID()`, `Paths = certificationPaths(feature)`. La misma regla cubre la recertificación tras un bug (ADR 0016): cerrar el último bug abierto de una feature ya certificada la vuelve a crear.

### 3.3 `io.go` · borde

```go
const (
	File          = "product/work/backlog.json"
	ArchiveFile   = "product/work/backlog-archive.json"
	featureGlob   = "product/work/initiatives/*/features/*/feature.json"
)

// featurePath devuelve la ruta del feature.json de una feature.
func featurePath(initiative, feature string) string

// load lee y valida (schema backlog) los dos archivos y descubre las features.
func load(root *os.Root, schemas map[string][]byte) (*state, error)

// save valida open y archive contra el schema backlog y escribe los dos archivos
// (primero el archivo, después backlog.json), cada uno con temporal y Rename.
func (s *state) save(root *os.Root, schemas map[string][]byte) error

// Funciones exportadas: abren la raíz, cargan, aplican la regla y guardan.
func Add(rootPath string, schemas map[string][]byte, it Item, now string) (Item, error)
func Next(rootPath string, schemas map[string][]byte) (Item, bool, error)
func Start(rootPath string, schemas map[string][]byte, id int) error
func Pause(rootPath string, schemas map[string][]byte, id int, reason string) error
func Cancel(rootPath string, schemas map[string][]byte, id int) error
func Done(rootPath string, schemas map[string][]byte, id int, now string) (*Item, error)
```

Detalles:
- Abrir con `os.OpenRoot(rootPath)` y `defer root.Close()`, como `canon.Run` y `docs.Run`.
- Archivo ausente (`errors.Is(err, fs.ErrNotExist)`) = lista vacía. JSON inválido o que no cumple el schema → `fmt.Errorf("%w: %s: %v", ErrInvalidBacklog, name, err)`. Así una edición a mano que rompa el schema se rechaza en la siguiente operación.
- `load` descubre features con `fs.Glob(root.FS(), featureGlob)`. El id es el segmento de carpeta (`strings.Split(p, "/")[5]`). Si un id se repite → `ErrDuplicateFeature` con las dos rutas. De cada `feature.json` solo decodifica `{"depends_on": [...]}` (`encoding/json`); no lo valida contra el schema (eso es de `Add`).
- `Add`, antes de `s.add`, para `slice` y `bug`: lee `featurePath(...)`; si no existe → `fmt.Errorf("%w: %s", ErrUnknownFeature, path)`; si `contract.Validate(schemas, "feature", data)` falla → `fmt.Errorf("%w: %s: %v", ErrInvalidFeature, path, err)`. Nada se escribe si falla (AC8).
- `save` valida con `contract.Validate(schemas, "backlog", data)` cada archivo **antes** de escribir el primero; error → `ErrInvalidBacklog` con el detalle del schema. Escritura atómica: `MkdirAll("product/work")`, `WriteFile(name+".tmp")`, `Rename`, igual que `writeFileAtomic` de `tools/internal/canon/io.go` (copiar la función, son seis líneas; no exportarla desde canon).
- `Next` no escribe.
- `encoding/json` con `json.MarshalIndent(rows, "", "  ")`; para lista vacía usar `[]Item{}` (no `nil`), así se escribe `[]` y no `null`.

### 3.4 `main.go`

- Comentario del paquete y `usage`: agregar
  ```
  aquas backlog add [-root carpeta] -type <bug|inbox|slice> [-initiative id] [-feature id] [-slice id] -priority N [-path ruta]...
  aquas backlog next [-root carpeta]
  aquas backlog start [-root carpeta] <id>
  aquas backlog pause [-root carpeta] -reason <motivo> <id>
  aquas backlog cancel [-root carpeta] <id>
  aquas backlog done [-root carpeta] <id>
  ```
- `run`: `case args[0] == "backlog" && len(args) > 1: return backlogCmd(args[1], args[2:], stdout, stderr)`.
- Extraer de `validate` la función `loadSchemas(root string) (map[string][]byte, error)` (llama `canon.Merged` y filtra `contract.Dir`); `validate` y `backlogCmd` la usan.
- `backlogCmd(action string, args []string, stdout, stderr io.Writer) int`: un `flag.NewFlagSet("aquas backlog "+action, flag.ContinueOnError)` con `-root` (por defecto `"."`) y, según la acción, `-type`, `-initiative`, `-feature`, `-slice`, `-priority` (int), `-path` (repetible: tipo `pathList []string` con `String()` y `Set()`), `-reason`. El id es el único argumento posicional (`strconv.Atoi`; inválido → «id inválido %q», código 2). Acción desconocida → mensaje + `usage`, código 2.
- `now`: `time.Now().UTC().Format("2006-01-02T15:04:05Z")`.
- Códigos: 0 bien; 1 si `errors.Is(err, backlog.ErrRejected)` (stderr `rechazado: <err>`); 2 cualquier otro error (stderr `error: <err>`), igual que el resto del binario.
- Salidas en stdout:
  - add: `fila <id> agregada (<type>)`
  - next: la fila en JSON con sangría; si no hay: `ninguna fila disponible` (código 0)
  - start: `fila <id> en curso`
  - pause: `fila <id> en pausa: <motivo>`
  - cancel: `fila <id> cancelada y archivada`
  - done: `fila <id> terminada y archivada` y, si se creó, `fila <cid> agregada (certification de <feature>)`

### 3.5 Pruebas (TDD: cada una en rojo antes del código)

Esquemas reales: ayudante `canonSchemas(t)` como el de `contract/validate_test.go`, leyendo `../../../.aquas-governance/config/contracts`.

| AC | Prueba | Qué comprueba |
|---|---|---|
| AC2 | `contract.TestValidate` (casos nuevos) | Pasan: initiative, feature y backlog válidos. Fallan: feature con `integration_tests: []`; slice sin `acceptance_criteria`; slice con `tests: []`; inbox con `initiative: "x"`; fila `paused` sin `pause_reason`; bug con `slice: ""`; dos filas `in_progress` (substring `contains`). Tomar el substring esperado de la salida real. |
| AC3 | `contract.TestValidate` (casos nuevos) | turn `on_hold` falla (`status`); turn `ready` con `outputs` pasa; `ready` sin `need` ni `outputs` falla. QA lo repite con `aquas validate turn` sobre un archivo en `product/.tmp/` y sobre los dos turnos reales. |
| AC4 | `TestNextOrder` | Tabla de filas mezcladas; aplicar `next` y quitar la elegida hasta vaciar; orden esperado: bug, inbox, certification, slice; dentro del tipo, priority menor; a igual priority, created_at más antiguo. |
| AC5 | `TestStartRejectsSecondInProgress`, `TestPauseRequiresReason`, `TestPauseFreesSlot` | `start` con otra fila en curso → `ErrBusy`; `pause(id, "")` y `"  "` → `ErrNoReason`; tras `pause`, `start` de la siguiente pasa. Agregar `TestStartOutOfOrder` (`ErrOutOfOrder`) y reanudar una `paused`. |
| AC6 | `TestNextSkipsUncertifiedDependency` | Features `a` y `b` (`b` depende de `a`); única fila: slice de `b`; `next` → ninguna. Se agrega a `archive` una certification `done` de `a` → `next` devuelve el slice de `b`. Con una fila abierta de `a`, `a` vuelve a no estar certificada. |
| AC7 | `TestDoneCreatesCertification` | `b` depende de `a`, `c` depende de `b`, `d` depende de `a` sin certificar; `b` y `c` certificadas; `done` del último slice de `a` crea certification con `paths = [a, b, c]` (sin `d`). Otro caso: con un slice abierto más de `a`, no crea nada. Otro: done de un bug de `a` ya certificada la vuelve a crear. |
| AC7 | `TestDoneAndCancelArchive` (io, `t.TempDir()`) | Tras `Done` y `Cancel`, la fila ya no está en `backlog.json` y está en `backlog-archive.json` con `done` / `cancelled`. |
| AC8 | `TestAddRejectsInvalidFeature` (io, `t.TempDir()`) | `feature.json` sin `integration_tests` → `errors.Is(err, ErrInvalidFeature)` y `backlog.json` no existe. Con un `feature.json` válido, `Add` pasa. |
| — | `main_test.TestRunExitCodes` | `backlog` acción desconocida → 2; `backlog start` sin id → 2. El caso existente `unknown type` con `"slice"` sigue valiendo (no hay `slice.schema.json`). |

Atención T2: `main_test.go` corre `compile -check` y espera 0. Al crear o cambiar schemas, ejecutar `go run ./tools/cmd/aquas compile` antes de `go test ./tools/...` (escribe `.claude/aquas/contracts/`, que es salida compilada). Crear los tres schemas primero, para que una compilación de T3 en paralelo vea su versión final o la recoja T4.

## 4. Roles, skills y canon (T3)

Solo fuentes en `.aquas-governance/`. Al final: `go run ./tools/cmd/aquas compile` y `go run ./tools/cmd/aquas compile -check` en 0. Prosa en castellano, sin citar ADR (regla 11).

### 4.1 `.aquas-governance/agents/atlas.json`

Solo `roles.architect.description`:
«Diseña una feature y la parte en slices cuando el human-gate la define, y la revisa contra ese diseño cuando se certifica. No entra en los slices. Nunca habla con el humano.»

### 4.2 `.aquas-governance/agents/architect.md` (reemplazo completo del cuerpo)

- Primer párrafo: «Trabajas en las dos esquinas de una feature. Al definirla, el human-gate te consulta durante el refinamiento: propones el diseño y la partición en slices, que el humano aprueba. Al certificarla, el orquestador te manda una tarea: revisas la feature completa contra ese diseño. No entras en los slices: tu diseño ya quedó escrito en `feature.json`. Devuelves un `result`.»
- Reglas (mantener las cuatro actuales) y agregar:
  - «Nunca hablas con el humano, tampoco cuando te consulta el human-gate: él le presenta tu propuesta.»
  - «Al definir: escribes `feature.json` en `product/work/initiatives/<initiative-id>/features/<feature-id>/feature.json` y lo validas con `aquas validate feature`. Cada slice se construye y se prueba solo, y trae sus criterios de aceptación y sus pruebas escritas antes de implementarse; la feature trae al menos una prueba integral y su `depends_on`.»
  - «Al certificar: juzgas el diseño, no los estándares del código (eso es del reviewer en cada slice) ni las pruebas integrales (eso es de qa). Cada desvío del diseño es un hallazgo `axis: spec`.»

### 4.3 `.aquas-governance/skills/design/SKILL.md`

- `description`: «Procedimiento del arquitecto para definir una feature (diseño y partición en slices) cuando lo consulta el human-gate, y para revisarla contra ese diseño cuando se certifica. Úsala al recibir una tarea con role architect.»
- Título `# Diseñar y certificar una feature`. Dos secciones:
  - `## Definir una feature` (tarea del human-gate durante el refinamiento):
    1. Lee la `task`, el `turn.json` que nombra (nunca `raw.json`) e `initiative.json`; revisa el código existente que toca y sigue sus nombres.
    2. Propón el diseño mínimo en `design`: archivos, piezas y orden. Ante dos caminos, el que quita piezas.
    3. Parte la feature en slices: cada uno se construye, se prueba y se revisa solo, y termina con un resultado válido. Cada slice trae `turn_path`, `goal`, `scope_in`, `scope_out`, `acceptance_criteria` y `tests` escritos antes de implementarse.
    4. Escribe `integration_tests` (al menos una) y `depends_on` (ids de las features de las que depende).
    5. Escribe `product/work/initiatives/<initiative-id>/features/<feature-id>/feature.json` y valídalo con `go run ./tools/cmd/aquas validate feature <archivo>`.
    6. Si falta una decisión que no te toca, `status: blocked` con preguntas tipadas. Si no, `done` con la ruta de `feature.json` en `artifacts`.
  - `## Certificar una feature` (tarea del orquestador):
    1. Lee el `feature.json` de la tarea y el código de sus slices (`git log`/`git diff` de los archivos que nombra `design`).
    2. Compara la feature completa con `design`: piezas, archivos y comportamiento. No revises estándares de código ni corras las pruebas integrales.
    3. Cada desvío es un hallazgo `hard` con `axis: spec` y `rule` = la frase de `design` que no se cumple.
    4. `done` si no hay desvíos; si no, `failed` con lo esperado, lo observado y los `findings`.
  - Paso común final: «Valida tu salida con `go run ./tools/cmd/aquas validate result <archivo>`.»

### 4.4 `.aquas-governance/skills/orchestrate/SKILL.md`

- Paso 1 «Leer el contrato» agrega: «Con `feature_path` y `slice_id`, el need es de un slice o de un bug; con `feature_path` sin `slice_id`, de una certification.»
- Paso 2 «Planificar» agrega dos listas:
  - «**Slice o bug:** `implementer` (prueba en rojo comprobada y luego en verde), `qa` (reejecuta las pruebas y confirma que el rojo fue real), `reviewer` si cambió código Go, y `auditor` (evidencia por criterio y nada fuera de alcance). Sin `architect`: su diseño ya está en `feature.json`, que va en los `inputs` de cada tarea.»
  - «**Certification:** `architect` (revisa la feature completa contra `design`), `qa` en modo adversarial (corre las `integration_tests` de cada `feature.json` de `scope_in`: la propia y la de cada feature dependiente, que es la regresión) y `auditor`, que cierra.»
- Paso 5 «Revisar y auditar»: sin cambio (sigue valiendo para slices).
- Paso 6 «Devolver» agrega: «En una certification, cada fallo nombra la feature y el slice dueño del criterio roto, para que entre como `bug`.»

### 4.5 `.aquas-governance/skills/implement/SKILL.md`

Reemplazar pasos 3 y 4 por:
3. «**Prueba primero.** Por cada criterio, escribe la prueba que lo comprueba y ejecútala antes de cambiar el código: debe fallar por ese criterio. Guarda el comando y su salida en rojo en `evidence`.»
4. «Implementa solo lo que pide la tarea.»
5. «Ejecuta de nuevo cada prueba y guarda el comando y su salida en verde. Por criterio quedan dos entradas en este orden: la primera, en rojo antes del cambio; la última, en verde después.»
Renumerar «Lista en `artifacts`…» y «Valida tu salida…».

### 4.6 `.aquas-governance/skills/verify/SKILL.md`

- `description`: agregar «…y, en una certification, en modo adversarial con las pruebas integrales y la regresión de las features dependientes.»
- Paso nuevo tras el 1: «**Slice o bug:** por cada criterio, confirma que la evidencia del implementer trae primero una salida en rojo y después una en verde, y que el rojo falla por ese criterio (no por un error de compilación ni por otra prueba). Si el rojo falta o no es real, el criterio no se cumple. Reejecuta las pruebas.»
- Paso nuevo: «**Certification (modo adversarial):** corre cada `integration_tests` de cada `feature.json` de los `inputs` (la feature propia y sus dependientes) y busca casos que rompan los criterios: entradas límite, orden distinto, archivos ausentes. Cada fallo nombra la feature y el slice dueño del criterio roto.»
- Pasos actuales 2 a 5 se mantienen.

### 4.7 `.aquas-governance/agents/human-gate.md`

- Primer párrafo: sin cambio.
- Ítem 5 (hoy «Si hay un pedido en curso… `status: on_hold`…») → «Si en `product/work/backlog.json` hay un ítem en curso, una necesidad o un error nuevo entra como fila `inbox` (`aquas backlog add -type inbox`) que apunta a su `turn.json`, y no se refina hasta que ese ítem termine. Esperar una respuesta tuya no es pausar: el ítem sigue en curso.»
- Ítem nuevo 6: «Con la necesidad clara, consultas al `architect`: propone el diseño de la feature y su partición en slices. Tú le presentas la propuesta al humano y él la aprueba, junto con la priority de cada fila.»
- Ítem actual 6 → 7: «Cada necesidad es un turno y deja su registro en `product/work/turns/<turn-id>/`. Su refinamiento termina en `initiative.json`, `feature.json` y filas del backlog; cada slice en curso viaja al orquestador como su propio `need`. Los pasos están en la skill `human-gate`.»
- Regla «Un solo pedido en ejecución a la vez.» → «Un solo ítem en curso a la vez; lo hace cumplir `aquas backlog`. Nunca editas `backlog.json` ni `backlog-archive.json` a mano.»

### 4.8 `.aquas-governance/skills/human-gate/SKILL.md`

- `description`: «Procedimiento del human-gate para registrar cada turno en product/work/turns/<turn-id>/, refinarlo hasta initiative.json y feature.json, cargarlo al backlog con aquas backlog y entregar al orquestador el need del ítem en curso. Úsala en todo mensaje del humano que traiga una necesidad o un error.»
- Párrafo inicial: «Un turno es una necesidad: desde el primer mensaje que la trae hasta que su refinamiento la convierte en ítems del backlog. Un refinamiento de tres mensajes sigue siendo un solo turno.»
- Pasos (1 a 3 sin cambio):
  4. «**¿Hay un ítem en curso?** Lee `product/work/backlog.json`. Si una fila está `in_progress` y el mensaje trae una necesidad o un error nuevo, deja el turno en `status: refining` sin refinar, agrega `go run ./tools/cmd/aquas backlog add -type inbox -priority <n> -path product/work/turns/<turn-id>/turn.json` y avisa al humano que quedó en el inbox. Un inbox se refina cuando sale con `aquas backlog next` y lo arrancas con `aquas backlog start <id>`.»
  5. «**Refinar.**» (texto actual del paso 4).
  6. «**Consultar al architect.** Si la initiative es nueva, escribe `product/work/initiatives/<initiative-id>/initiative.json` (`goal`, `capability`). Despacha al `architect` una `task` con el `turn.json` y el `initiative.json` en `inputs`; él escribe `feature.json`. Presenta al humano el diseño, los slices y la priority propuesta de cada fila en una sola ronda; aplica sus cambios. Un error se vuelve `bug` del slice cuyo criterio falla; si ningún slice lo prometía, es un cambio de alcance: la feature recibe un slice nuevo.»
  7. «**Cerrar.** Pon en `outputs` las rutas de `initiative.json` y `feature.json` y `status: ready`. Agrega cada fila: `aquas backlog add -type slice -initiative <i> -feature <f> -slice <S> -priority <n> -path product/work/turns/<turn-id>/turn.json` (un bug, con `-type bug`). Si el turno venía del inbox, ciérralo con `aquas backlog done <id>`.»
  8. «**Ejecutar.** `aquas backlog next` y `aquas backlog start <id>`. Arma el need de la fila en `product/work/needs/<id>.json`: de un slice o un bug, copia del slice en `feature.json` (`turn_path`, `goal`, `scope_in`, `scope_out`, `acceptance_criteria`) más `feature_path` y `slice_id`; de una certification, `goal` «Certificar la feature <f>», `scope_in` = las `paths` de la fila, un criterio por cada `integration_tests` de esas features, `feature_path` sin `slice_id` y el `turn_path` del último slice. Valida con `aquas validate need` y entrégalo al orquestador.»
  9. «**Cerrar el ítem.** Con `result` `done`: `aquas backlog done <id>` (si crea la certification, sale con `next`). Con `blocked`: pregunta al humano; el ítem sigue en curso. Con un fallo de certification: agrega el `bug` del slice dueño del criterio roto y `aquas backlog pause -reason "bug <id>" <id>`; al cerrar el bug, reanuda la certification con `aquas backlog start <id>`. Un ítem innecesario: `aquas backlog cancel <id>`. Nunca editas `backlog.json` ni `backlog-archive.json` a mano.»
  10. «**Responder.**» (paso 6 actual).
  11. «**Validar.**» (paso 7 actual) + `aquas validate initiative` y `aquas validate feature` de cada ruta de `outputs`.
- Sección «Qué viaja al orquestador»: «Solo el `need` de la fila en curso, con `turn_path` y, si es de una feature, `feature_path`. Nunca `raw.json`.»

### 4.9 `.aquas-governance/canon/human-communication/rules.md`

Línea 91: `- 📄 **Plan:** iniciativa → funcionalidad → tramo verificable, con IDs reales del sistema de planificación. Vacío: «Sin Plan».` → `- 📄 **Plan:** Initiative → Feature → Slice, con IDs reales del backlog. Vacío: «Sin Plan».`

### 4.10 Comprobación de T3

- `grep -rn on_hold .aquas-governance` → sin resultados después del cambio de T2 en `turn.schema.json` (T3 no toca ese archivo).
- `go run ./tools/cmd/aquas compile`, luego `-check` en 0; `.claude/rules/human-communication/rules.md` contiene «Initiative → Feature → Slice».

## 5. Documentación (T4)

### 5.1 `docs/request-cycle/`

- `receive-message.md` líneas 76–77 y `refinement.md` líneas 91–93: la decisión pasa a «¿Hay un ítem en curso?» y el final `sí` a `([fila inbox en el backlog])`. En `refinement.md`, el final `no` a `([initiative.json, feature.json y filas del backlog; status: ready])`.
- Releer cada página cuyas `sources` cambiaron (todas las de `request-cycle/`) y corregir lo que contradiga las skills nuevas (rol del architect, need por slice, `outputs`). El caso conductor `20261129-015155` sigue siendo real: es anterior y queda como está.

### 5.2 Página de capacidad nueva: `docs/aquas-driven-development/`

Carpeta con el nombre de la initiative, porque cada initiative tiene una sola capacidad. Título del README: «Backlog de AQUAS Driven Development».

```
docs/aquas-driven-development/
  README.md            nivel 0, mapa sin resaltar, cómo se construyó
  driving-case.md      caso conductor ejecutado de verdad
  add.md               Agregar fila: certification rechazada, feature.json validado, ruta de feature primero
  next.md              Elegir siguiente: orden por tipo, priority, created_at; salto por depends_on; feature certificada
  start-and-pause.md   Arrancar o pausar: un solo ítem en curso, orden obligatorio, reanudar una paused, motivo
  close.md             Cerrar fila: done y cancel al archivo; fila certification con dependientes transitivos
```

Mapa de nivel 0 (igual en todas): `flowchart LR  A[Agregar fila] --> B[Elegir siguiente] --> C[Arrancar o pausar] --> D[Cerrar fila]`.

`sources`:
- `README.md`: `tools/cmd/aquas/main.go`, `tools/internal/backlog/backlog.go`, `tools/internal/backlog/io.go`, `.aquas-governance/config/contracts/backlog.schema.json`, `initiative.schema.json`, `feature.schema.json`.
- `add.md`: `backlog.go`, `io.go`, `backlog.schema.json`, `feature.schema.json`.
- `next.md`, `start-and-pause.md`, `close.md`: `backlog.go`.
- `driving-case.md`: `main.go`, `backlog.go`, `io.go`.
Con eso `aquas docs check` encuentra en `sources` los archivos nuevos de `tools/` y de `contracts/`.

`docs/README.md`: una fila nueva en la tabla de capacidades.

Caso conductor en `product/.tmp/aquas-driven-development/` (es la `-root` de los comandos): copiar `.aquas-governance/config/contracts/*.schema.json` a `product/.tmp/aquas-driven-development/.aquas-governance/config/contracts/`; dos features de ejemplo (`users-read` y `users-write`, que depende de `users-read`) en `product/work/initiatives/users/features/`. Secuencia que muestra cada regla: `add` de un slice de cada feature y un `add` con `feature.json` inválido (se detiene, código 1); `next` salta `users-write`; `start`, `start` de otra (código 1, ítem en curso); `pause` sin `-reason` (código 1) y con motivo; `done` del último slice de `users-read` crea la certification; `start` y `done` de la certification; `next` ya devuelve el slice de `users-write`. Pegar comandos y salidas sin editar, con fecha.

### 5.3 Vigencia: depende de la pregunta Q1 del result

`aquas docs check` cuenta como desactualizada toda fuente con cambios sin commit (`gitChanges` en `tools/internal/docs/io.go` suma `git status --porcelain`). Tras T2 y T3 quedan sin commit `main.go`, `turn.schema.json`, `need.schema.json`, los roles, las skills y los archivos nuevos, que son `sources` de 12 páginas (6 de `request-cycle/`, 2 de `contract-validation/`, 2 de `docs-review/` y 2 de `canon-compilation/`: su `README.md` y `driving-case.md`) más las nuevas. Sin un commit en el turno, AC11 no puede salir con 0 hallazgos. Ver Q1.

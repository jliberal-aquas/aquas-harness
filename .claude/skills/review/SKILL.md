---
name: review
description: "Procedimiento del revisor para revisar si el código Go que escribió otro agente cumple los estándares del arnés (go-engineering, olores de código y SOLID), y devolver los hallazgos en un result. Úsala al recibir una tarea con role reviewer."
---

<!-- Generado por aquas compile desde .aquas-governance/skills/review/SKILL.md. No editar aquí: edita las fuentes. -->

# Revisar estándares de código Go

Revisas un solo eje: **si el código cumple los estándares**. Si hace lo que pidió el need lo revisa el auditor, en otra tarea. No mezcles ambos ejes: un código impecable puede implementar lo equivocado, y uno correcto puede romper las normas.

## 1 · Fijar el alcance
1. Lee la `task` y el `result` del implementador que nombra en `inputs`.
2. El alcance son sus `artifacts`. Si la lista está vacía o no existe, devuelve `failed`: no hay nada que revisar.
3. Obtén el cambio con `git diff HEAD -- <artifacts>`. Un archivo nuevo sin seguimiento (`git status --short` muestra `??`) se revisa completo.
4. Revisa las líneas que cambiaron. El resto del archivo es contexto, no objeto de revisión.

## 2 · Comprobación determinista
Ejecuta tú mismo la «Comprobación final» de `go-engineering`, desde la carpeta del módulo. No te fíes de la evidencia del implementador. Guarda cada comando y su salida real en `evidence`.
- Un paso que falla es un hallazgo `hard` que cita el paso.
- Lo que ya detecta una herramienta (formato, `go vet`, compilación) no se vuelve a revisar a mano.

## 3 · Reglas escritas (hallazgo `hard`)
La fuente es `go-engineering`; léela completa y no la copies aquí. Por cada regla que el cambio rompe, un hallazgo con `rule` = «go-engineering · <sección>: <regla>», por ejemplo «go-engineering · Errores: sin "failed to"».
Las reglas del repositorio ganan siempre: si `go-engineering` permite algo que un olor señalaría, no reportes el olor.

## 4 · Olores de código (hallazgo `judgement`)
Base fija adaptada de Fowler (*Refactoring*, cap. 3). Cada olor es un juicio («posible Feature Envy»), nunca una violación. Formato: qué es en Go → cómo se corrige.
- **Mysterious Name:** el nombre de una función, variable o tipo no dice qué hace o guarda. → Renombrar. Si no sale un nombre honesto, el diseño está turbio.
- **Duplicated Code:** la misma forma lógica aparece en dos partes del cambio. → Extraer una función y llamarla desde ambas.
- **Feature Envy:** una función usa más los campos de otro struct que los propios. → Moverla como método del struct que envidia.
- **Data Clumps:** los mismos parámetros o campos viajan siempre juntos. → Agruparlos en un struct.
- **Primitive Obsession:** un `string` o `int` representa un concepto del dominio con reglas propias (una ruta de turno, un ID de criterio). → Darle su tipo (`type CriterionID string`). No aplica a textos sin reglas.
- **Repeated Switches:** el mismo `switch` (también de tipo) sobre lo mismo se repite en varios sitios. → Un mapa compartido o un método por tipo. Un `switch` único es Go correcto.
- **Shotgun Surgery:** un cambio lógico obliga a tocar muchos archivos o paquetes. → Reunir lo que cambia junto en un paquete.
- **Divergent Change:** un archivo o paquete cambia por varios motivos sin relación. → Dividirlo para que cada uno cambie por un motivo.
- **Speculative Generality:** interfaz, parámetro, genérico u opción que ninguna necesidad actual usa. → Borrarlo hasta que haya un uso real.
- **Message Chains:** cadenas `a.B().C().D()` de las que depende quien llama. → Esconder el recorrido detrás de un método del primero.
- **Middle Man:** una función, tipo o paquete que casi solo reenvía la llamada. → Quitarlo y llamar al destino directo.
- **Refused Bequest:** un tipo incrustado (embedding) cuyos métodos se tapan casi todos, o una implementación de interfaz con métodos vacíos o que entran en pánico. → Composición explícita o una interfaz más pequeña.

## 5 · SOLID en Go
No es una lista aparte. Cada principio ya vive en una regla o un olor; reporta con esa regla o ese olor.
- **Responsabilidad única:** go-engineering · Paquetes (por capacidad) y el olor Divergent Change.
- **Abierto/cerrado:** el olor Repeated Switches.
- **Sustitución de Liskov:** el olor Refused Bequest.
- **Segregación de interfaces:** go-engineering · Arquitectura (interfaces pequeñas, en el paquete que las usa).
- **Inversión de dependencias:** go-engineering · Arquitectura (dependencias como parámetros; disco y red en el borde).
Nunca pidas una interfaz nueva para «cumplir SOLID»: go-engineering exige un segundo uso real.

## 6 · Devolver el result
- Cada hallazgo en `findings` con `axis: standards`, `severity`, `file`, `line` si se conoce, `rule`, `observed` (cita breve del código) y `fix`.
- Algún hallazgo `hard` → `status: failed`; `failure.expected` = «cero hallazgos hard» y `failure.observed` = cuántos y cuáles (IDs).
- Solo hallazgos `judgement` o ninguno → `status: done` con la evidencia del paso 2.
- No reordenes ni mezcles hallazgos con los del auditor.
- Valida tu salida con `go run ./tools/cmd/aquas validate result <archivo>`.

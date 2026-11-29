<!-- Generado por aquas compile desde .aquas-governance/canon/architecture-directives/rules.md. No editar aquí: edita las fuentes. -->

# Directrices de arquitectura

## Lógica central y adaptadores por arnés

1. La lógica de todo comportamiento que dispare un arnés (por ejemplo, el chequeo de cierre) vive una sola vez, en el binario `aquas`. Ningún arnés lleva su propia copia.
2. El canon declara los eventos de forma neutral (por ejemplo, `finish`), y `aquas compile` los traduce a la configuración de cada arnés.
3. Cada arnés aporta solo esa configuración compilada y un adaptador de formato dentro de `aquas`: lee lo que manda el arnés, llama a la lógica central y responde en el formato del arnés.
4. Soportar un arnés nuevo es agregar una fila a la tabla de arneses y un adaptador de formato; la lógica central no cambia.
5. Las fuentes se editan solo en `.aquas-governance/` y `tools/`. La carpeta de cada arnés (por ejemplo, `.claude/`) se genera con `aquas compile` y no se edita a mano.

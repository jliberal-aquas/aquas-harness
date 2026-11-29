# La lógica vive en las herramientas centrales; cada arnés aporta configuración y un adaptador

El canon declara los eventos de forma neutral (por ejemplo, «al terminar») y el chequeo central que les toca. `aquas compile` traduce eso a la configuración de cada arnés. Un adaptador por arnés, dentro del binario `aquas`, lee lo que manda el arnés, llama a la lógica central y responde en el formato de ese arnés. Se decidió así para no copiar lógica por arnés: soportar uno nuevo es agregar una fila a la tabla de arneses y un adaptador de formato. La regla se escribe en el canon, en `architecture-directives`.

## Status

accepted (2026-11-29, turno `20261129-151958`; sin implementar)

## Considered Options

- Scripts de hook escritos por arnés: descartado, porque cada arnés terminaría con su propia copia de la lógica.

# Presentación del Proyecto

## ¿Qué construimos?
Creamos una plataforma sencilla que permite registrar personas usuarias, consultar sus datos y validar sus credenciales de ingreso. Todo gira alrededor de dar la bienvenida a nuevos usuarios sin repetirlos, controlar que cada quien esté autorizado y mantener la información ordenada.

## ¿Cómo se reparte el trabajo?
Dividimos el sistema en piezas pequeñas para que cada una tenga un único trabajo claro:
- Una pieza piensa las reglas del negocio (qué es un usuario válido, cómo se evita duplicarlo).
- Otra pieza recibe las órdenes y responde preguntas (crear usuario, buscar usuario, iniciar sesión).
- Otra pieza habla con servicios externos como la base de datos o la cola de mensajes.
Al mantener las piezas separadas podemos cambiar una sin romper las otras, y podemos probar cada paso con seguridad.

## ¿Por qué lo hicimos así?
- **Evitar sorpresas**: antes de escribir funcionalidad agregamos pruebas. Así sabemos si rompimos algo.
- **Preparado para crecer**: separar responsabilidades nos permite sumar nuevos equipos o módulos sin rehacer todo.
- **Resiliencia ante fallos**: usamos llaves de idempotencia para que, si llega la misma orden dos veces, no se cree un usuario duplicado.
- **Multiplicidad de clientes**: el sistema reconoce a qué espacio (tenant) pertenece cada petición. Eso permite atender a varias compañías sin mezclar sus datos.
- **Observación constante**: añadimos métricas, identificadores de solicitud y límites de ritmo por inquilino para saber qué pasa y frenar abusos a tiempo.

## ¿Qué se logró?
- Registro de usuarios con reglas claras (correo único, contraseña cifrada previamente, validación del nombre público según permisos).
- Consulta de usuarios por identificador para alimentar pantallas o reportes.
- Inicio de sesión simple que conecta con la fuente de credenciales.
- Envío de eventos que actualizan una vista rápida para lecturas sin bloquear el registro.
- Puesta en marcha automática con Docker: al levantar los contenedores ya se aplica la estructura de base de datos y se queda todo listo.

## Preguntas que podrían surgir (modo entrevistador)
1. ¿Cómo reaccionaría el sistema si la cola de mensajes falla al publicar un evento?  
   **Respuesta:** El registro de usuarios se realiza primero en la base transaccional; si la publicación falla, devolvemos el error para reintentar o derivar a un mecanismo de reenvío. La clave de idempotencia evita duplicados cuando el comando se reprocesa y las métricas avisan si el publisher está caído.
2. ¿Qué pasos seguirías para agregar un nuevo tipo de entidad, por ejemplo “equipos”, repitiendo el mismo esquema?  
   **Respuesta:** Parto por modelar el dominio en `app/contexts/teams/domain` con pruebas. Luego creo comandos/queries y fakes en `application` para mantener CQRS. Finalmente agrego adaptadores (SQL, eventos) y enruto endpoints en el servidor. Todo queda encapsulado igual que el contexto de usuarios.
3. ¿Cómo validarías en producción que la clave de idempotencia funciona y no se crean registros duplicados?  
   **Respuesta:** Monitoreo el contador Prometheus del endpoint y reviso los logs estructurados por `request_id` e `idempotency_key`. Además, ejecuto pruebas controladas enviando el mismo comando dos veces y verifico que la respuesta sea “already_processed” sin crear registros extra.
4. ¿Qué harías para añadir un segundo método de autenticación sin reescribir el núcleo?  
   **Respuesta:** Implementaría otra variante del puerto `Authenticator` o un nuevo comparador en infraestructura. La capa de aplicación mantiene el contrato; solo cambio la inyección en `bootstrap` o agrego un nuevo comando/recurso sin modificar el dominio existente.
5. ¿Cómo escalarías el rate limiter cuando ya no alcance la implementación en memoria?  
   **Respuesta:** Reemplazo el adaptador `InMemoryTenantRateLimiter` por uno distribuido (Redis, por ejemplo) que cumpla el mismo puerto. Así la lógica de aplicación y dominio no cambia, y puedo repartir carga entre varias instancias.


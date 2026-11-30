# ms-trevoll

Arquitectura de microservicios en Go. Cada servicio es un módulo independiente con su propio `go.mod`.

## Estructura de directorios

```
ms-trevoll/
├── broker-server/        # API gateway, recibe requests y las enruta a los ms
├── authenticate-server/  # Autenticación de usuarios contra PostgreSQL
├── logger-server/        # Almacena logs en MongoDB
├── mail-server/          # Envío de correos via MailHog (dev)
├── listener-server/      # Consume mensajes de RabbitMQ (topic exchange)
├── front-end/            # Frontend Go, corre fuera de Docker
└── project/              # Orquestación: Makefile + docker-compose.yml
```

## Convenciones

### Entry points
- La mayoría de servicios tienen el entry point en `./cmd/api`
- **Excepción:** `listener-server` tiene `main.go` en la raíz — build con `.`

### Binarios (Makefile)
| Servicio             | Variable          | Binario        |
|----------------------|-------------------|----------------|
| broker-server        | BROKER_BINARY     | brokerApp      |
| authenticate-server  | AUTH_BINARY       | authApp        |
| logger-server        | LOGGER_BINARY     | loggerApp      |
| mail-server          | MAIL_BINARY       | mailApp        |
| listener-server      | LISTENER_BINARY   | listenerApp    |
| front-end            | FRONT_END_BINARY  | frontApp       |

### Dockerfiles
- Nombre: `<nombre>-service.dockerfile` en la raíz del servicio
- Patrón base: imagen `alpine:latest`, copia el binario a `/app`, ejecuta desde ahí
- Si el servicio tiene templates u otros assets estáticos, también se copian

### docker-compose
- Todos los servicios usan `restart: always` y `replicas: 1`
- Infraestructura disponible: `postgres`, `mongo`, `mailhog`, `rabbitmq`
- El `listener-server` depende de `rabbitmq` (tiene backoff de reconexión propio)

## Infraestructura (docker-compose)

| Servicio   | Puerto externo | Uso                          |
|------------|----------------|------------------------------|
| broker     | 8080           | API gateway                  |
| auth       | 8081           | Autenticación                |
| postgres   | 5432           | Usuarios                     |
| mongo      | 27017          | Logs                         |
| mailhog    | 1025, 8025     | SMTP dev + UI                |
| rabbitmq   | 5672           | Mensajería async             |

## RabbitMQ

- Exchange: `logs_topic`, tipo `topic`
- El listener se suscribe con routing keys exactos: `log.INFO`, `log.WARNING`, `log.ERROR`
- Las colas son anónimas y exclusivas (declaradas por el consumer)
- El producer solo necesita conocer el exchange y el routing key

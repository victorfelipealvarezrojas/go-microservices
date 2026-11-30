# Spec: agregar un nuevo microservicio

Seguir este checklist al incorporar un nuevo ms al proyecto.

## 1. Dockerfile

Crear `<nombre>-service.dockerfile` en la raíz del servicio:

```dockerfile
FROM alpine:latest

RUN mkdir /app

COPY <nombre>App /app

CMD [ "/app/<nombre>App"]
```

Si el servicio tiene assets estáticos (templates, configs), agregarlos con `COPY` antes del `CMD`.

## 2. Makefile (`project/Makefile`)

**Agregar variable** al bloque de variables al inicio:
```makefile
<NOMBRE>_BINARY=<nombre>App
```

**Agregar target de build** después del último `build_*`:
```makefile
build_<nombre>:
	@echo "Building <nombre> binary..."
	cd ../<nombre>-server && env GOOS=linux CGO_ENABLED=0 go build -o ${<NOMBRE>_BINARY} <entry_point>
	@echo "Done!"
```

Entry point:
- `./cmd/api` si el servicio sigue el patrón estándar
- `.` si `main.go` está en la raíz del servicio

**Agregar a `up_build`:**
```makefile
up_build: build_broker build_auth build_logger build_mail build_listener build_<nombre>
```

## 3. docker-compose (`project/docker-compose.yml`)

Agregar el servicio antes del bloque de infraestructura (`postgres`, `mongo`, etc.):

```yaml
<nombre>-service:
  build:
    context: ./../<nombre>-server
    dockerfile: ./../<nombre>-server/<nombre>-service.dockerfile
  restart: always
  deploy:
    mode: replicated
    replicas: 1
```

Agregar según necesidad:
- `ports` si expone HTTP
- `environment` si necesita variables de entorno
- `depends_on` si depende de rabbitmq o postgres (aunque los servicios tienen backoff propio)

## 4. Actualizar CLAUDE.md

- Agregar el servicio a la tabla de directorios
- Agregar la variable y binario a la tabla de convenciones
- Agregar el puerto a la tabla de infraestructura si expone uno

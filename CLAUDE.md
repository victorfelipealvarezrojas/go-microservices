# CLAUDE.md

## Convenciones que debes seguir

- Entry point estándar de cada ms: `./cmd/api`
- **Excepción:** `listener-server` tiene `main.go` en la raíz — build con `.`
- Nombre de Dockerfile: `<nombre>-service.dockerfile` en la raíz del servicio
- Nombre de binario: `<nombre>App`
- Al agregar un nuevo microservicio seguir: `.claude/specs/microservice.md`
- Actualizar `README.md` si se agrega infraestructura o un nuevo servicio

## Lo que NO debes hacer

- No asumir que todos los servicios tienen `./cmd/api` sin verificar
- No crear archivos `.md` de documentación salvo que se pida explícitamente

## Orquestación

- Todo el levantamiento está centralizado en `/project` (Makefile + docker-compose.yml)
- El front-end corre fuera de Docker — tiene targets propios en el Makefile (`start`, `stop`)

## Infraestructura disponible en docker-compose

`postgres`, `mongo`, `mailhog`, `rabbitmq` — ya declarados, solo agregar `depends_on` si el servicio los necesita

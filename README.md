# Gin API Template

Minimal AppThrust template for Gin API.

## Local development

```bash
go run .
```

## Docker

```bash
docker build -t gin-api .
docker run --rm -p 8080:8080 gin-api
```

Health check:

```bash
curl http://localhost:8080/healthz
```

# Example Go 1.22 API

> ⚠️ **This repo contains intentional vulnerabilities and fake secrets for security scanner testing. DO NOT use in production.**

## Stack
- **Framework:** Gin 1.9.1
- **Go:** 1.22
- **Build:** Go modules

## Endpoints
| Method | Path | Response |
|--------|------|----------|
| GET | `/` | `{"message":"hello","framework":"Gin","version":"1.9.1","go_version":"go1.22","greeting":"hi"}` |
| GET | `/health` | `{"status":"UP"}` |

## Run
```bash
go run .
```

## Docker
```bash
docker build -t example-go-1.22 .
docker run -p 8080:8080 example-go-1.22
```

## Intentional Vulnerabilities
- dgrijalva/jwt-go v3.2.0 (unmaintained, CVE-2020-26160)
- golang.org/x/crypto v0.9.0 (multiple CVEs)
- golang.org/x/text v0.9.0 (CVEs)
- golang.org/x/net v0.10.0 (CVEs)
- Unsafe JSON deserialization in /debug endpoint

## Intentional Secrets
- AWS Access Key / Secret Key
- Azure Client Secret
- Redis password, RSA private key
- Twilio auth token, Datadog API key

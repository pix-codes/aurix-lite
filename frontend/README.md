# AurixPay Lite - Frontend

Vue 3 + TypeScript + Vite. 

## Setup

```sh
cd frontend
pnpm install
pnpm dev
```


| Email              | Role     |
| ------------------ | -------- |
| `alice@aurix.test` | customer |
| `bob@aurix.test`   | customer |
| `staff@aurix.test` | staff    |


## Local HTTPS certificate

The Go services serve a self-signed certificate on `https://localhost:8443` (core) and `https://localhost:8444` (audit). 

```sh
curl -k https://localhost:8443/healthz
curl -k https://localhost:8444/healthz
open https://localhost:8443/healthz   
```

## Security notes

- The JWT lives in memory with a `sessionStorage` fallback: **XSS-exposed**, acceptable only for this assessment. Production would use an httpOnly cookie or a BFF.
- Closing the tab ends the session; logout clears memory and storage. The backend has no revocation list.
- No tokens or passwords are logged. Vue escapes interpolation; there is no `v-html`.
- No secrets are committed; backend secrets are env-only.




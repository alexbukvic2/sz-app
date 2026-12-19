# sz-app

Aplikacija za stambene zajednice: članstvo, prijava kvarova, glasanje, sednice, dokumenta i finansije.

- Rečnik pojmova: [CONTEXT.md](CONTEXT.md)
- Arhitektonske odluke: [docs/adr/](docs/adr/)
- Način rada (grane, commit-ovi, verzije): [CONTRIBUTING.md](CONTRIBUTING.md)

## Struktura

| Folder     | Sadržaj                                        |
|------------|------------------------------------------------|
| `api/`     | OpenAPI spec, jedini ugovor API-ja             |
| `backend/` | Go backend                                     |
| `mobile/`  | Kotlin/Compose Multiplatform (Android i iOS)   |
| `web/`     | Web panel za upravnika (React + Vite + TS)     |
| `deploy/`  | Docker Compose, Caddyfile, backup skripte      |
| `docs/`    | ADR-ovi i ostala dokumentacija                 |

## Lokalni rad

Potrebni su Go i Docker. `make help` prikazuje sve komande; `make run` podiže Postgres, primenjuje migracije i pokreće server (`http://localhost:8080/health`).

## Licenca

Sva prava zadržana (all rights reserved). Kod je javan radi uvida, bez dozvole za korišćenje, kopiranje ili distribuciju.

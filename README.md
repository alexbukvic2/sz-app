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

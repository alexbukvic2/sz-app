# sz-app

Aplikacija za stambene zajednice: članstvo, prijava kvarova, glasanje, sednice, dokumenta i finansije.

- Rečnik pojmova: [CONTEXT.md](CONTEXT.md)
- Arhitektonske odluke: [docs/adr/](docs/adr/)
- Način rada (grane, commit-ovi, verzije): [CONTRIBUTING.md](CONTRIBUTING.md)
- Produkcija (deploy, backup, alarmi): [deploy/README.md](deploy/README.md)

## Struktura

| Folder     | Sadržaj                                        |
|------------|------------------------------------------------|
| `api/`     | OpenAPI spec, jedini ugovor API-ja             |
| `backend/` | Go backend                                     |
| `mobile/`  | Kotlin/Compose Multiplatform (Android i iOS)   |
| `web/`     | Web panel za upravnika (React + Vite + TS)     |
| `deploy/`  | Docker Compose, Caddyfile, backup skripte      |
| `docs/`    | ADR-ovi i ostala dokumentacija                 |

## Lokalni razvoj

Potrebni su Go i Docker. `make help` prikazuje sve komande.

`make dev` podiže Postgres i Firebase Auth Emulator, primenjuje migracije, pokreće seed i zatim server (`http://localhost:8080/health`). Posle Ctrl-C kontejneri ostaju da rade; gasi ih `make down`.

- Emulator UI: <http://127.0.0.1:4000> (seed korisnici su pod *Authentication*). Firebase projekat je `demo-sz-app`, koji ne može da dođe do pravog Firebase-a.
- Emulator sve drži samo u memoriji. Zato `make dev` uvek ponovo pokreće seed, a seed korisnici imaju fiksne UID-ove.
- `make seed` pravi samo ono što nedostaje i ništa ne briše. `make seed-reset` briše sve korisnike u emulatoru i sve redove u bazi (šema ostaje), pa ponovo pokreće seed.
- Seed radi samo nad lokalnom bazom i emulatorom: odbija da radi ako `DATABASE_URL` ili `FIREBASE_AUTH_EMULATOR_HOST` pokazuju van ovog računara.

### Seed korisnici

Za sada postoje samo u emulatoru (prijava); članstva i uloge dodaju issue-i koji ih uvode.

| E-mail | Lozinka | Predstavlja |
|---|---|---|
| `operater@sz.test` | `lozinka123` | Operater: odobrava zahteve za osnivanje SZ |
| `upravnik@sz.test` | `lozinka123` | Upravnik SZ |
| `upravnik2@sz.test` | `lozinka123` | Drugi upravnik: primopredaja upravnika, upravnik više SZ |
| `vlasnik@sz.test` | `lozinka123` | Vlasnik posebnog dela |
| `suvlasnik@sz.test` | `lozinka123` | Drugi vlasnik istog posebnog dela, sa svojim udelom |
| `clan@sz.test` | `lozinka123` | Član domaćinstva |
| `zakupac@sz.test` | `lozinka123` | Zakupac |
| `bezclanstva@sz.test` | `lozinka123` | Korisnik bez ijednog članstva |

Nov feature dodaje svoje slučajeve kao scenario u `backend/internal/seed`, kroz isti servisni sloj kao API (vidi [CONTRIBUTING.md](CONTRIBUTING.md) › Kada je posao gotov).

## Licenca

Sva prava zadržana (all rights reserved). Kod je javan radi uvida, bez dozvole za korišćenje, kopiranje ili distribuciju.

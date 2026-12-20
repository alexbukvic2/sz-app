# Način rada

## Grane i PR-ovi

- `main` je uvek u stanju za deploy. Nema `develop` grane.
- Svaka izmena ide na kratku granu i kroz PR, i kad radi jedna osoba: `feat/clanstvo-pozivni-kod`, `fix/kvar-status`, `chore/ci-go`.
- Merge je uvek squash. Grana se briše posle merge-a.
- PR ne ide u `main` dok CI ne prođe.

## Kada je posao gotov

- Feature je gotov kad radi lokalno kroz `make dev`, a seed podaci pokrivaju njegove slučajeve.
- Integracioni testovi za novo ponašanje prolaze.
- Sekcija *Testing* u PR-u navodi koje seed korisnike i scenarije je neko ručno isprobao.
- CI pokreće `migrate up` i seed na praznoj bazi; seed koji se ne slaže sa migracijama obara build.

## Commit poruke

[Conventional Commits](https://www.conventionalcommits.org/), na engleskom, sa oblašću kao scope:

```
feat(backend): add invite code redemption
fix(mobile): show Viđen status after manager opens report
chore(deploy): add nightly Postgres backup to R2
```

Oblasti: `backend`, `mobile`, `web`, `api`, `deploy`, `docs`.

## Logovanje

- U logu nema ličnih podataka: e-mail, ime, adresa, tokeni i tela zahteva ne idu u log, samo ID-jevi i tehnička polja. Proverava se na review-u.
- Svaki zahtev ostavlja jedan red sa request ID-jem (`X-Request-ID`), koji se nalazi i na svim ostalim redovima tog zahteva.
- Nivo se bira kroz `LOG_LEVEL` (`debug`, `info`, `warn`, `error`). `debug` je u produkciji isključen, pa sve što može da sadrži vrednosti koje je klijent poslao ide samo na `debug`.
- Log nije dokaz za glasanje. Dokaz je u bazi (Glas, Izvor glasa, Zapisnik).

## Verzije

- SemVer, tag po komponenti: `backend/v0.1.0`, `mobile/v0.1.0`, `web/v0.1.0`.
- Build broj mobilne aplikacije generiše CI.

## Taskovi

- GitHub Issues, labele po oblasti (`backend`, `mobile`, `web`, `deploy`, `api`) i vrsti (`feature`, `bug`, `chore`).
- Milestone po iteraciji, jedan Project board: Todo / In progress / Done.

## Jezik

- Domenski pojmovi iz [CONTEXT.md](CONTEXT.md) u kodu na srpskom bez dijakritika, tehnički delovi na engleskom ([ADR 0004](docs/adr/0004-domenski-nazivi-na-srpskom.md)).
- Nov domenski pojam prvo ulazi u `CONTEXT.md`, pa tek onda u kod.

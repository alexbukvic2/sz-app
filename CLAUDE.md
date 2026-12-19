# sz-app

Aplikacija za stambene zajednice u Srbiji. Monorepo: `api/` (OpenAPI), `backend/` (Go), `mobile/` (Kotlin/Compose Multiplatform), `web/` (React + Vite + TS, panel za upravnika), `deploy/` (Docker Compose, Caddy, Oracle Cloud VM).

Pre svakog zadatka:
- Domenski pojmovi su u `CONTEXT.md`. Koristi tačno te termine, i u kodu (ADR 0004). Nov pojam prvo dodaj u `CONTEXT.md`.
- Arhitektonske odluke su u `docs/adr/`. Ne menjaj ih ćutke; ako zadatak traži odstupanje, predloži novi ADR.
- Grane, commit poruke, verzije i labele: `CONTRIBUTING.md`.
- Pre nego što označiš posao završenim: `CONTRIBUTING.md` › Kada je posao gotov.
- Dizajn: `docs/design/` (tokeni i ekrani po issue-u, vidi njegov README). UI se pravi prema tim ekranima, a boje i veličine dolaze iz `docs/design/tokens.json`.

Glasanje je pravno obavezujuće (Zakon o stanovanju i održavanju zgrada, čl. 41–46): glas pripada posebnom delu (ADR 0001), predlog je zaključan tokom glasanja, a glasovi nisu tajni.

Taskovi su GitHub Issues u `alexbukvic2/sz-app`. Prvi milestone: *MVP – članstvo i kvarovi*.

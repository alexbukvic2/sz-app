# Domenski nazivi u kodu na srpskom, tehnički na engleskom

Domenski tipovi i pojmovi iz `CONTEXT.md` pišu se u kodu na srpskom latinicom bez dijakritika (`PosebniDeo`, `Clanstvo`, `Glasanje`, `PrijavaKvara`). Tehnički delovi ostaju na engleskom (`Repository`, `Handler`, `Service`). Prevod na engleski ("posebni deo" → "unit") gubi zakonsko značenje i uvodi baš dvosmislenost koju rečnik treba da ukloni, a kod treba da govori istim jezikom kao zakon i upravnik. Commit poruke, PR-ovi i komentari u kodu su na engleskom.

Isto važi za bazu: domenske tabele i kolone su na srpskom, snake_case bez dijakritika (`posebni_deo`, `prijava_kvara`, `vrsta_clanstva`), a tehničke kolone na engleskom (`id`, `created_at`, `updated_at`). Tako sqlc iz šeme direktno generiše tipove sa istim imenima kao u kodu (`PosebniDeo`).

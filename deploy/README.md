# Produkcija

Backend i Postgres rade na jednom Oracle Cloud VM-u (Always Free, Ampere A1, arm64) preko Docker Compose-a. Caddy ispred servera daje HTTPS sa Let's Encrypt sertifikatom. API je na `https://api.staza.hexagonon.net`, a `/health` je dostupan spolja.

| Fajl | Namena |
|---|---|
| `compose.prod.yaml` | `postgres`, `migrate` (jednokratno `server migrate up`), `server`, `caddy` |
| `Caddyfile` | HTTPS i prosleđivanje na `server:8080`; bez access loga (nema IP adresa) |
| `prod.env.example` | Šablon za `deploy/.env` na VM-u |
| `deploy.sh` | Deploy jednog image taga, sa proverom `/health` |
| `ci-deploy.sh` | Jedino što CI ključ sme da pokrene na VM-u: proveri SHA i pozove `deploy.sh` |
| `backup.sh` | Noćni backup: `pg_dump` → `age` → R2, ping na healthchecks.io |
| `disk-check.sh` | Disk preko 80% → alarm preko healthchecks.io |
| `cert-check.sh` | TLS sertifikat ističe za manje od 14 dana → alarm preko healthchecks.io |
| `lib.sh` | Zajedničko za skripte: učitava `.env`, ping na healthchecks.io |
| `host/` | Podešavanja samog VM-a (cron, journald, SSH, automatska ažuriranja) i `install.sh` koji ih postavlja |

Image backenda pravi CI (`.github/workflows/backend-image.yml`) na svaki push na `main` koji dira `backend/`: `ghcr.io/alexbukvic2/sz-app-backend:<commit SHA>`, a za tag `backend/vX.Y.Z` i `:vX.Y.Z`. Image sa `main`-a isti workflow odmah deploy-uje na VM (*Automatski deploy*); tag `vX.Y.Z` se deploy-uje ručno.

## Deploy i vraćanje

Na VM-u, kao `ubuntu`:

```sh
cd /opt/sz-app
./deploy/deploy.sh <commit SHA ili vX.Y.Z>
```

Skripta čeka dok drugi deploy (iz CI-ja ili ručni) ne završi, najviše 10 minuta. Zatim povlači repo i image backenda, pokreće `up -d` (prvo migracije, pa server) i čeka da `/health` vrati 200. Tek tada upisuje novi tag u `deploy/.env`. Ručni deploy se pokreće kao `ubuntu`, ne sa `sudo`.

Kad deploy ne uspe, poslednji red ispisa kaže šta sada radi:

- Ne uspe povlačenje repoa ili image-a: ništa se nije promenilo.
- Ne uspe `up -d` ili provera `/health`: skripta sama ponovo pokrene prethodni tag i proveri njegov `/health` (automatsko vraćanje). Šema se ne vraća: migracije moraju da rade i sa prethodnom verzijom servera ([ADR 0005](../docs/adr/0005-migracije-kompatibilne-unazad.md)). Stari image pri vraćanju ne vidi nove migracije, pa njegov `migrate up` ništa ne radi.
- Ne uspe ni vraćanje: API možda ne radi; ispis sadrži `docker compose ps`, a popravlja se ručno.
- Prvi deploy nema na šta da se vrati.

Ručno vraćanje na neku stariju verziju je isto kao deploy: `./deploy/deploy.sh <stariji tag>`.

Ako je deploy doneo izmenu u `deploy/host/`, ponovo pokreni `sudo ./deploy/host/install.sh`.

Migracije se ne vraćaju, ni automatski ni ručno. Svaka mora da radi sa verzijom servera koja je u produkciji (ADR 0005); vraćanje preko više verzija unazad treba proveriti pre pokretanja.

### Ažuriranje Postgres-a i Caddy-ja

`deploy.sh` ih ne dira. Nova manja verzija (`postgres:18`, `caddy:2`) se uzima namerno, posle backup-a:

```sh
docker compose -f deploy/compose.prod.yaml pull postgres caddy
docker compose -f deploy/compose.prod.yaml up -d
```

Nova glavna verzija Postgres-a (npr. 19) traži dump i restore, ne samo novi image.

## Automatski deploy

Posle svakog image-a sa `main`-a, job `deploy` u `.github/workflows/backend-image.yml` se SSH-om poveže na VM kao `ubuntu` i pošalje commit SHA. Ključ za to u `authorized_keys` sme da pokrene samo `deploy/ci-deploy.sh`: skripta prihvata samo pun commit SHA i poziva `deploy.sh`, sve ostalo odbija. Bez terminala, prosleđivanja portova i agenta (`restrict`).

- Deploy-uje se samo kad push na `main` dira `backend/` ili sam workflow. Izmena samo u `deploy/` stiže na VM sa sledećim deploy-em (`git pull`); odmah: ručno `./deploy/deploy.sh <trenutni tag>`.
- Dva deploy-a ne idu istovremeno. U GitHub-u `backend-image` sa `main`-a radi jedan po jedan: novi čeka, a od više njih koji čekaju ostaje samo najnoviji (ostali se otkazuju, pa njihov image se ni ne pravi). Na VM-u ih čuva lock koji deli i ručni deploy.
- Deploy na VM-u ne zavisi od SSH veze: ako se job otkaže ili veza pukne, deploy se završi, a njegov ispis ostaje u `/tmp/sz-deploy.*`.
- Neuspeo deploy obara workflow, i kad je automatsko vraćanje uspelo. U *Summary* job-a su poslednji redovi ispisa sa VM-a, a poslednji kaže šta sada radi (*Deploy i vraćanje*).
- Ponovno pokretanje starog `backend-image` run-a u *Actions* ponovo deploy-uje **njegov** commit, tj. vraća stariju verziju.
- Ručni deploy i vraćanje rade kao i ranije (*Deploy i vraćanje*).

### Privremeno isključivanje

```sh
gh variable set AUTO_DEPLOY --body off -R alexbukvic2/sz-app   # isključi
gh variable delete AUTO_DEPLOY -R alexbukvic2/sz-app           # ponovo uključi
```

Image se i dalje pravi, a job `deploy` je *skipped*; deploy se tada radi ručno. Već pokrenut deploy ovo ne zaustavlja. Da CI potpuno izgubi pristup VM-u: na VM-u obriši red `sz-app-ci-deploy` iz `~/.ssh/authorized_keys`.

### Podešavanje ključa

Radi se jednom (i pri zameni ključa). Na laptopu, u privremenom folderu:

```sh
mkdir ~/sz-ci-key && cd ~/sz-ci-key
ssh-keygen -t ed25519 -N '' -C sz-app-ci-deploy -f sz-app-ci-deploy
cat sz-app-ci-deploy.pub
```

Na VM-u, u editoru, u `~/.ssh/authorized_keys` dodaj **jedan** red: opcije, pa ceo javni ključ.

```text
restrict,command="/opt/sz-app/deploy/ci-deploy.sh" ssh-ed25519 AAAA... sz-app-ci-deploy
```

Javni ključ VM-a, da CI ne veruje bilo kom serveru na tom imenu (na VM-u):

```sh
echo "api.staza.hexagonon.net $(cut -d' ' -f1,2 /etc/ssh/ssh_host_ed25519_key.pub)"
```

Nazad na laptopu: environment `production` sa deploy-em samo sa `main`-a, pa ključ i host key u GitHub:

```sh
gh api -X PUT repos/alexbukvic2/sz-app/environments/production \
  -F 'deployment_branch_policy[protected_branches]=false' \
  -F 'deployment_branch_policy[custom_branch_policies]=true'
gh api -X POST repos/alexbukvic2/sz-app/environments/production/deployment-branch-policies -f name=main
gh secret set DEPLOY_SSH_KEY --env production -R alexbukvic2/sz-app < sz-app-ci-deploy
gh variable set DEPLOY_KNOWN_HOSTS -R alexbukvic2/sz-app --body 'api.staza.hexagonon.net ssh-ed25519 AAAA...'
```

Provera da ključ ne može ništa drugo (oba moraju da ispišu `refused: expected a full commit SHA`):

```sh
ssh -i sz-app-ci-deploy -o IdentitiesOnly=yes ubuntu@api.staza.hexagonon.net
ssh -i sz-app-ci-deploy -o IdentitiesOnly=yes ubuntu@api.staza.hexagonon.net 'cat deploy/.env'
cd ~ && rm -r ~/sz-ci-key
```

Privatni ključ postoji samo u GitHub secret-u; za novi ključ ponovi ove korake i obriši stari red iz `authorized_keys`. Prvi automatski deploy stiže sa sledećim push-em na `main` koji dira `backend/`; da se proveri odmah, ponovo pokreni **najnoviji** `backend-image` run sa `main`-a.

## Logovi

Svi kontejneri pišu u journald (Docker `journald` driver). Journald briše unose starije od **14 dana** i drži najviše 1 GB (`host/journald.conf`). To je rok čuvanja logova (ZZPL). Logovi se ne šalju u spoljni servis.

```sh
docker compose -f deploy/compose.prod.yaml logs -f server
journalctl -t sz-app-server-1 --since "1 hour ago"
journalctl -t sz-backup        # noćni backup
journalctl -t sz-disk          # provera diska
journalctl -t sz-cert          # provera sertifikata
```

## Alarmi

Svi alarmi stižu na e-mail. Na telefonu: filter u mail aplikaciji koji za e-mailove sa Better Stack-a i healthchecks.io-a daje notifikaciju (ili push iz Better Stack aplikacije, ako ga besplatan plan daje).

| Šta | Gde | Kada javlja |
|---|---|---|
| API ne radi | Better Stack, provera `/health` na 3 min | Odgovor nije 200 |
| TLS sertifikat | healthchecks.io `sz-app cert`, provera u 09:00 | Manje od 14 dana do isteka (Caddy ga obnavlja 30 dana ranije, pa to znači da obnova ne uspeva), ili ping ne stigne |
| Backup | healthchecks.io `sz-app backup` | Skripta javi grešku, ili ping ne stigne do 05:00 |
| Disk | healthchecks.io `sz-app disk` | Disk preko 80%, ili ping ne stigne 30 min (VM ne radi) |

## Backup

Svake noći u 03:00 (Europe/Belgrade) `backup.sh` pravi `pg_dump --format=custom`, šifruje ga javnim `age` ključem i šalje u R2 bucket `sz-app-backups`: uvek u `daily/`, nedeljom i u `weekly/`, prvog u mesecu i u `monthly/`. Privatni ključ nije na VM-u: čuva se u password manager-u i odštampan.

Skripta nikad ne briše. Stare backup-e briše R2 lifecycle, a bucket lock sprečava da ih bilo ko obriše ranije, pa ni ukradeni ključ sa VM-a:

| Prefiks | Lifecycle briše posle | Bucket lock |
|---|---|---|
| `daily/` | 8 dana | 7 dana |
| `weekly/` | 35 dana | 34 dana |
| `monthly/` | 190 dana | 189 dana |

### Vraćanje baze

1. Na laptopu, u privremenom folderu: preuzmi šifrovani dump preko VM-a (on ima rclone i R2 token, a fajl ostaje šifrovan) i dešifruj ga ključem iz password manager-a.

   ```sh
   rclone ls r2:sz-app-backups                       # na VM-u: izaberi fajl
   ssh sz-app 'rclone cat r2:sz-app-backups/daily/<fajl>.dump.age' > backup.dump.age
   pbpaste > key.txt && chmod 600 key.txt            # ceo ključ kopiran iz password manager-a
   age -d -i key.txt backup.dump.age > sz.dump
   ```

   `no identity matched` znači da ključ ne odgovara javnom ključu u `.env`.

2. Proba na praznoj bazi (radi se i posle prvog podešavanja):

   ```sh
   docker run -d --name restore-test -e POSTGRES_PASSWORD=test postgres:18
   until docker exec restore-test pg_isready -U postgres -q; do sleep 1; done
   docker cp sz.dump restore-test:/tmp/sz.dump
   docker exec restore-test pg_restore -U postgres -d postgres --create --no-owner /tmp/sz.dump
   docker run --rm --network container:restore-test \
     -e DATABASE_URL='postgres://postgres:test@127.0.0.1:5432/sz?sslmode=disable' \
     ghcr.io/alexbukvic2/sz-app-backend:<tag> migrate status
   docker rm -f restore-test
   ```

   Sve migracije treba da budu `applied`. Posle probe obriši privremeni folder, sa `key.txt`.

3. Pravo vraćanje u produkciju: `scp sz.dump` na VM, pa:

   ```sh
   cd /opt/sz-app
   docker compose -f deploy/compose.prod.yaml stop server
   docker compose -f deploy/compose.prod.yaml exec -T postgres \
     pg_restore -U sz -d sz --clean --if-exists < sz.dump
   docker compose -f deploy/compose.prod.yaml start server
   rm sz.dump
   ```

   Dump obriši i sa laptopa: sadrži lične podatke.

## Prvo podešavanje

Radi se jednom, ručno, ovim redom. Prvi put urađeno 21. 12. 2026.

### 1. VM u Oracle Cloud-u

Nalog je Pay As You Go, a sve ispod je u Always Free okviru. Pre svega: *Billing › Budgets* sa iznosom 1 € i alarmom na e-mail. Budžet se proverava jednom u 24 h, pa alarm kasni do jednog dana.

- Always Free daje najviše 2 VCN-a i ukupno 200 GB diska za **sve** VM-ove i boot volume-e u nalogu, i one koji nisu deo ovog projekta. Pre pravljenja proveri *Storage › Block Storage › Boot Volumes*.
- VCN `sz-app-vcn` (`10.1.0.0/16`) sa internet gateway-em, rutom `0.0.0.0/0` na njega i javnim subnetom `sz-app-public` (`10.1.0.0/24`). U security listi ingress: TCP 22, TCP 80, TCP 443 i UDP 443 sa `0.0.0.0/0`. Ako se VCN briše: internet gateway ne može da se obriše dok ga ruta koristi, pa prvo isprazni route table.
- *Compute › Instances › Create*: image **Canonical Ubuntu 24.04** (aarch64), shape **VM.Standard.A1.Flex**, 2 OCPU, 12 GB, boot volume 100 GB, subnet `sz-app-public`. Dodaj svoj javni SSH ključ (`~/.ssh/sz_app_oracle`; u `~/.ssh/config` host `sz-app`).
- Rezervisani javni IP, da DNS ne zavisi od restarta: na instanci *Networking › VNIC › IP administration*, kod primarne privatne IP adrese *Edit* › **Reserved public IP**. Ephemeral IP mora prvo da se ukloni (*No public IP*), pa da se dodeli rezervisani.

### 2. Cloudflare DNS

A zapis `api.staza` → rezervisani IP, **DNS only** (siva ikonica). Bez Cloudflare proxy-ja Caddy sam dobija i obnavlja sertifikat.

### 3. VM

Kao `ubuntu`, preko SSH-a:

```sh
sudo timedatectl set-timezone Europe/Belgrade

# Oracle Ubuntu image u iptables-u odbija sve osim SSH-a. Ovo se radi PRE instalacije
# Dockera, da `netfilter-persistent save` ne sačuva i Docker-ova pravila.
sudo iptables -I INPUT -p tcp -m multiport --dports 80,443 -j ACCEPT
sudo iptables -I INPUT -p udp --dport 443 -j ACCEPT
sudo netfilter-persistent save

sudo apt update && sudo apt -y upgrade
sudo apt -y install git age rclone unattended-upgrades
ls /var/run/reboot-required 2>/dev/null && sudo reboot
```

Docker Engine i Compose plugin iz Docker-ovog apt repoa (<https://docs.docker.com/engine/install/ubuntu/>):

```sh
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc
sudo tee /etc/apt/sources.list.d/docker.sources <<EOF
Types: deb
URIs: https://download.docker.com/linux/ubuntu
Suites: $(. /etc/os-release && echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}")
Components: stable
Signed-By: /etc/apt/keyrings/docker.asc
EOF
sudo apt update
sudo apt -y install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

sudo usermod -aG docker ubuntu     # odjavi se i ponovo prijavi
sudo git clone https://github.com/alexbukvic2/sz-app.git /opt/sz-app
sudo chown -R ubuntu:ubuntu /opt/sz-app
```

Posle instalacije Dockera **nikad** `sudo netfilter-persistent save`: sačuvao bi i Docker-ova pravila, koja Docker sam pravi pri svakom startu.

### 4. Ključ za šifrovanje backup-a

Na laptopu, ne na VM-u (`brew install age`):

```sh
mkdir ~/sz-key && cd ~/sz-key
age-keygen -pq=false -o sz-app-backup.key    # stariji age (< 1.3) nema -pq: izostavi ga
age-keygen -y sz-app-backup.key              # javni ključ, za .env
cd ~ && rm -r ~/sz-key                       # tek pošto je ključ u password manager-u
```

Ubuntu 24.04 ima `age` 1.1.1, koji ne zna post-kvantne ključeve (`age1pq1...`), pa ključ mora biti klasičan: javni ključ počinje sa `age1`, a ne `age1pq1`. Ceo fajl ide u password manager, plus odštampan primerak. Privatni ključ (`AGE-SECRET-KEY-1...`) se ne lepi nigde drugde, ni u chat; ako se to desi, napravi novi ključ.

### 5. R2

U Cloudflare dashboard-u, *R2 Object Storage*:

- Bucket `sz-app-backups`, location hint *Eastern Europe (EEUR)*.
- *Settings › Object lifecycle rules*: pravila `daily`, `weekly` i `monthly` za prefikse `daily/`, `weekly/` i `monthly/`, koja brišu objekte posle 8, 35 i 190 dana.
- *Settings › Bucket lock rules*: za iste prefikse, zadržavanje 7, 34 i 189 dana.
- *Manage API tokens › Create Account API token* `sz-app-backup-vm`: **Object Read & Write**, samo za bucket `sz-app-backups`. Secret se vidi samo jednom.

Na VM-u, u editoru (ne kroz komandnu liniju, da ključ ne ostane u istoriji) `~/.config/rclone/rclone.conf`, sa `chmod 600`:

```ini
[r2]
type = s3
provider = Cloudflare
access_key_id = <Access Key ID>
secret_access_key = <Secret>
endpoint = https://<account id>.r2.cloudflarestorage.com
acl = private
no_head = true
```

`no_head = true` je obavezan: zbog bucket lock-a R2 vraća verziju objekta, a rclone 1.60 iz Ubuntu-a posle upload-a proverava `HEAD ?versionId=...`, što R2 odbija sa `501 Not Implemented`. Integritet i dalje čuva `Content-MD5` uz upload.

Provera (prefiks `test/` nije zaključan):

```sh
echo proba | rclone rcat --s3-no-check-bucket r2:sz-app-backups/test/proba.txt
rclone ls r2:sz-app-backups
rclone delete r2:sz-app-backups/test
```

### 6. healthchecks.io

Projekat `sz-app`, integracija: e-mail. Tri provere:

| Provera | Raspored | Grace |
|---|---|---|
| `sz-app backup` | Cron `0 3 * * *`, Europe/Belgrade | 2 h |
| `sz-app disk` | Simple, 15 min | 15 min |
| `sz-app cert` | Simple, 1 dan | 1 h |

Ping URL-ovi idu u `.env` (korak 7). Nova provera ne šalje alarme dok ne stigne prvi ping.

### 7. `.env` i prvi deploy

```sh
cd /opt/sz-app/deploy
cp prod.env.example .env && chmod 600 .env
sed -i "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=$(openssl rand -base64 32)|" .env
nano .env       # BACKUP_AGE_RECIPIENT i HC_*_URL; BACKEND_IMAGE_TAG upisuje deploy.sh
cd /opt/sz-app
./deploy/deploy.sh <commit SHA>
```

Lozinka baze se ne čuva drugde: backup se vraća i u bazu sa novom lozinkom. Image (`ghcr.io/alexbukvic2/sz-app-backend`) je javan, pa VM ne treba GHCR token. Pri prvom deploy-u Caddy 10–30 s dobija sertifikat, pa prve provere `/health` ne uspevaju.

Zatim Better Stack Uptime (tek sada, da odmah ne javi pad): monitor `https://api.staza.hexagonon.net/health`, „URL becomes unavailable", provera na 3 min, e-mail. Alarm za istek sertifikata i domena besplatan plan nema; sertifikat pokriva `cert-check.sh`.

### 8. Podešavanja VM-a, cron i provere

```sh
sudo /opt/sz-app/deploy/host/install.sh   # SSH samo ključem, journald, ažuriranja, cron
/opt/sz-app/deploy/backup.sh              # prvi backup odmah; u healthchecks.io treba da bude zelen
/opt/sz-app/deploy/cert-check.sh          # i `sz-app cert` postaje zelen
```

Pre odjave proveri iz drugog terminala da prijava ključem i dalje radi (`ssh sz-app true`).

- R2 ključ ne može da obriše backup: `rclone deletefile r2:sz-app-backups/daily/<fajl>` mora da padne sa `ObjectLockedByBucketPolicy` (409).
- Proba vraćanja: *Backup › Vraćanje baze*, koraci 1 i 2.
- Better Stack: monitor je zelen.
- Spolja: `curl -i https://api.staza.hexagonon.net/health` vraća 200, `http://` preusmerava na `https://`, a Postgres i server nisu dostupni spolja (`nc -zv <IP> 5432` i `8080` ne uspevaju).

### 9. Automatski deploy

*Automatski deploy › Podešavanje ključa*.

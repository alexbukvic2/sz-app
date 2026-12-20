# Produkcija

Backend i Postgres rade na jednom Oracle Cloud VM-u (Always Free, Ampere A1, arm64) preko Docker Compose-a. Caddy ispred servera daje HTTPS sa Let's Encrypt sertifikatom. API je na `https://api.staza.hexagonon.net`, a `/health` je dostupan spolja.

| Fajl | Namena |
|---|---|
| `compose.prod.yaml` | `postgres`, `migrate` (jednokratno `server migrate up`), `server`, `caddy` |
| `Caddyfile` | HTTPS i prosleđivanje na `server:8080`; bez access loga (nema IP adresa) |
| `prod.env.example` | Šablon za `deploy/.env` na VM-u |
| `deploy.sh` | Deploy jednog image taga, sa proverom `/health` |
| `backup.sh` | Noćni backup: `pg_dump` → `age` → R2, ping na healthchecks.io |
| `disk-check.sh` | Disk preko 80% → alarm preko healthchecks.io |
| `lib.sh` | Zajedničko za skripte: učitava `.env`, ping na healthchecks.io |
| `host/` | Podešavanja samog VM-a (cron, journald, SSH, automatska ažuriranja) i `install.sh` koji ih postavlja |

Image backenda pravi CI (`.github/workflows/backend-image.yml`) na svaki push na `main` koji dira `backend/`: `ghcr.io/alexbukvic2/sz-app-backend:<commit SHA>`, a za tag `backend/vX.Y.Z` i `:vX.Y.Z`. Deploy je ručan.

## Deploy i vraćanje

Na VM-u, kao `ubuntu`:

```sh
cd /opt/sz-app
./deploy/deploy.sh <commit SHA ili vX.Y.Z>
```

Skripta povlači repo, upisuje tag u `deploy/.env`, povlači image backenda, pokreće `up -d` (prvo migracije, pa server) i čeka da `/health` vrati 200. Na kraju ispiše komandu za vraćanje na prethodni tag.

Ako je deploy doneo izmenu u `deploy/host/`, ponovo pokreni `sudo ./deploy/host/install.sh`.

Migracije se ne vraćaju same. Vraćanje na stariji image posle migracije koja menja postojeće tabele mora da se proveri pre deploy-a.

### Ažuriranje Postgres-a i Caddy-ja

`deploy.sh` ih ne dira. Nova manja verzija (`postgres:18`, `caddy:2`) se uzima namerno, posle backup-a:

```sh
docker compose -f deploy/compose.prod.yaml pull postgres caddy
docker compose -f deploy/compose.prod.yaml up -d
```

Nova glavna verzija Postgres-a (npr. 19) traži dump i restore, ne samo novi image.

## Logovi

Svi kontejneri pišu u journald (Docker `journald` driver). Journald briše unose starije od **14 dana** i drži najviše 1 GB (`host/journald.conf`). To je rok čuvanja logova (ZZPL). Logovi se ne šalju u spoljni servis.

```sh
docker compose -f deploy/compose.prod.yaml logs -f server
journalctl -t sz-app-server-1 --since "1 hour ago"
journalctl -t sz-backup        # noćni backup
journalctl -t sz-disk          # provera diska
```

## Alarmi

Svi alarmi stižu na e-mail. Na telefonu: filter u mail aplikaciji koji za e-mailove sa Better Stack-a i healthchecks.io-a daje notifikaciju (ili push iz Better Stack aplikacije, ako ga besplatan plan daje).

| Šta | Gde | Kada javlja |
|---|---|---|
| API ne radi | Better Stack, provera `/health` na 3 min | Odgovor nije 200 |
| TLS sertifikat | Better Stack | 14 dana pre isteka |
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

1. Na laptopu, sa privatnim ključem: preuzmi i dešifruj dump.

   ```sh
   rclone copy r2:sz-app-backups/daily/<fajl>.dump.age .
   age -d -i sz-app-backup.key <fajl>.dump.age > sz.dump
   ```

2. Proba na praznoj bazi (radi se i posle prvog podešavanja):

   ```sh
   docker run -d --name restore-test -e POSTGRES_PASSWORD=test postgres:18
   docker cp sz.dump restore-test:/tmp/sz.dump
   docker exec restore-test pg_restore -U postgres -d postgres --create --no-owner /tmp/sz.dump
   docker run --rm --network container:restore-test \
     -e DATABASE_URL='postgres://postgres:test@127.0.0.1:5432/sz?sslmode=disable' \
     ghcr.io/alexbukvic2/sz-app-backend:<tag> migrate status
   docker rm -f restore-test
   ```

   Sve migracije treba da budu `applied`.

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

Radi se jednom, ručno, ovim redom.

### 1. VM u Oracle Cloud-u

- *Compute › Instances › Create*: image **Canonical Ubuntu 24.04** (aarch64), shape **VM.Standard.A1.Flex**, 2 OCPU, 12 GB. Boot volume 100 GB (Always Free daje ukupno 200 GB). Dodaj svoj javni SSH ključ.
- *Networking › Reserved public IPs*: rezerviši IP i dodeli ga VM-u, da DNS ne zavisi od restarta.
- U security listi subneta dodaj ingress: TCP 80, TCP 443 i UDP 443 sa `0.0.0.0/0`. Port 22 već postoji.

### 2. Cloudflare DNS

A zapis `api.staza` → rezervisani IP, **DNS only** (siva ikonica). Bez Cloudflare proxy-ja Caddy dobija svoj sertifikat, a Better Stack proverava baš njega.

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
```

Docker Engine i Compose plugin iz Docker-ovog apt repoa, po <https://docs.docker.com/engine/install/ubuntu/>, pa:

```sh
sudo usermod -aG docker ubuntu     # odjavi se i ponovo prijavi
sudo git clone https://github.com/alexbukvic2/sz-app.git /opt/sz-app
sudo chown -R ubuntu:ubuntu /opt/sz-app
```

### 4. Ključ za šifrovanje backup-a

Na laptopu, ne na VM-u:

```sh
age-keygen -pq=false -o sz-app-backup.key    # stariji age (< 1.3) nema -pq: izostavi ga
```

Ubuntu 24.04 ima `age` 1.1.1, koji ne zna post-kvantne ključeve (`age1pq1...`), pa ključ mora biti klasičan: javni ključ počinje sa `age1`, a ne `age1pq1`. Ceo fajl ide u password manager, plus odštampan primerak. Javni ključ ide u `.env` (korak 7), a fajl sa laptopa se briše.

### 5. R2

U Cloudflare dashboard-u, *R2*:

- Bucket `sz-app-backups`.
- *Settings › Object lifecycle rules*: po jedno pravilo za `daily/`, `weekly/` i `monthly/`, koje briše objekte posle 8, 35 i 190 dana.
- *Settings › Bucket lock rules*: za iste prefikse, zadržavanje 7, 34 i 189 dana.
- *Manage API tokens › Create*: **Object Read & Write**, samo za bucket `sz-app-backups`. Zapiši Access Key ID, Secret i endpoint `https://<account id>.r2.cloudflarestorage.com`.

Na VM-u, u editoru (ne kroz komandnu liniju, da ključ ne ostane u istoriji) `~/.config/rclone/rclone.conf`, sa `chmod 600`:

```ini
[r2]
type = s3
provider = Cloudflare
access_key_id = <Access Key ID>
secret_access_key = <Secret>
endpoint = https://<account id>.r2.cloudflarestorage.com
acl = private
```

### 6. healthchecks.io i Better Stack

- healthchecks.io: check `sz-app backup` (schedule `0 3 * * *`, Europe/Belgrade, grace 2 h) i `sz-app disk` (period 15 min, grace 15 min). Ping URL-ovi idu u `.env`. Integracija: e-mail.
- Better Stack Uptime: monitor `https://api.staza.hexagonon.net/health`, „URL becomes unavailable", provera na 3 min, SSL alarm 14 dana pre isteka, e-mail.

### 7. `.env` i prvi deploy

```sh
cd /opt/sz-app
cp deploy/prod.env.example deploy/.env && chmod 600 deploy/.env
openssl rand -base64 32            # lozinka za POSTGRES_PASSWORD
```

Popuni `deploy/.env`. Image se pravi kad prvi commit koji dira `backend/` stigne na `main`. Posle prvog builda u GitHub-u, *Packages › sz-app-backend › Package settings › Change visibility › Public*, da VM može da ga povuče bez tokena. Zatim:

```sh
./deploy/deploy.sh <commit SHA>
```

### 8. Podešavanja VM-a, cron i provere

```sh
sudo /opt/sz-app/deploy/host/install.sh   # SSH samo ključem, journald, ažuriranja, cron
/opt/sz-app/deploy/backup.sh              # prvi backup odmah; u healthchecks.io treba da bude zelen
```

Pre odjave proveri iz drugog terminala da prijava ključem i dalje radi.

- R2 ključ ne može da obriše backup: `rclone deletefile r2:sz-app-backups/daily/<fajl>` mora da padne sa `ObjectLockedByBucketPolicy` (409).
- Proba vraćanja: *Backup › Vraćanje baze*, koraci 1 i 2.
- Better Stack: monitor je zelen i prikazuje datum isteka sertifikata.
- Spolja: `curl -i https://api.staza.hexagonon.net/health` vraća 200, a Postgres nije dostupan spolja (`nc -zv <IP> 5432` ne uspeva).

# Stambena zajednica

Aplikacija za upravljanje stambenim zajednicama u Srbiji: članstvo, prijava kvarova, glasanje, sednice, dokumenta i finansije. Pojmovi prate Zakon o stanovanju i održavanju zgrada.

## Language

### Zgrada i vlasništvo

**Stambena zajednica (SZ)**:
Pravno lice koje čine svi vlasnici posebnih delova jedne zgrade (ili ulaza). Osnovna jedinica kojoj sve u aplikaciji pripada. Prepoznaje se po matičnom broju iz registra; ista SZ ne može postojati dva puta.
_Avoid_: zgrada, skupština stanara, kućni savet

**Posebni deo**:
Posebna funkcionalna celina u zgradi: stan, poslovni prostor, garaža, garažno mesto ili garažni boks. Nosilac prava glasa.
_Avoid_: stan (kada se misli na bilo koji posebni deo), jedinica

**Zajednički deo**:
Deo zgrade koji ne pripada nijednom posebnom delu: lift, ulaz, stepenište, krov, garažna rampa, interfon. Svaka SZ ima svoj spisak zajedničkih delova.
_Avoid_: element, zajednička prostorija (kada se misli na bilo koji zajednički deo)

**Šablon zajedničkih delova**:
Ponuđeni spisak uobičajenih zajedničkih delova iz kog upravnik pri osnivanju SZ bira one koji postoje u zgradi.

**Vlasnik**:
Osoba koja ima vlasništvo ili suvlasnički udeo nad posebnim delom.
_Avoid_: stanar (kada se misli na vlasnika)

**Udeo**:
Deo vlasništva jednog vlasnika nad posebnim delom. Suvlasnici dele glas posebnog dela srazmerno udelima.

### Ljudi i pristup

**Korisnik**:
Osoba sa nalogom u aplikaciji. Sam nalog ne daje nikakva prava ni u jednoj SZ.
_Avoid_: nalog, user

**Članstvo**:
Veza korisnika sa posebnim delom u određenoj SZ. Korisnik može imati više članstava, u jednoj ili više SZ.

**Prestanak članstva**:
Kraj članstva, koji određuje upravnik ili sam član. Prestalo članstvo ostaje zabeleženo, sa datumom, uz glasove i prijave kvarova koji su dati na osnovu njega.
_Avoid_: pripadnost

**Vrsta članstva**:
Osnov po kome je korisnik vezan za posebni deo: Vlasnik, Član domaćinstva ili Zakupac. Iz nje se izvodi pravo glasa.
_Avoid_: rola (za ovo značenje), stanar

**Zabrana zastupanja**:
Izjava vlasnika da član domaćinstva ili zakupac ne sme da glasa umesto njega.

**Upravnik**:
Korisnik koji upravlja SZ: dodeljuje članstva, organizuje glasanja i sednice, obrađuje prijave kvarova. Svaka SZ u svakom trenutku ima tačno jednog upravnika. Upravnik može, ali ne mora, imati članstvo u toj SZ: biti upravnik ne daje pravo glasa. Jedan korisnik može biti upravnik u više SZ (profesionalni upravnik).
_Avoid_: admin, predsednik skupštine

**Primopredaja upravnika**:
Prenos uloge upravnika jedne SZ sa jednog korisnika na drugog. Važi tek kad je novi upravnik prihvati; do tada je prethodni upravnik može povući. Posle primopredaje prethodni upravnik više nema prava upravnika u toj SZ. Kad prethodni upravnik nije dostupan, primopredaju sprovodi Operater na osnovu odluke skupštine.

**Operater**:
Onaj ko vodi aplikaciju. Odobrava zahteve za osnivanje SZ i nema nikakva prava unutar SZ.
_Avoid_: superadmin, admin

**Zahtev za osnivanje SZ**:
Zahtev korisnika da osnuje jednu konkretnu SZ i postane njen upravnik. Operater ga odobrava ili odbija. Korisnik može podneti više zahteva, za različite SZ.
_Avoid_: zahtev za upravnika

**Pozivni kod**:
Kod vezan za jedan posebni deo i vrstu članstva, kojim korisnik sam stiče članstvo u tom delu. Važi za jednog korisnika i ističe posle određenog roka. Upravnik ga može poništiti.

**Zahtev za članstvo**:
Zahtev korisnika da dobije članstvo u posebnom delu, koji upravnik odobrava ili odbija.

### Odlučivanje

**Sednica**:
Zakazani sastanak skupštine SZ sa dnevnim redom i zapisnikom.
_Avoid_: sastanak, zbor

**Izjašnjavanje van sednice**:
Odlučivanje pisanim ili elektronskim izjavama vlasnika, bez održavanja sednice, sa rokom za glasanje.
_Avoid_: anketa, onlajn glasanje

**Glasanje**:
Postupak odlučivanja o jednom predlogu, kao tačka dnevnog reda sednice ili kao izjašnjavanje van sednice. Predlog je zaključan dok glasanje traje.
_Avoid_: anketa

**Predlog**:
Tekst i prilozi (npr. ponuda izvođača) o kojima se glasa. Izmena predloga znači novo glasanje.

**Glas**:
Izjašnjavanje za jedan posebni deo u jednom glasanju (za, protiv, uzdržan). Pripada posebnom delu, ne korisniku.

**Izvor glasa**:
Kako je glas dat: lično (iz aplikacije) ili uneo upravnik, na osnovu potpisane pisane izjave ili glasanja prisutnog vlasnika na sednici. Glas koji je uneo upravnik uvek ima dokaz.

**Vrsta odluke**:
Kategorija predmeta glasanja (redovna, raspolaganje zajedničkim delovima, kredit, profesionalni upravnik...) koja određuje potrebnu većinu i ko sme da glasa.

**Pravila vlasnika**:
Akt SZ koji može propisati drugačije većine od zakonskih.

**Kvorum**:
Najmanji broj glasova koji mora učestvovati da bi odlučivanje bilo punovažno.

**Odluka**:
Ishod zatvorenog glasanja, sa utvrđenim kvorumom, većinom i pojedinačnim glasovima.

**Nedostupni vlasnik**:
Vlasnik koji je propustio tri uzastopne uredno zakazane sednice bez obrazloženja; njegov glas se ne računa u kvorum.

**Zapisnik**:
Zvanični zapis sednice ili izjašnjavanja: učesnici, tok, rezultati i kako je ko glasao.

**Obaveštenje o sednici**:
Poziv na sednicu sa dnevnim redom koji se ističe u zajedničkom prostoru najmanje tri dana unapred.

### Kvarovi

**Prijava kvara**:
Prijava člana SZ (bilo koje vrste članstva) ili upravnika da je nešto u zajedničkim delovima zgrade neispravno. Obično navodi zajednički deo; ako ga nema na spisku SZ, prijava ide bez njega. Kvarovi unutar posebnog dela nisu prijave kvara.
_Avoid_: tiket, reklamacija

**Status prijave**:
Prijavljen, Viđen (upravnik je otvorio prijavu), U radu, Rešen ili Odbijen. Rešena prijava se ne otvara ponovo; ako se kvar vrati, pravi se nova prijava.

**Duplikat**:
Prijava kvara za kvar koji je već prijavljen i nije rešen. Upravnik je odbija i navodi postojeću prijavu.

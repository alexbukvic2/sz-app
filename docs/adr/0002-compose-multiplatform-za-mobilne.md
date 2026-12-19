# Kotlin/Compose Multiplatform za Android i iOS, poseban web za upravnika

Projekat razvija jedan programer, pa bi tri native klijenta (SwiftUI, Jetpack Compose, web) utrostručila posao za svaku funkciju. Android i iOS delimo kroz Kotlin/Compose Multiplatform (zajednička logika i UI). Web nije klon mobilne aplikacije nego panel za upravnika (finansije, dokumenta, zapisnici). Stanari mobilnu aplikaciju koriste pretežno za obaveštenja, prijavu kvarova i glasanje.

## Considered Options

- Tri native klijenta: najbolji osećaj na svakoj platformi, ali trostruki posao.
- Flutter: zreliji cross-platform, ali Dart i slabija integracija sa native kodom kad zatreba.
- Samo PWA: najjeftinije, ali slabije push notifikacije na iOS-u i nema prisustva u prodavnicama.

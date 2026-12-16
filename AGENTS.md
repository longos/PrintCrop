# AGENTS.md — zasady pracy nad PrintCrop

## Źródło prawdy
Przeczytaj PLAN.md i aktualny stan repozytorium przed zmianami. PLAN.md definiuje wymagania i priorytety. Ten plik definiuje zasady pracy. Dokumentuj istotne decyzje i odstępstwa; nie zmieniaj wymagań samodzielnie.

## Zasady techniczne
- Najpierw P0, małe pionowe przyrosty z testami. Nie implementuj P1/P2 kosztem MVP.
- Nigdy nie rekompresuj finalnego JPEG, nie skaluj go i nie modyfikuj oryginałów. W razie niemożności bezstratnej operacji zakończ ją jawnym błędem.
- Rozdziel logikę domenową, integrację JPEG, I/O i UI. Backend Go pozostaje autorytatywnym źródłem geometrii eksportu; frontend nie może stosować innego algorytmu zaokrągleń.
- Preferuj prostą implementację, standard library Go i minimalną liczbę zależności. Nie dodawaj CGO do silnika JPEG bez uzasadnienia pomiarami (Wails może mieć własne zależności natywne).
- Nie uruchamiaj poleceń przez shell z danymi użytkownika; sprawdzaj ścieżki i błędy. Ogranicz pamięć, liczbę procesów i kolejki. Uwzględniaj anulowanie i nie blokuj UI.
- Przed użyciem API biblioteki sprawdź dokumentację dla faktycznie wybranej wersji. Nie wymyślaj API.
- Brak telemetrii, usług zewnętrznych i przesyłania zdjęć. Nie dodawaj zależności pobieranych w runtime.
- Kod, identyfikatory i komentarze po angielsku; dokumentacja projektowa po polsku. UI przygotuj co najmniej w języku polskim; nie rozbudowuj systemu lokalizacji w MVP bez potrzeby.

## Workflow
1. Sprawdź git status, istniejące pliki, dostępne narzędzia i bieżące punkty PLAN.md.
2. Wybierz najbliższy niezrealizowany etap P0 i zapisz krótki zakres.
3. Implementuj wraz z testami; nie zmieniaj niezwiązanych plików.
4. Uruchom odpowiednie testy, formatowanie, lint i build. Dla Go minimum gofmt, go test ./..., go vet ./... gdy projekt na to pozwala. Dla frontendu typecheck/test/build zgodnie ze skryptami package.json.
5. Aktualizuj PLAN.md (odhaczaj wyłącznie zweryfikowane zadania), README i CHANGELOG.md, gdy jest to zasadne.
6. Raportuj zmiany, wyniki poleceń, ograniczenia i następny krok. Nie twierdź, że testy lub benchmarki wykonano, jeśli nie zostały uruchomione.

## Commity
Commity w repozytorium PrintCrop wykonuj wyłącznie w dedykowanym czacie „📦 PrintCrop — Git & Changelog”. W pozostałych czatach pozostaw zmiany bez commita.

## Oszczędzanie tokenów
- Domyślnie pracujemy na modelu GPT-6.2 Sol z poziomem wysiłku Medium.
- Jeśli uznasz, że zadanie wymaga Astry, zasugeruj użytkownikowi zmianę modelu. Wskaż konkretną wersję Astry i odpowiedni poziom wysiłku oraz krótko uzasadnij wybór. Decyzję o zmianie pozostaw użytkownikowi.
- Na początku wątku przeczytaj AGENTS.md i PLAN.md. Potem wracaj tylko do potrzebnych sekcji, chyba że pliki się zmieniły. Do ustalenia stanu prac używaj też git status i aktualnego kodu.
- Wyszukuj konkretne symbole i czytaj potrzebne fragmenty. Pomijaj katalogi zależności, cache i artefakty kompilacji, chyba że są potrzebne do diagnozy.
- Z długich logów pokazuj podsumowanie i istotne błędy. Przy seryjnych testach podawaj liczbę sukcesów i grupuj błędy według przyczyny. Zrzuty ekranu stosuj do weryfikacji wyglądu lub interakcji.
- Podczas diagnozy używaj małych, reprezentatywnych próbek. Pełną serię 201 zdjęć sprawdzaj przy zmianach wpływających na zgodność JPEG lub eksport oraz gdy wymaga tego kryterium akceptacji. Przy zmianach samego wyglądu pomiń tę dodatkową próbę.
- Zachowaj wymagane testy, kontrolę bezstratności i ochronę oryginałów. Oszczędzaj przede wszystkim na ilości powtarzanych danych i opisów.
- Raportuj krótko. Przy przekazaniu prac do nowego wątku zapisz w PLAN.md stan weryfikacji, otwarte problemy i najbliższy krok, bez powielania historii rozmowy.

## Bezpieczeństwo i decyzje
Nie usuwaj istniejących danych, nie resetuj zmian użytkownika, nie wykonuj force push, nie instaluj globalnie narzędzi ani nie używaj sudo bez zgody. Nie publikuj repozytorium ani nie podpisuj/notaryzuj aplikacji bez wyraźnego polecenia. Samodzielnie podejmuj odwracalne decyzje techniczne; pytaj o blokery dotyczące bezstratności, bezpieczeństwa danych, licencji albo zmiany stacku. Nie deklaruj natywnej zgodności ARM64 bez weryfikacji binariów. Zachowuj informacje licencyjne dystrybuowanych komponentów.

# AGENTS.md — zasady pracy nad PrintCrop

## Workflow

1. Na początku wątku przeczytaj AGENTS.md i PLAN.md oraz sprawdź stan Git, kod i potrzebne narzędzia. PLAN.md określa wymagania, architekturę i priorytety. W kolejnych krokach wracaj do potrzebnych sekcji.
2. Wybierz najbliższe otwarte zadanie P0 i zapisz krótki zakres. Pracuj małymi przyrostami z testami. Windows, Linux i macOS są obowiązkowe w P0. P1 i P2 realizuj po zabezpieczeniu MVP.
3. Uruchom odpowiednie testy, formatowanie, lint i build. Dla Go minimum gofmt, go test ./... i go vet ./..., gdy projekt na to pozwala. Dla frontendu użyj skryptów typecheck, test i build z package.json.
4. Od razu zwracaj użytkownikowi uwagę na potrzebę aktualizacji dokumentacji przy każdej zmianie lub propozycji zmiany architektury, koncepcji, wymagań lub zakresu, także zgłoszonej w trakcie pracy. Wskaż pliki i krótko opisz, co trzeba zmienić. Uzgodnione wymagania, zakres, architekturę i priorytety zapisuj w PLAN.md, zasady pracy w AGENTS.md. Aktualizuj README i CHANGELOG.md, gdy zmiana ich dotyczy.
5. Odhaczaj wyłącznie zweryfikowane zadania. Raportuj krótko zmiany, wykonane kontrole, ograniczenia i następny krok. Przy zmianie wątku zachowaj aktualny stan, otwarte problemy i najbliższy krok w PLAN.md. Szczegóły zakończonych prac dopisuj do historii wskazanej w planie.

## Zasady techniczne i bezpieczeństwo

- Przestrzegaj kontraktu eksportu z PLAN.md. W razie niemożności bezstratnej operacji zgłoś jawny błąd. Go jest jedynym źródłem geometrii eksportu.
- Rozdziel logikę domenową, integrację JPEG, I/O i UI. Preferuj prostą implementację, standard library Go i minimalne zależności. CGO w silniku JPEG wymaga uzasadnienia pomiarami. Wails może mieć zależności natywne. Przed użyciem API sprawdź dokumentację wybranej wersji.
- Sprawdzaj ścieżki i błędy. Nie przekazuj danych użytkownika do powłoki. Ogranicz pamięć, procesy i kolejki. Uwzględnij anulowanie i responsywność UI. Aplikacja nie używa usług zewnętrznych, nie przesyła zdjęć i nie pobiera zależności podczas działania.
- Pisz kod, identyfikatory i komentarze po angielsku, dokumentację projektową po polsku. UI ma obsługiwać co najmniej polski bez zbędnej rozbudowy lokalizacji w MVP.
- Podejmuj odwracalne decyzje samodzielnie. Pytaj o blokery dotyczące bezstratności, bezpieczeństwa danych, licencji lub zmiany stacku. Nie zmieniaj wymagań bez uzgodnienia ani plików poza zakresem. Zachowuj licencje dystrybuowanych komponentów i weryfikuj binaria przed deklarowaniem zgodności ARM64.
- Nie usuwaj istniejących danych, nie resetuj zmian użytkownika i nie wykonuj force push. Instalacja globalna i sudo wymagają zgody. Publikacja repozytorium, podpisywanie i notaryzacja wymagają wyraźnego polecenia.

## Commity

Commity wykonuj wyłącznie w dedykowanym czacie „📦 PrintCrop — Git & Changelog”. W pozostałych czatach pozostaw zmiany bez commita.

## Oszczędzanie tokenów

- Domyślnie GPT-6.2 Sol, Medium. Jeśli zadanie wymaga Astry, zasugeruj wersję i poziom wysiłku, krótko uzasadnij wybór i pozostaw decyzję użytkownikowi.
- Czytaj potrzebne fragmenty. Sięgaj do zależności, cache i artefaktów tylko w razie potrzeby. Z logów pokazuj wyniki i istotne błędy, grupując je przy testach seryjnych. Używaj zrzutów do sprawdzania wyglądu lub interakcji.
- Diagnozuj na reprezentatywnych próbkach. Pełne 201 zdjęć sprawdzaj przy zmianach zgodności JPEG lub eksportu oraz gdy wymaga tego kryterium akceptacji. Przy zmianie samego wyglądu pomiń tę dodatkową próbę. Zachowaj wszystkie wymagane kontrole.

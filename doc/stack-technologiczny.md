# Stack technologiczny i przepływy PrintCrop

## Architektura

PrintCrop jest lokalną aplikacją desktopową do ręcznego kadrowania JPEG. Go zarządza plikami, geometrią i eksportem. Svelte renderuje interfejs w systemowym WebView. Wails łączy warstwę natywną z JavaScriptem. Finalny JPEG powstaje przez transformację współczynników DCT w zewnętrznym procesie jpegtran. Aplikacja nie wymaga usług sieciowych podczas pracy.

| Warstwa | Technologia | Rola |
| --- | --- | --- |
| Backend | Go 1.27.5, biblioteka standardowa | Model zdjęć, geometria, metadane, I/O, anulowanie, kolejki i CLI |
| Desktop | Wails v3.0.0 | Okno WebView, natywne dialogi, wywołania metod Go z UI, serwowanie osadzonych zasobów |
| Frontend | Svelte 5.61.1, TypeScript 5.9.3 | Reaktywny stan, komponenty, obsługa gestów i skrótów |
| Budowanie UI | Vite 7.3.1, @sveltejs/vite-plugin-svelte 6.2.4 | Kompilacja komponentów Svelte i bundlowanie zasobów |
| Kontrola typów | svelte-check 4.3.5 | Sprawdzanie typów Svelte i TypeScript |
| Grafika UI | SVG, CSS, Pointer Events, IntersectionObserver | Ramka i maska kadru, gesty, wykrywanie widocznych podglądów |
| JPEG | libjpeg-turbo 3.2.1, jpegtran | Bezstratne kadrowanie i transformacje współczynników DCT |
| Testy | go test, go vet, race detector, node:test, czytnik C z libjpeg | Testy jednostkowe, integracyjne i porównanie współczynników JPEG |
| Pakowanie | Make, Python, CMake, GitHub Actions | Pakiety Windows x64, Linux x64 i macOS ARM64, kontrola architektury, źródło wersji i przygotowanie wydań |

Wersje Go i modułów zapisano w `go.mod` oraz `go.sum`, zależności UI w `frontend/package.json` i `frontend/package-lock.json`. README opisuje sprawdzone środowisko macOS ARM64. Wails używa natywnych frameworków macOS. Silnik JPEG jest wywoływany jako proces bez CGO. Kod C w `testdata/check-dct.c` służy do niezależnej kontroli testowej.

## Moduły i granice

- `desktop.go` udostępnia usługę `Desktop` przez Wails. Wariant desktopowy jest kompilowany z tagiem `desktop`. Zasoby `frontend/dist` są osadzane przez `go:embed`.
- `frontend/src/App.svelte` prowadzi nawigację, wybór, zatwierdzanie i raport. `Frame.svelte` renderuje obraz i SVG, obsługuje wskaźnik oraz widoczność. `model.ts` definiuje typy danych i wywołania `window.wails.Call.ByName`.
- `internal/app` łączy inspekcję, stan zdjęcia, podglądy i eksport. Stan serii istnieje w pamięci. Trwałe sesje i ustawienia pozostają w planie P1.
- `internal/crop` zawiera geometrię prostokątów półotwartych i mapowanie orientacji. Backend wyznacza ostateczne współrzędne.
- `internal/jpeg` analizuje JPEG, EXIF i znaczniki, przetwarza obsługiwane metadane oraz steruje jpegtran. Odrzuca nieobsługiwane struktury.
- `internal/filesystem` czyta ograniczone rozmiarem pliki i publikuje zweryfikowany wynik bez nadpisywania.
- `cmd/printcrop` to niezależny interfejs terminalowy korzystający z logiki Go.

## Wtyczki i integracje

Wtyczka Vite dla Svelte jest używana podczas budowania. Wails jest frameworkiem desktopowym i mostem komunikacyjnym, a jpegtran jest lokalnym silnikiem uruchamianym jako proces. Nie ma systemu wtyczek użytkownika ani zdalnych integracji. Systemowy WebView wykonuje frontend. Wbudowany dekoder `image/jpeg` Go jest używany do podglądów, a nie do zapisu finalnego kadru.

## Przepływ pracy użytkownika i danych

1. **Import.** UI wywołuje `Desktop.Open`. Dialog Wails wybiera folder lub pliki. `app.List` filtruje rozszerzenia, sortuje naturalnie i ogranicza serię do 10 000 plików. UI kolejno wywołuje `Load`. Backend odczytuje nagłówek, orientację EXIF, próbkowanie i zapisuje SHA-256 źródła.
2. **Kadrowanie.** UI przekazuje format, orientację, znormalizowany środek i skalę do `Edit`. Go mapuje prostokąt między orientacją wyświetlaną a surowym JPEG i wyrównuje początek do siatki iMCU wynikającej z próbkowania. UI rysuje zwrócone współrzędne w SVG. Zmiana kadru cofa zatwierdzenie.
3. **Podgląd.** Widoczne elementy żądają `Preview`. Backend szereguje dekodowanie i zwraca obraz jako adres data URL. Miniatury mają ograniczony cache (128 pozycji, 32 MiB). Podgląd odbitki wykonuje próbne kadrowanie jpegtran w pamięci. Kodowanie JPEG z pikseli dotyczy wyłącznie podglądów.
4. **Akceptacja.** `Mark` zmienia status na gotowy, pominięty lub do edycji. Odstępstwo proporcji wymaga indywidualnej zgody. Eksport zaznaczonych zdjęć może objąć niezatwierdzone kadry bez odstępstw po potwierdzeniu.
5. **Eksport.** `Export` uruchamia zadanie w tle. Dla każdego zdjęcia Go ponownie odczytuje źródło i sprawdza SHA-256. `exec.CommandContext` uruchamia jpegtran z argumentami bez powłoki. Silnik waliduje geometrię, próbkowanie i metadane. Wynik trafia do pliku tymczasowego, jest synchronizowany i sprawdzany przez SHA-256, po czym publikowany przez twarde dowiązanie bez nadpisania. UI odczytuje `Progress` i może wywołać `Cancel`. Anulowanie pozostawia już opublikowane pliki.

## Metadane i ograniczenia

Domyślny eksport zachowuje obsługiwane znaczniki, aktualizuje wybrane pola wymiarów i usuwa nieaktualne miniatury. Eksport Ultra HDR kadruje obraz główny i mapę wzmocnienia JPEG we współczynnikach DCT, gdy kadr spełnia warunki wyrównania obu obrazów. Go aktualizuje indeks MPF oraz katalog GContainer w XMP. Nieobsługiwane warianty MPF i Motion Photo blokują eksport z metadanymi. Opcja „Usuń dane prywatne” zachowuje ICC i techniczne oznaczenia kolorów. Dla obsługiwanego Ultra HDR zachowuje również mapę, techniczne XMP i parametry ISO 21496-1. Normalizuje orientację transformacją współczynników. W przypadku nieobsługiwanej warstwy wstrzymuje eksport. Gdy obrót wymaga pełnych iMCU, użytkownik musi świadomie dopasować kadr. Brak bezpiecznej transformacji kończy się błędem. Szczegóły obsługiwanych struktur opisuje [README](../README.md).

Limit wejścia i wyjścia to 64 MiB, a limit obrazu to 64 mln pikseli. Transformacje są szeregowane. Publikacja wymaga systemu plików obsługującego twarde dowiązania. Podgląd nie ma kalibracji kolorystycznej. Zachowanie DCT nie oznacza identyczności całego pliku JPEG bajt w bajt.

## Przepływ developerski

1. Zainstaluj zależności frontendowe poleceniem `npm ci --prefix frontend`. Do budowania pakietu i testów integracyjnych potrzebny jest lokalny libjpeg-turbo 3.2.1 z nagłówkami, `pkg-config`, `cjpeg` i `jpegtran`. Pierwsze pobranie modułów Go i pakietów npm wymaga sieci.
2. `make check` sprawdza formatowanie Go, uruchamia testy, vet i build. `make integration` uruchamia testy z tagiem `integration`. Czytnik C porównuje kwantyzację i współczynniki DCT. `go test -race -tags integration ./...` włącza detektor wyścigów.
3. `make frontend` wykonuje typecheck, testy Node i build Vite. `make build` buduje CLI. `make app` buduje frontend oraz przypięte narzędzia JPEG i korzysta z lokalnej ścieżki pakowania, zapisując także `bin/PrintCrop.app`.
4. Lokalny skrypt macOS tworzy `bin/PrintCrop.app`, dołącza jpegtran, libjpeg i licencje. GitHub Actions buduje przenośne pakiety na trzech systemach i uruchamia je po rozpakowaniu. [Instrukcja wydawania](wydawanie.md)

Stan weryfikacji i otwarte przypadki zgodności JPEG są w [PLAN.md](../PLAN.md). Zakres platformy i ograniczenia dystrybucji opisuje [README](../README.md).

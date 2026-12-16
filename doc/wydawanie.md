# Budowanie i wydawanie PrintCrop

## Pakiety

| System docelowy | Artefakt | Wymagania wykonawcze |
| --- | --- | --- |
| Windows 11 x64 | ZIP z folderem `PrintCrop` | Zainstalowany Microsoft Edge WebView2 Evergreen i system plików z twardymi dowiązaniami, np. NTFS. Uruchom `PrintCrop.exe` z rozpakowanego folderu. |
| Ubuntu 24.04 LTS x64 | TAR.GZ z folderem `PrintCrop` | Sesja graficzna, GTK4 i WebKitGTK 6.0 (`libgtk-4-1` i `libwebkitgtk-6.0-4`). Uruchom binarium `PrintCrop` z rozpakowanego folderu. |
| macOS ARM64 | ZIP z `PrintCrop.app` | Apple Silicon i systemowy WebKit. Minimalny cel linkowania to macOS 13.0. Test na minimalnej wersji pozostaje otwarty. |

Przenieś cały rozpakowany pakiet z sąsiadującym silnikiem i licencjami. Binariów nie podpisujemy ani nie notaryzujemy w tym workflow. CI buduje statycznie `jpegtran` z przypiętego archiwum źródłowego libjpeg-turbo, którego SHA-256 jest sprawdzane przed rozpakowaniem. Biblioteki WebView pozostają częścią systemu. [Licencje komponentów](licencje.md)

## Kontrole

Na PR-ach do `master` i pushach na `master` GitHub Actions tymczasowo buduje i testuje wyłącznie macOS ARM64. Macierz Windows i Linux jest wstrzymana. Budowanie obejmuje gofmt, testy i vet Go oraz typecheck, testy i build frontendu. Testy integracyjne używają syntetycznych zdjęć, `cjpeg` i niezależnego czytnika C do sprawdzenia DCT, kwantyzacji i zachowania oryginałów.

CI kontroluje architekturę, zależności natywne oraz pliki licencyjne. Następnie rozpakowuje dokładnie ten artefakt, który trafi do wydania, uruchamia z niego `jpegtran` bez katalogów narzędzi w PATH i startuje aplikację w trybie `--smoke-test`. Aplikacja kadruje syntetyczny JPEG i zamyka się po zamontowaniu Svelte i wywołaniu mostu Wails z natywnego WebView. Linux uruchamia ten test w Xvfb. Próba nie zastępuje testu skrótów, dialogów i importu w normalnej sesji użytkownika.

Na macOS działa także istniejąca ścieżka `make app` z libjpeg-turbo 3.2.1 zainstalowaną lokalnie. Aby odtworzyć pełną ścieżkę CI na wspieranym systemie, użyj Go z go.mod, Node z .node-version, Python 3.12+, CMake i Ninja oraz doinstaluj wymagania budowania podane w [workflow](../.github/workflows/ci.yml). Wykonaj:

```sh
npm ci --prefix frontend
npm run --prefix frontend typecheck
npm run --prefix frontend test
npm run --prefix frontend build
python3 scripts/jpeg-toolchain.py
python3 scripts/package.py ci
```

Na Windows uruchom polecenia z dostępnym GCC UCRT64 i Pythona dla Windows. Na Linuksie uruchom ostatnie polecenie w sesji graficznej lub z `xvfb-run -a dbus-run-session --`. Pakiety z tej ścieżki trafiają do `bin/release` po udanym teście uruchomienia.

## Nowa wersja

Automatyczne wydania obejmują obecnie tylko macOS ARM64.

1. Zmień [VERSION](../VERSION) na wyższe `major.minor.patch`. Ten plik jest źródłem numeru dla tagu, archiwów i pakietu macOS. Wewnętrzny numer kompilacji macOS zwiększa pierwszy człon o jeden zgodnie z wymaganiem dodatniego członu. Dodaj dokładnie jedną sekcję `## X.Y.Z — tytuł` w [CHANGELOG.md](../CHANGELOG.md).
2. Push na `master` musi przejść budowanie i próbę uruchomienia macOS. Przy zwykłej zmianie bez podbicia wersji ZIP trafia do artefaktów CI. Pierwsze dodanie VERSION z numerem widocznym już w historycznym README nie uruchamia wydania.
3. Zadanie publikujące tworzy wersję roboczą z opisem z CHANGELOG. Publikuje ją po wgraniu ZIP macOS i pliku `SHA256SUMS` oraz po sprawdzeniu ich sum na GitHubie. Tag `vX.Y.Z` odnosi się do testowanego SHA. Tylko zadanie publikujące ma `contents: write`.
4. Skrypt bierze ID nowej wersji roboczej bezpośrednio z odpowiedzi GitHuba. Ponowienie pomija istniejące publiczne wydanie albo wznawia wersję roboczą przy tym samym SHA. Konflikt tagu lub wersji roboczej z innym SHA kończy się błędem. Ponowienie przebiegu Actions uruchamia skrypt z commita przypisanego do tego przebiegu.

Po przywróceniu pozostałych systemów należy rozszerzyć zarówno pobieranie artefaktów, jak i listę platform przekazywaną do skryptu publikacji. Skrypt wymaga wpisu wyjątku LGPL w [NOTICE](../NOTICE), jeśli wydanie obejmuje pakiet Linux.

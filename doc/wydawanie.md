# Budowanie PrintCrop z kodu źródłowego

Użytkownik buduje pakiet lokalnie na docelowym systemie. GitHub Actions wykonuje kontrole kodu, w tym gofmt, go vet, testy Go, testy integracyjne JPEG, typecheck oraz testy frontendu. Testy integracyjne korzystają z syntetycznych zdjęć i przypiętej wersji narzędzi JPEG. Workflow ma tylko odczyt repozytorium i nie tworzy pakietów, artefaktów dystrybucyjnych ani wydań.

## Pakiety

| System docelowy | Wynik lokalny | Wymagania wykonawcze |
| --- | --- | --- |
| Windows 11 x64 | ZIP z folderem `PrintCrop` | Microsoft Edge WebView2 Evergreen i system plików z twardymi dowiązaniami, np. NTFS. Uruchom `PrintCrop.exe` z rozpakowanego folderu. |
| Ubuntu 24.04 LTS x64 | TAR.GZ z folderem `PrintCrop` | Sesja graficzna, GTK4 i WebKitGTK 6.0 (`libgtk-4-1` i `libwebkitgtk-6.0-4`). Uruchom binarium `PrintCrop` z rozpakowanego folderu. |
| macOS ARM64 | ZIP z `PrintCrop.app` | Apple Silicon i systemowy WebKit. Minimalny cel linkowania to macOS 13.0. Test na minimalnej wersji pozostaje otwarty. |

Przenoś cały pakiet wraz z silnikiem JPEG i licencjami. Lokalna ścieżka budowania nie wymaga konta dewelopera Apple. Stan weryfikacji poszczególnych systemów podaje [PLAN.md](../PLAN.md).

## Budowanie lokalne

Potrzebujesz Go z `go.mod`, Node z `.node-version` wraz z npm, Pythona 3.12+, CMake i Ninja. Doinstaluj też narzędzia dla systemu docelowego.

- macOS ARM64 — Xcode Command Line Tools. Skrót `make app`, który korzysta z tej samej ścieżki pakowania i zapisuje też `bin/PrintCrop.app`, opisuje [README](../README.md#macos-apple-silicon).
- Windows x64 — MSYS2 UCRT64 z GCC, CMake, Ninja i NASM oraz Python dla Windows. Polecenia uruchom z dostępnym narzędziem GCC UCRT64.
- Ubuntu x64 — `build-essential`, `pkg-config`, `nasm`, `libgtk-4-dev` i `libwebkitgtk-6.0-dev`. Ostatnie polecenie wykonaj w sesji graficznej lub z `xvfb-run -a dbus-run-session --` po instalacji Xvfb, xauth i dbus-x11.

W głównym katalogu repozytorium uruchom:

```sh
npm ci --prefix frontend
npm run --prefix frontend build
python3 scripts/jpeg-toolchain.py
python3 scripts/package.py local
```

Skrypt przygotowuje statyczny `jpegtran` z przypiętych źródeł libjpeg-turbo po sprawdzeniu SHA-256. Pakiet otrzymuje numer z `VERSION` i trafia do `bin/release` po lokalnych kontrolach oraz próbie uruchomienia z rozpakowanego archiwum. Próba obejmuje kadrowanie syntetycznego JPEG-a i działanie mostu Wails w WebView. [Licencje komponentów](licencje.md)

Przy podbiciu `VERSION` dodaj na górze changelogu wpis `## X.Y.Z — tytuł, RRRR-MM-DD` z datą przygotowania wersji. Starsze wpisy zachowaj w kolejności od najnowszego.

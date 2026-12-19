# PrintCrop

Aplikacja desktopowa do ręcznego kadrowania serii JPEG do odbitek. Działa lokalnie i otwiera oryginały tylko do odczytu. Wersję pakietów określa [VERSION](VERSION). Przygotowane warianty to Windows x64, Linux x64 i macOS ARM64. Stan ich weryfikacji jest w [PLAN.md](PLAN.md).

Pierwotnym autorem PrintCrop jest **Tomasz Drzymała**. Informacja o autorstwie i wyjątek LGPL dla pakietu Linux znajdują się w [NOTICE](NOTICE).

[Budowanie lokalne](doc/wydawanie.md) · [Licencje i autorstwo](doc/licencje.md) · [Stack technologiczny](doc/stack-technologiczny.md)

## Uruchomienie

Zbuduj pakiet lokalnie według [instrukcji budowania](doc/wydawanie.md), a następnie uruchom **PrintCrop.exe** na Windows, **PrintCrop** na Linuksie lub **PrintCrop.app** na macOS. Przenoś cały pakiet wraz z dołączonym silnikiem JPEG i licencjami. Wymagania systemowego WebView podaje [instrukcja budowania](doc/wydawanie.md#pakiety).

1. Kliknij **Otwórz folder** albo wybierz wiele zdjęć przez **Ctrl+O** lub **⌘O** na macOS. Import obejmuje pliki JPG i JPEG bez podfolderów. Nowy import zastępuje bieżącą serię po potwierdzeniu.
2. Domyślna odbitka ma format 10 × 15 cm. Wybierz zdjęcie w siatce. Dwuklik przełącza między siatką a widokiem pojedynczym. Zmieniaj format i orientację ramki w panelu po prawej.
3. Zmniejsz kadr suwakiem lub przeciągając prawy dolny narożnik. Przeciągnij kadr, żeby go przesunąć. Przy maksymalnym rozmiarze zakres ruchu może być zerowy. **Podgląd** pokazuje obraz z próbnego eksportu w pamięci.
4. Zatwierdzaj kadry pojedynczo lub potwierdź zbiorczą akceptację pozostałych. Zmiana kadru cofa akceptację. Pominięte zdjęcia, błędy i odstępstwa proporcji nie wchodzą do zbiorczego zatwierdzania.
5. Wybierz **Folder docelowy** inny niż źródłowy. Użyj **Eksportuj gotowe** albo zaznacz zdjęcia polami wyboru i potwierdź **Eksportuj zaznaczone**. Drugi tryb może objąć niezatwierdzone kadry. Odstępstwa od proporcji wymagają indywidualnej akceptacji.
6. Sprawdź raport. Nazwa pliku pozostaje bez zmian. Kolizja powoduje błąd danego zdjęcia. Anulowanie pozostawia już zapisane wyniki. Przed zamknięciem okna poczekaj na raport. Kadry i zatwierdzenia nie są zapamiętywane po zamknięciu.

| Skrót | Działanie |
| --- | --- |
| Ctrl+O / ⌘O | Wybierz pliki |
| Spacja | Zatwierdź i dalej |
| A / D | Poprzednie / pomiń |
| R / F | Obróć ramkę / resetuj kadr |
| P / Esc | Przełącz podgląd / wróć |
| Strzałki | Przesuń o krok siatki JPEG |

## Zestawienie chronologiczne odbitek

Po imporcie wybierz **Narzędzia → Zestawienie chronologiczne**, aby zapisać `zestawienie-chronologiczne.html` w katalogu docelowym. Polecenie działa przed edycją i zatwierdzeniem kadrów. Przed oboma rodzajami eksportu JPEG możesz również zaznaczyć zapis HTML dla zdjęć objętych tą operacją.

Otwórz zestawienie w Chrome. Miniatury całych oryginałów są osadzone w pliku, a nagłówki daty i godziny zmieniają kolejność sortowania. Czas pochodzi z EXIF DateTimeOriginal także podczas eksportu prywatnego. Pliki bez EXIF są zliczane i pomijane, a przy braku poprawnego czasu wiersz pozostaje na końcu. HTML i JPEG mają osobne wyniki w raporcie. [Szczegóły funkcji](doc/zestawienie-chronologiczne.md)

## Kopie dla fotografa

Po imporcie włącz **Usuń dane prywatne** nad paskiem eksportu. Domyślnie przełącznik jest wyłączony. Działa na podgląd odbitki i oba rodzaje eksportu w bieżącym oknie. Wybierz pusty folder, aby nie pomieszać kopii z wcześniejszymi plikami. Sprawdź tryb i liczbę zapisanych zdjęć w raporcie.

Tryb prywatny usuwa EXIF z GPS, IPTC, komentarze, miniatury i dane prywatne z XMP. Zachowuje osadzony profil ICC bajt w bajt oraz techniczne oznaczenia kolorów JPEG, w tym neutralny JFIF. W obsługiwanym Ultra HDR kadruje również mapę, zapisuje wyłącznie XMP potrzebne do jej interpretacji i zachowuje obsługiwane parametry ISO 21496-1 bajt w bajt. Profil ICC może zawierać własne pola opisowe, które również zostaną zachowane. Nazwa pliku, treść widoczna na zdjęciu oraz struktura kodowania JPEG nadal mogą ujawniać informacje. Kadrowanie bezstratne pozostawia też całe częściowo widoczne bloki przy krawędzi. Nie używaj kadrowania jako gwarancji usunięcia poufnych fragmentów.

Jeśli tryb prywatny zgłasza błąd warstwy, wyłącz **Usuń dane prywatne** i sprawdź **Podgląd odbitki**. Jeśli podgląd przejdzie, możesz świadomie zapisać kopię zawierającą dane prywatne. Jeśli błąd dotyczy siatki HDR, zmień kadr. Gdy oba tryby zgłaszają błąd, PrintCrop wstrzymuje zapis.

Orientację odtwarzamy z EXIF przez bezstratne obroty lub odbicia współczynników po przycięciu. Gdy niepełne bloki uniemożliwiają transformację, użyj **Do dopasowania**, następnie **Dopasuj kadr** i zatwierdź nowy prostokąt. Program nie zmienia zatwierdzonego kadru bez Twojej decyzji. Nie ma ponownej kwantyzacji, lecz plik wynikowy może mieć inny rozmiar i kodowanie entropijne.

Profil ICC kopiujemy bajt po bajcie, także gdy jest podzielony na kilka segmentów. Jeśli brakuje części profilu lub nagłówek nie przechodzi kontroli, eksport danego pliku kończy się błędem. Zdjęciom bez ICC nie przypisujemy profilu. Aplikacja nie konwertuje kolorów do sRGB. Przy odbitkach P3 warto potwierdzić, że laboratorium uwzględnia osadzone profile ICC, i zamówić odbitkę próbną.

## Budowanie z kodu źródłowego

### macOS (Apple Silicon)

Potrzebujesz Xcode Command Line Tools (`xcode-select --install`), Go w wersji z [go.mod](go.mod), Node.js w wersji z [.node-version](.node-version) wraz z npm, Pythona 3.12+ oraz CMake i Ninja.

Po sklonowaniu repozytorium wykonaj w jego głównym katalogu:

```sh
npm ci --prefix frontend
make app
open bin/PrintCrop.app
```

`make app` sprawdza Go i frontend, buduje statyczny `jpegtran` z przypiętych źródeł libjpeg-turbo 3.2.1 i uruchamia próbę z rozpakowanego ZIP. Gotowa aplikacja trafia do `bin/PrintCrop.app`, a ZIP do `bin/release`. Poprzedni pakiet aplikacji jest zachowywany w `.cache`. Pierwszy build wymaga sieci do pobrania zależności oraz źródeł libjpeg-turbo.

Opcjonalne kontrole dla deweloperów:

```sh
make check
make integration
PATH="$PWD/.cache/jpeg-toolchain/bin:$PATH" PRINTCROP_JPEG="$PWD/.cache/jpeg-toolchain" go test -race -tags integration ./...
```

Tworzenie archiwum ZIP i próbę uruchomienia opisuje [instrukcja budowania](doc/wydawanie.md). Polecenie `make icon` odtwarza dołączoną ikonę.

Opcjonalne `make build` tworzy narzędzie terminalowe `bin/tools/printcrop`. Wymaga ono jpegtran w PATH i nazwy pliku, np. `bin/tools/printcrop -- "Zdjęcia/Łódź 01.jpg"`. Podanie `-out Odbitki` przed `--` włącza zapis do istniejącego katalogu.

## Architektura i bezpieczeństwo

- `internal/crop` operuje na półotwartych prostokątach. Go skraca proporcje przez NWD, wyznacza rozmiar i wyrównuje początek na siatce iMCU surowego JPEG. Koniec może wypaść wewnątrz bloku. Uwzględniamy wszystkie odbicia i obroty EXIF. Przy proporcji źródłowej o względnie pierwszych wymiarach jedynym dokładnym rozmiarem może być pełny obraz.
- `internal/app` przechowuje ścieżki, skróty SHA-256, geometrię i status. Ponownie odczytuje i sprawdza źródło przed eksportem. Przetwarza kolejno pliki i oddzielnie generuje miniatury na żądanie. Cache ma limit 128 miniatur i 32 MiB. Obrazy dla WebView są próbkowane do 480 lub 1600 px. Kodowanie z pikseli dotyczy wyłącznie podglądów. Kolor podglądu nie jest kalibrowany.
- `desktop.go` udostępnia natywne dialogi i metody Wails. `frontend/src` rysuje w SVG prostokąt otrzymany z Go. Gesty opisują żądany środek i skalę. Ostateczne współrzędne wylicza backend.
- `internal/jpeg` uruchamia dołączony jpegtran przez [CommandContext](https://pkg.go.dev/os/exec#CommandContext) bez powłoki. Transformacja DCT nie skaluje ani nie rekompresuje obrazu z pikseli. Kodowanie entropijne może się zmienić, np. z progressive na baseline. [Dokumentacja jpegtran](https://github.com/libjpeg-turbo/libjpeg-turbo/blob/main/doc/usage.txt) opisuje wyrównanie początku. Zweryfikowano lokalne usage.txt i libjpeg.txt dla 3.2.1.
- `internal/filesystem` po walidacji struktury JPEG, wymiarów, próbkowania i markerów zapisuje plik tymczasowy, synchronizuje go, porównuje SHA-256 z buforem i publikuje przez [Root.Link](https://pkg.go.dev/os#Root.Link). Katalog docelowy musi obsługiwać twarde dowiązania, jak na lokalnym APFS. Przy braku obsługi, np. na niektórych nośnikach wymiennych, eksport zgłosi błąd.
- Testy integracyjne porównują tablice kwantyzacji i wszystkie rzeczywiste bloki DCT przez [czytnik testowy](testdata/check-dct.c) z jpeg_read_coefficients. Kontrola z błędnym przesunięciem musi wykryć różnicę. Sprawdzają także integralność źródła i segmentów metadanych. Silnik Go nie wymaga CGO. Warstwa okna Wails korzysta z natywnych frameworków macOS.

## Zakres obsługi

Do 10 000 plików w serii. JPEG 8-bitowy SOF0/SOF1/SOF2, jeden lub trzy komponenty. Limit 64 MiB na strumień, 64 mln pikseli, 1024 segmenty APP/COM i 100 skanów. Parametr jpegtran -maxmemory ogranicza budżet biblioteki, bez gwarancji maksymalnego RSS.

W domyślnym trybie przenosimy segmenty APP/COM, w tym ICC, EXIF, XMP i APP13. Aktualizujemy typowe wymiary IFD0, ExifIFD i XMP. Dla rozszerzonego XMP sprawdzamy kompletność fragmentów i zgodność identyfikatora MD5 z zawartością. Jeśli zmienią się wymiary w rozszerzeniu, zapisujemy nowe fragmenty i aktualizujemy odsyłacz w głównym pakiecie. [Specyfikacja XMP Adobe](https://developer.adobe.com/xmp/docs/xmp-specifications/)

Nieaktualne miniatury usuwamy z IFD1, JFIF/JFXX i zasobów Photoshop APP13 o identyfikatorach 1033 oraz 1036. Pozostałe zasoby w tych segmentach APP13, w tym IPTC, zachowujemy bajt w bajt. [Specyfikacja formatu Photoshop](https://www.adobe.com/devnet-apps/photoshop/fileformatashtml/)

Wariant Orientation zapisany jako LONG o wartości 0 traktujemy jak brak informacji o obrocie. W kopii eksportowej zapisujemy wtedy SHORT 1. [Specyfikacja CIPA](https://www.cipa.jp/std/documents/e/DC-X010-2017.pdf)

Metadane Samsung SEF w wersji 107 zachowujemy bajt w bajt po końcu wykadrowanego JPEG, jeśli katalog, przesunięcia względne i wszystkie rekordy przejdą walidację. Obsługiwane rekordy obejmują czas, kod kraju sieci, informację o selfie, kolor Display P3, tryb aparatu i scenę. Nierozpoznane rekordy, np. `Gallery_DC_Data`, powodują błąd eksportu z metadanymi. [Opis struktury SEF w ExifTool](https://github.com/exiftool/exiftool/blob/master/lib/Image/ExifTool/Samsung.pm)

PrintCrop importuje zdjęcia `.jpg` i `.jpeg`. JPEG z deklaracją Motion Photo i dołączonymi danymi po końcu obrazu zgłasza błąd w eksporcie z metadanymi. Tryb prywatny również wstrzymuje eksport takich plików. [Specyfikacja Motion Photo](https://developer.android.com/media/platform/motion-photo-format)

Eksport Ultra HDR obsługuje układ MPF z jednym zdjęciem głównym i jedną mapą JPEG zapisaną bezpośrednio za nim. Sprawdzamy oba strumienie oraz zgodność indeksu MPF z katalogiem GContainer w XMP. Cztery granice kadru muszą trafić w całkowite współrzędne mapy, a jej początek w siatkę iMCU. Oba obrazy kadrujemy w DCT i aktualizujemy długości oraz przesunięcie mapy. Metadane interpretacji mapy pozostają w kopii. [Format Ultra HDR](https://developer.android.com/media/platform/hdr-image-format) · [Specyfikacja CIPA MPF](https://www.cipa.jp/std/documents/e/DC-X007_E.pdf)

Niepasujący kadr i nieobsługiwane warianty MPF, w tym zależne podglądy i mapy Apple z metadanymi regionów, zgłaszają błąd. W trybie prywatnym obsługujemy opisany układ Ultra HDR z parametrami XMP w postaci skalarnej i opcjonalną parą znaczników ISO 21496-1 w wersji 0. Przy normalizacji orientacji oba strumienie muszą przejść dokładny obrót lub odbicie w DCT. Pozostałe warstwy, w tym ogony SEF, są w tym trybie odrzucane. Podgląd w aplikacji sprawdza eksport i pokazuje kadr obrazu podstawowego.

Sprzeczne orientacje, miniatury XMP, niespójny rozszerzony XMP, nieobsługiwane układy TIFF i nierozpoznane dane po EOI mogą zablokować eksport. Prywatne MakerNotes przenosimy bez interpretacji. Zachowane metadane mogą zawierać współrzędne GPS, a rekordy SEF m.in. czas rejestracji zdjęcia.

Pakiet korzysta z pracy Independent JPEG Group. Informacje licencyjne znajdują się w `Contents/Resources/Licenses`. Zobacz również [plan i dziennik testów](PLAN.md).

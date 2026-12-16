# PrintCrop — plan projektu

## Cel
Desktopowy odpowiednik JPEGCrops do ręcznego, hurtowego przygotowania odbitek JPEG, przede wszystkim 10 × 15 cm. Aplikacja offline, bez rekompresji, skalowania, telemetrii i modyfikowania oryginałów. macOS ARM64 jest platformą pierwszego wyboru.

## Architektura
- Go: logika, pliki, geometria, metadane, sesje i eksport.
- Wails v3 + Svelte + TypeScript; przed wyborem wersji zweryfikować aktualny stan wsparcia i dokumentację. Jeśli istnieje istotny blocker, zapisać go i zaproponować rozwiązanie zamiast samowolnie zmieniać stack.
- SVG lub Canvas do interaktywnego kadrowania; systemowy WebView.
- libjpeg-turbo / jpegtran jako wymienny silnik eksportu; na MVP wywołanie przez os/exec.CommandContext bez powłoki. CGO dopiero po benchmarkach.
- JSON do ustawień i sesji. Zależności i wersje przypięte; natywne binaria ARM64.
- Proponowane moduły: internal/{app,crop,jpeg,session,thumbnail,filesystem,config,worker}, frontend/src/{components,stores,lib}, scripts, testdata.

## P0 — MVP
- [x] Zweryfikować narzędzia, zależności, licencje i przygotować szkielet projektu, README oraz powtarzalne polecenia build/test.
- [x] Zaimplementować niezależną geometrię kadru i inspekcję JPEG (wymiary, sampling, iMCU, EXIF Orientation 1–8).
- [x] Zaimplementować silnik jpegtran oraz testy bezstratności przed rozbudową UI.
- [x] Import katalogu i wielu plików .jpg/.jpeg; naturalne sortowanie; osobny katalog wyjściowy.
- [x] Widok siatki wielu zdjęć z osobną ramką każdego zdjęcia; widok pojedynczy do precyzyjnej korekty; podgląd gotowego kadru.
- [x] Domyślny format 10 × 15 cm (2:3 pionowo, 3:2 poziomo); dodatkowo 13:18, 5:7, 3:4, 4:5, 1:1, 16:9 i proporcje źródłowe. Orientacja Auto / Portrait / Landscape, zmiana dla pojedynczego zdjęcia.
- [x] Maksymalny wyśrodkowany kadr inicjalizowany dla każdego zdjęcia; przeciąganie, skalowanie z blokadą proporcji, reset i obrót ramki o 90° bez obracania zdjęcia. Brak automatycznego zatwierdzania.
- [x] Przyciemnienie obszaru poza kadrem; rzeczywiste wymiary wyjściowe, status, nazwa pliku, licznik postępu. Podgląd musi odpowiadać eksportowi.
- [x] Zatwierdzanie kadrów indywidualnie, przejście do następnego/poprzedniego, pomijanie, ponowna edycja na podstawie oryginału, zbiorczy eksport zatwierdzonych lub wybranych zdjęć. Zmiana zatwierdzonego kadru unieważnia zatwierdzenie. Zatwierdzanie wszystkich wymaga świadomej akcji.
- [x] Skróty: Space zatwierdź i dalej, A poprzednie, D pomiń, R obrót ramki, F reset, P podgląd, strzałki przesunięcie, Cmd+O import; nie przechwytuj skrótów podczas edycji pól tekstowych.
- [x] Ograniczony cache miniatur i liczba workerów, ładowanie na żądanie, responsywne UI, anulowanie eksportu i raport błędów per plik.
- [x] Bezpieczny eksport, testy integracyjne, natywny pakiet .app z dołączonym silnikiem JPEG i wymaganymi bibliotekami/licencjami.

## Kontrakt bezstratności i geometrii
- Eksport wyłącznie przez transformacje współczynników DCT. Dekodowanie do podglądu jest dopuszczalne, nigdy jako ścieżka zapisu finalnego JPEG. Żadnego fallbacku do rekompresji.
- Wyznaczaj iMCU z rzeczywistych współczynników próbkowania JPEG, nie zakładaj stałego rozmiaru 16 × 16. Wyrównuj położenie kadru w surowym układzie współrzędnych; nie zakładaj, że oba wymiary muszą być wielokrotnością iMCU. Zweryfikuj zachowanie konkretnej wersji jpegtran, w tym zaokrąglanie i częściowe bloki przy krawędziach.
- Używaj proporcji jako liczb całkowitych (np. 3:2). Wybieraj prawidłowy prostokąt możliwie bliski żądanemu, preferując dokładną proporcję. Jeśli jest niewykonalna, pokaż odstępstwo i wymagaj świadomej zgody. Nie skaluj.
- W UI operuj na orientacji wyświetlanej, mapuj prostokąt do surowego JPEG również dla orientacji lustrzanych. Preferuj zachowanie EXIF Orientation bez fizycznego obracania współczynników. Weryfikuj zgodność podglądu i wyjścia dla wszystkich ośmiu orientacji.
- Zachowaj tablice kwantyzacji i współczynniki DCT zachowanego obszaru. Zachowaj ICC, EXIF, XMP, IPTC i inne obsługiwane znaczniki; aktualizuj pola wymiarów i usuń lub aktualizuj nieaktualne osadzone miniatury. Nie obiecuj identyczności metadanych bajt w bajt. Udokumentuj ograniczenia.
- Eksportuj do pliku tymczasowego w katalogu docelowym, sprawdź wynik (poprawność JPEG, wymiary, metadane), publikuj bezpiecznie bez nieautoryzowanego nadpisania. Zachowaj oryginalną nazwę i obsłuż kolizje; oryginały zawsze tylko do odczytu. Nie nadpisuj oryginału także przez aliasy/symlinki.

## Uzupełnienie P0 — eksport i prywatność

- [ ] Naprawić eksport z zachowaniem metadanych dla całej serii 201/201. Zidentyfikować dane po EOI (m.in. Motion Photo i SEF), obrazy MPF i mapy wzmocnienia HDR, rozszerzony XMP i miniatury Photoshop. Dla każdego wariantu sprawdzić wymiary, przesunięcia, spójność obrazu dodatkowego, metadane, kwantyzację, DCT i hash źródła. Gdy zachowanie wszystkich warstw jest niemożliwe, wymagać świadomego wyboru eksportu samego zdjęcia albo zgłosić błąd. Nie usuwać danych po cichu.
- [x] Osobny przełącznik usuwania danych prywatnych. Usuwać APP i COM z wyjątkiem osadzonego profilu ICC oraz usuwać dane po EOI wyłącznie w kopiach. Uwzględnić orientację bez rekompresji i bez niejawnej zmiany kadru. Ostrzec o utracie dodatkowych warstw. Zweryfikować gotowe pliki i podgląd.

Motion Photo rozpoznajemy po deklaracji XMP w zdjęciu JPEG i po obecności danych za EOI. Zakres obsługi obejmuje zdjęcia. Eksport Motion Photo z metadanymi zgłasza błąd. Tryb „Usuń dane prywatne” pozwala świadomie wyeksportować samo zdjęcie z osadzonym ICC.

## P1 — ergonomia
- [ ] Własne proporcje, kolejne formaty odbitek, zapamiętywanie ostatniego formatu, katalogów, ustawień okna.
- [ ] Trwałe sesje z zapisanymi kadrami, wznawianie, undo, filtry statusów, drag & drop, siatka trójpodziału.
- [ ] Wirtualizowana siatka, prefetch i optymalizacja na podstawie pomiarów.
- [ ] Opcjonalny zapis natychmiast po zatwierdzeniu.

## P2 — optymalizacja i dystrybucja
- [ ] Benchmarki dla 100/1000 zdjęć, czas eksportu, pamięć, responsywność; porównanie exec z CGO tylko jeśli uzasadnione.
- [ ] Zarządzanie kolorem podglądu, DMG, ewentualne Windows/Linux.

## Testy i kryteria akceptacji
Testy geometrii dla proporcji, orientacji, krawędzi, przesuwania, skalowania i małych obrazów; JPEG 4:4:4, 4:2:2, 4:2:0, grayscale, baseline/progressive, nieparzyste wymiary i uszkodzone pliki. Testy integracyjne porównują tablice kwantyzacji i współczynniki DCT (odpowiadające zachowanym blokom), metadane i hash oryginału. Sama zgodność wyglądu lub wielkości pliku nie dowodzi bezstratności. Przetestować ścieżki z Unicode, spacjami, kolizjami i anulowanie. Testy frontendu obejmują mapowanie współrzędnych, interakcje i statusy. MVP: użytkownik importuje setki JPEG, widzi i koryguje osobne kadry 10 × 15, zatwierdza i zbiorczo eksportuje bez rekompresji, a aplikacja działa z pakietu .app na ARM64. Raportować tylko faktycznie wykonane testy; ręczne testy GUI i dystrybucji odnotować jako niewykonane, jeśli brak możliwości.

## Kolejność realizacji P0

Pierwszy przyrost obejmuje punkty 01–06. Jego wynikiem ma być testowalny eksport pojedynczego zdjęcia z lokalnym silnikiem. Bramką przed GUI jest porównanie bloków DCT, tablic kwantyzacji, położenia i metadanych na plikach testowych.

- [x] 01. Sprawdzić środowisko, założyć moduł Go i polecenia weryfikacji.
- [x] 02. Obliczać maksymalny i zadany kadr, wyrównanie początku i odwzorowania EXIF. Sprawdzić krawędzie, skalowanie i brak dokładnego rozwiązania.
- [x] 03. Odczytać SOF, sampling i orientację. Odrzucić błędne nagłówki.
- [x] 04. Uruchamiać ograniczony proces jpegtran, sprawdzać geometrię i znaczniki.
- [x] 05. Publikować bez nadpisania, przetestować kolizje, anulowanie, aliasy, Unicode i hash źródła.
- [x] 06. Porównać bloki i kwantyzację niezależnym czytnikiem libjpeg. Dodać polecenie do prób lokalnych.
- [x] 07. Domknąć obsługę metadanych rzeczywistych aparatów, osadzonych miniatur, XMP i pól wymiarów. Rozszerzyć korpus regresji.
- [x] 08. Model importu wielu plików i katalogu, naturalne sortowanie, wybór celu, wykrywanie zmiany źródła.
- [x] 09. Model stanu zdjęcia, edycja, unieważnienie akceptacji, pomijanie, wybór i zatwierdzanie zbiorcze. Testy przejść.
- [x] 10. Kolejka miniatur na żądanie z limitem pamięci, anulowaniem i orientacją EXIF.
- [x] 11. Kolejka eksportu zatwierdzonych lub wybranych, postęp, anulowanie i raport per plik.
- [x] 12. Przypiąć Wails v3, Svelte i TypeScript, sprawdzić licencje i zbudować okno ARM64 z dialogami importu.
- [x] 13. Siatka z ramkami, nazwą, wymiarami i stanem. Sprawdzić mapowanie SVG na dane Go.
- [x] 14. Widok pojedynczy, formaty, obrót ramki, przesuwanie, skalowanie, reset, maska i podgląd eksportu. Testy wszystkich orientacji.
- [x] 15. Spiąć nawigację, akceptację, skróty z ochroną pól tekstowych i eksport z raportem. Testy interakcji.
- [x] 16. Spakować .app z bibliotekami i licencjami. Sprawdzić architektury, ścieżki ładowania, uruchomienie bez Homebrew oraz ręczny przepływ na setkach plików.

### Dziennik P0
- 01–02. Sprawdzono lokalne binaria i dokumentację (szczegóły w README). `make check` przeszedł. Prostokąty są półotwarte, proporcja skracana przez NWD, rozmiar maksymalny w zadanym limicie, początek najbliższy środkowi na siatce surowego JPEG. Przy remisie wybieramy większą współrzędną. Brak dokładnego rozwiązania zwraca błąd. Obsługa zgody na odstępstwo pozostaje w punkcie 14.
- 03. Testy odczytu SOF, obu porządków bajtów TIFF, orientacji i uciętych plików przeszły w `make check`. Inspekcja strukturalna nie zastępuje walidacji strumienia przez jpegtran.
- 04. `make check` przeszedł po uwzględnieniu automatycznego dodawania JFIF. Wybrano `-copy none` i przeniesienie segmentów APP/COM przez Go. Nie stosujemy `-trim`, który mógłby zmienić obszar.
- 05. `make check` przeszedł dla Unicode, spacji, anulowania, kolizji, dowiązań i zachowania treści źródła. Publikacja wymaga systemu plików z twardymi dowiązaniami. Test SHA-256 całego przepływu w 06.
- 06. `make integration` przeszedł dla 64 kombinacji kodowania, próbkowania i EXIF. Czytnik C z libjpeg porównał kwantyzację i DCT, Go sprawdził orientację, markery i SHA-256 źródła. jpegtran 3.2.1 dla 4:2:0 zmienił 80×53+17+17 na 81×54+16+16, a 85×57+16+16 zachował. Testy dotyczą danych syntetycznych.
- 01, 06. W izolacji zbudowano pakiet application Wails v3.0.0 i próbny komponent Svelte 5.61.1, sprawdzono tsc 7.0.2. CLI ARM64 wyeksportowało 101 × 73 do 99 × 66 i odrzuciło drugi zapis. Przeszły testy z detektorem wyścigów oraz kontrola negatywna DCT. Dodano weryfikację SHA-256 pliku tymczasowego przed publikacją.
- 07 w toku. Testy objęły aktualizację czterech pól wymiarów EXIF oraz odmowę eksportu dodatkowego katalogu. Szczegóły ograniczeń w README. Przed GUI pozostają zdjęcia z aparatów, usuwanie miniatur i szersza obsługa XMP. Nie wykonano testów GUI ani pakietu .app.
- Zakres kolejnego przyrostu obejmuje 07–16, aż do lokalnego pakietu ARM64 uruchamianego z Findera. Utrzymujemy niezależność CLI i GUI.
- 07. Przeszły make check i integration. Usuwamy standardowe miniatury EXIF JPEG i JFIF, aktualizujemy typowe pola XMP. W próbie z 45 segmentami EXIF z goexif osadzonymi w syntetycznych zdjęciach przeszły 44. Nieobsługiwane struktury zwracają błąd.
- 08–09. TestSeries oraz make check i integration przeszły. Zapamiętujemy tylko geometrię, ścieżkę i hash zdjęcia. Zmiana kadru wycofuje akceptację, odstępstwo ma osobną zgodę.
- 10–11. Przeszły make check i integration. TestPreviewBatch sprawdził rozmiary podglądów, eksport 205 plików, kolizję i anulowanie. Limit cache to 32 MiB i 128 miniatur. Pojedynczy worker dekoduje obrazy, pojedynczy proces przetwarza współczynniki.
- 07 uzupełnienie. Rozpoznano powtórzony zgodny tag orientacji w próbce Canon po edycji QuickTime. Dodano test odrzucania sprzecznych wartości. Po poprawce eksport przeszedł dla wszystkich 45 zestawów EXIF.
- 12–15. Wails 3.0.0, Svelte 5.61.1 i TypeScript 5.9.3 przypięte. TypeScript 5.9.3 udostępnia API używane przez svelte-check. Przeszły typecheck, testy frontendu i build. W WebView sprawdzono siatkę, tryb pojedynczy, suwak, obrót, podgląd, nawigację, akceptację i eksport. TestPreviewPixels porównał mapowanie każdego piksela przykładowego kadru we wszystkich orientacjach EXIF.
- 16. Zweryfikowano końcowy pakiet lokalny na macOS 27.2.1 ARM64. lipo potwierdziło ARM64 aplikacji, jpegtran i libjpeg. DYLD_PRINT_LIBRARIES przy PATH bez Homebrew potwierdziło załadowanie Contents/lib/libjpeg.8.dylib. Pakiet ma ikonę oraz informacje licencyjne. W Finderze dwuklik uruchomił polski ekran startowy. Sprawdzono ⌘O i import dwóch plików.
- Test interaktywny przez natywne okno pakietu objął import folderu 205 syntetycznych zdjęć, korektę narożnikiem do 444 × 296, P, Spację, potwierdzenie zbiorcze, utworzenie katalogu i eksport. Raport wykazał 205/205 bez błędów. Zweryfikowano DCT i kwantyzację wszystkich 205 wyników, w tym pierwszy kadr o początku (144, 96). Dodatkowy test w WebView z podstawionymi ścieżkami testowymi również przeszedł.
- Końcowe kontrole obejmowały make check, make integration, make build, go test -race -tags integration ./... i make app. Testy GUI korzystały z automatyzacji interfejsu. Nie wykonano testów na innym Macu, podpisywania ani notaryzacji. Ograniczenia formatów i nośników opisano w README. P1 i P2 pozostają poza zakresem.
- Poprawka P0 po teście zdjęć z telefonu. Zakres obejmuje import Orientation LONG 0, odczyt SOF1 przy walidacji wyniku, rozpoznanie ograniczeń eksportu i objaśnienie zaznaczania.
- 0.1.1. Po poprawce LONG 0 oraz obsługi 8-bitowego SOF1 przeszły import i miniatury 201/201 lokalnych zdjęć, wcześniej 127/201. Próba kadrowania w pamięci i dekodowania wyniku przeszła dla 169 plików. Nadal odrzucamy dane po EOI (13), MPF (10), rozszerzony XMP (7) oraz miniatury Photoshop (2). SHA-256 źródeł bez zmian. Przeszły make check, integration, build, app i go test -race -tags integration ./... . Nie restartowano okna użytkownika.
- 0.1.2. Dodano przełącznik „Usuń metadane” i jawne dopasowanie kadru dla obrotów wymagających pełnych iMCU. W próbie w pamięci na 201 plikach zweryfikowano dekodowanie, wymiary, brak APP/COM i danych po EOI, kwantyzację, DCT oraz SHA-256 źródeł. 200 domyślnych kadrów i jeden dopasowany z 1080 × 1620 na 1072 × 1608. Dla trzech obrotów odwrócono transformację przed porównaniem bloków. Zestaw syntetyczny obejmuje wszystkie osiem orientacji. Przeszły make check, integration, build, app, testy desktopowego API i testy z detektorem wyścigów. Nie wykonano odbitek ani ręcznej próby nowego kontrolera w GUI. Zadanie dla trybu zachowania metadanych pozostaje otwarte.

- Zakres 0.1.3. Zachować oryginalny ICC przy usuwaniu danych prywatnych. Sprawdzić ciągłość segmentów, odrzucanie innych APP2 i zgodność bajtów w wyniku.
- 0.1.3. Przełącznik „Usuń dane prywatne” zachowuje osadzone profile ICC. Test w pamięci na 201 zdjęciach potwierdził identyczność wszystkich 136 profili, brak dopisywania profilu pozostałym 65 zdjęciom, brak innych APP/COM i danych po EOI, zgodność DCT i kwantyzacji oraz niezmienione SHA-256 źródeł. Wykorzystano jedno jawne dopasowanie kadru jak w wersji 0.1.2. Przeszły make check, integration, build, app i go test -race -tags integration ./... . Nie sprawdzano fizycznych odbitek ani ręcznie okna tej wersji.

- 0.1.4. Pierwszy przyrost eksportu z metadanymi obejmuje rozszerzony XMP i miniatury Photoshop. Eksport w pamięci typowego kadru 10 × 15 cm przeszedł dla 178/201 plików. Sprawdzono dekodowanie, orientację, wymiary, położenie bloków DCT, kwantyzację, ICC i SHA-256 wszystkich źródeł. W siedmiu plikach zachowano rozszerzony XMP bajt w bajt. W dwóch usunięto miniaturę Photoshop i zachowano pozostałe zasoby APP13. Syntetyczny przypadek sprawdza aktualizację wymiarów i odsyłacza oraz odrzucanie brakujących, nakładających się i uszkodzonych fragmentów XMP.
- Przeszły `make check integration build`, `go test -race -tags integration ./...` oraz `make app` z lokalnym cache modułów. Potwierdzono ARM64 aplikacji, jpegtran i libjpeg oraz załadowanie biblioteki z pakietu przy PATH bez Homebrew. Linker w testach desktopowych zgłosił ostrzeżenia o obiektach zbudowanych dla macOS 27.2 przy celu 13.0. Nie sprawdzono działania na macOS 13 ani ręcznie okna 0.1.4.
- Pozostają 23 jawne odmowy eksportu z metadanymi. Poza MPF rozpoznano pięć Motion Photo z MP4, pięć zakończeń SEF, dwa dodatkowe strumienie zaczynające się od SOI i jeden ogon z sygnaturą PNG. W dziesięciu plikach MPF stwierdzono po dwa wpisy obrazu, w tym pięć plików z deklarowaną mapą wzmocnienia HDR w XMP. Następny krok to weryfikacja struktury i przesunięć danych SEF oraz Motion Photo, a następnie sprawdzenie spójności obrazów wskazywanych przez MPF.

- 0.1.5. Eksport z metadanymi przeszedł dla 182/201 zdjęć. Dla wszystkich wyników sprawdzono dekodowanie, geometrię, ICC, kwantyzację i DCT. SHA-256 źródeł pozostały zgodne dla 201/201. Cztery ogony SEF 107 zachowano bajt w bajt. Niezależny odczyt wyeksportowanych ogonów potwierdził przesunięcia i kompletność rekordów po zmianie położenia EOI. Jeden plik SEF zgłasza błąd dla nierozpoznanego `Gallery_DC_Data`, który zawiera wartości odpowiadające wymiarom źródła.
- Pozostało 19 jawnych odmów w eksporcie z metadanymi. Pięć JPEG Motion Photo zgłasza osobny błąd. Dla wszystkich pięciu sprawdzono geometrię i brak danych po EOI po świadomym włączeniu trybu prywatnego. Pozostałe odmowy obejmują dziesięć MPF, jeden nieobsługiwany rekord SEF i trzy inne ogony. Kolejny krok to sprawdzenie spójności obrazów wskazywanych przez MPF.
- Przeszły `make check integration build`, `go test -race -tags integration ./...` i `make app`. Pakiet 0.1.5 zawiera binaria ARM64 i ładuje własną libjpeg bez Homebrew w PATH. Przy testach desktopowych linker nadal zgłasza ostrzeżenia dla celu macOS 13.0. Działania na macOS 13 i ręcznej próby GUI nie zweryfikowano.

- 0.1.6. Eksport MPF obsługuje wariant Ultra HDR z jednym obrazem głównym i jedną przyległą mapą JPEG, zgodną z katalogiem GContainer. Kadr mapujemy całkowitoliczbowo na obie osie mapy, sprawdzamy początek na siatce iMCU, kadrujemy oba strumienie w DCT i przeliczamy MPF oraz XMP. W pięciu źródłach Ultra HDR długość pierwszego wpisu MPF była zaniżona. Pozycję i długość mapy potwierdziły niezależnie indeks, granice obu JPEG i katalog XMP. W wyniku zapisujemy długość obrazu głównego zgodną z jego EOI.
- W próbie 201 zdjęć domyślny kadr 10 × 15 cm dał 182 poprawne eksporty z metadanymi. Pięć domyślnych kadrów Ultra HDR odrzucono z powodu geometrii. Po osobnym wybraniu pięciu dokładnie wyrównanych kadrów 10 × 15 cm wynik wyniósł 187/201. Niezależny odczyt sprawdził przesunięcia wszystkich dziesięciu wejściowych MPF. Dla pięciu wyników Ultra HDR sprawdzono wymiary obu obrazów, obie tablice kwantyzacji i zachowane bloki DCT, przesunięcie MPF, długość XMP oraz zgodność bajtów metadanych mapy. SHA-256 wszystkich 201 źródeł pozostały zgodne.
- Przy wyrównanych kadrach pozostało 14 jawnych odmów, w tym trzy MPF z zależnym podglądem, dwie mapy Apple z XMP opisującym regiony, pięć Motion Photo, jeden nieobsługiwany rekord SEF i trzy nierozpoznane ogony. Najbliższy krok to ustalenie, czy można zachować zależne podglądy lub bezpiecznie aktualizować regiony w wariancie Apple.
- Przeszły `make check integration build`, `go test -race -tags integration ./...` i `make app`. Potwierdzono ARM64 aplikacji, jpegtran i libjpeg oraz ładowanie biblioteki z pakietu przy PATH bez Homebrew. Linker w testach desktopowych nadal zgłasza ostrzeżenia dla celu macOS 13.0. Nie zweryfikowano działania na macOS 13, ręcznej próby GUI ani wyświetlania na ekranie HDR.

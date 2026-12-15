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
- [ ] Zweryfikować narzędzia, zależności, licencje i przygotować szkielet projektu, README oraz powtarzalne polecenia build/test.
- [ ] Zaimplementować niezależną geometrię kadru i inspekcję JPEG (wymiary, sampling, iMCU, EXIF Orientation 1–8).
- [ ] Zaimplementować silnik jpegtran oraz testy bezstratności przed rozbudową UI.
- [ ] Import katalogu i wielu plików .jpg/.jpeg; naturalne sortowanie; osobny katalog wyjściowy.
- [ ] Widok siatki wielu zdjęć z osobną ramką każdego zdjęcia; widok pojedynczy do precyzyjnej korekty; podgląd gotowego kadru.
- [ ] Domyślny format 10 × 15 cm (2:3 pionowo, 3:2 poziomo); dodatkowo 13:18, 5:7, 3:4, 4:5, 1:1, 16:9 i proporcje źródłowe. Orientacja Auto / Portrait / Landscape, zmiana dla pojedynczego zdjęcia.
- [ ] Maksymalny wyśrodkowany kadr inicjalizowany dla każdego zdjęcia; przeciąganie, skalowanie z blokadą proporcji, reset i obrót ramki o 90° bez obracania zdjęcia. Brak automatycznego zatwierdzania.
- [ ] Przyciemnienie obszaru poza kadrem; rzeczywiste wymiary wyjściowe, status, nazwa pliku, licznik postępu. Podgląd musi odpowiadać eksportowi.
- [ ] Zatwierdzanie kadrów indywidualnie, przejście do następnego/poprzedniego, pomijanie, ponowna edycja na podstawie oryginału, zbiorczy eksport zatwierdzonych lub wybranych zdjęć. Zmiana zatwierdzonego kadru unieważnia zatwierdzenie. Zatwierdzanie wszystkich wymaga świadomej akcji.
- [ ] Skróty: Space zatwierdź i dalej, A poprzednie, D pomiń, R obrót ramki, F reset, P podgląd, strzałki przesunięcie, Cmd+O import; nie przechwytuj skrótów podczas edycji pól tekstowych.
- [ ] Ograniczony cache miniatur i liczba workerów, ładowanie na żądanie, responsywne UI, anulowanie eksportu i raport błędów per plik.
- [ ] Bezpieczny eksport, testy integracyjne, natywny pakiet .app z dołączonym silnikiem JPEG i wymaganymi bibliotekami/licencjami.

## Kontrakt bezstratności i geometrii
- Eksport wyłącznie przez transformacje współczynników DCT. Dekodowanie do podglądu jest dopuszczalne, nigdy jako ścieżka zapisu finalnego JPEG. Żadnego fallbacku do rekompresji.
- Wyznaczaj iMCU z rzeczywistych współczynników próbkowania JPEG, nie zakładaj stałego rozmiaru 16 × 16. Wyrównuj położenie kadru w surowym układzie współrzędnych; nie zakładaj, że oba wymiary muszą być wielokrotnością iMCU. Zweryfikuj zachowanie konkretnej wersji jpegtran, w tym zaokrąglanie i częściowe bloki przy krawędziach.
- Używaj proporcji jako liczb całkowitych (np. 3:2). Wybieraj prawidłowy prostokąt możliwie bliski żądanemu, preferując dokładną proporcję. Jeśli jest niewykonalna, pokaż odstępstwo i wymagaj świadomej zgody. Nie skaluj.
- W UI operuj na orientacji wyświetlanej, mapuj prostokąt do surowego JPEG również dla orientacji lustrzanych. Preferuj zachowanie EXIF Orientation bez fizycznego obracania współczynników. Weryfikuj zgodność podglądu i wyjścia dla wszystkich ośmiu orientacji.
- Zachowaj tablice kwantyzacji i współczynniki DCT zachowanego obszaru. Zachowaj ICC, EXIF, XMP, IPTC i inne obsługiwane znaczniki; aktualizuj pola wymiarów i usuń lub aktualizuj nieaktualne osadzone miniatury. Nie obiecuj identyczności metadanych bajt w bajt. Udokumentuj ograniczenia.
- Eksportuj do pliku tymczasowego w katalogu docelowym, sprawdź wynik (poprawność JPEG, wymiary, metadane), publikuj bezpiecznie bez nieautoryzowanego nadpisania. Zachowaj oryginalną nazwę i obsłuż kolizje; oryginały zawsze tylko do odczytu. Nie nadpisuj oryginału także przez aliasy/symlinki.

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

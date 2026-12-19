# PrintCrop — plan projektu

## Aktualny stan

PrintCrop jest aplikacją desktopową do ręcznego kadrowania serii JPEG do odbitek, przede wszystkim 10 × 15 cm. **Windows, Linux i macOS są obowiązkowe w P0.**

- Ostatni lokalnie zweryfikowany pakiet to 0.1.11 na macOS ARM64. Weryfikacja pakietów i działania na Windows oraz Linux pozostaje otwarta. Polecenie `make app` odtwarza lokalne pakowanie ze statycznym jpegtran 3.2.1, niezależnie od wersji libjpeg-turbo w Homebrew.
- W ramach przygotowania dystrybucji dodano macierz GitHub Actions dla Windows x64, Ubuntu 24.04 x64 i macOS ARM64. Lokalnie zweryfikowano rozpakowany ZIP macOS z silnikiem statycznym i start Svelte w systemowym WebView. Kompilacja krzyżowa na macOS dała lokalny ZIP PrintCrop 0.1.9 dla Windows x64 z dołączonym statycznym jpegtran 3.2.1. Sprawdzono PE x64, importy DLL i licencje w rozpakowanym ZIP. Natywne budowanie i uruchomienie pakietów Windows i Linux pozostają otwarte.
- GitHub Actions sprawdza kod na macOS ARM64. Użytkownicy budują pakiety lokalnie z kodu. Weryfikacja natywnego budowania i uruchamiania na Windows i Linuksie pozostaje otwarta.
- Eksport z metadanymi przeszedł dla 182/201 zdjęć z domyślnym kadrem i dla 187/201 po dobraniu pięciu wyrównanych kadrów Ultra HDR. Pozostałe 14 odmów obejmuje trzy MPF z zależnym podglądem, dwie mapy Apple z regionami XMP, pięć Motion Photo, jeden rekord SEF i trzy nierozpoznane ogony.
- Tryb „Usuń dane prywatne” zachowuje osadzony ICC oraz zgodne mapy Ultra HDR z technicznym XMP i ISO 21496-1. Próba na serii dała 178/201 eksportów przy kadrach z aplikacji (z jednym jawnym dopasowaniem do orientacji) i 183/201 po ręcznym wyrównaniu pięciu kadrów HDR. Przy odmowie aplikacja proponuje sprawdzenie podglądu z metadanymi.

Szczegóły wykonanych prac, decyzje i wyniki testów są w [historii P0](doc/historia-p0.md).

## Priorytety

### P0 — do ukończenia

- [x] **Zestawienie chronologiczne odbitek.** Wdrożono natywne menu, samodzielny HTML oraz opcję przy obu eksportach JPEG. Sprawdzono okno macOS i sortowanie offline w Chrome. Próba 201 oryginałów dała 188 wierszy i 13 pominięć bez EXIF. Natywne próby menu na Windows i Linuksie pozostają w zadaniu lokalnego budowania. [Specyfikacja i wyniki](doc/zestawienie-chronologiczne.md).
- [ ] **Eksport z metadanymi do 201/201.** Zacząć od zależnych podglądów MPF i regionów XMP w mapach Apple. Następnie zbadać pozostałe dane po EOI, w tym Motion Photo, SEF i nierozpoznane ogony. Dla każdego wariantu sprawdzić wymiary, przesunięcia, spójność obrazów dodatkowych, metadane, kwantyzację, DCT i hash źródła. Gdy zachowanie wszystkich warstw jest niemożliwe, wymagać świadomego wyboru eksportu samego zdjęcia albo zgłosić jawny błąd. Taki wynik raportować osobno od pełnego eksportu z metadanymi.
- [ ] **Selektywne usuwanie danych prywatnych.** Usuwać dane identyfikujące z EXIF, XMP, IPTC i rozpoznanych rozszerzeń. Zachować ICC, mapę HDR i parametry jej interpretacji oraz spójność kadru głównego z mapą. Sprawdzić pozostałe warstwy i ich metadane, w tym mapy Apple z AROT oraz zależne podglądy MPF. Odrzucać operację, gdy zachowanie jakości i prywatności nie jest możliwe.
- [ ] **Lokalne budowanie na Windows, Linux i macOS.** Określić wspierane wersje systemów, architektury i formaty pakietów. Przygotować powtarzalne buildy z silnikiem JPEG i wymaganymi bibliotekami oraz licencjami. Sprawdzić na każdym systemie uruchomienie pakietu, działanie WebView, skróty, ścieżki i bezpieczną publikację plików. Użytkownik korzysta z dołączonego silnika JPEG bez ręcznej instalacji.

Zakres P0 obejmuje lokalnie budowane pakiety Windows 11 x64, Ubuntu 24.04 x64 i macOS ARM64. Numer pochodzi z `VERSION`. CI używa zdjęć syntetycznych i wykonuje testy, kontrolę formatowania, vet i sprawdzenie typów. Własny kod ma licencję PolyForm Noncommercial 1.0.0 i informację o autorstwie Tomasza Drzymały. Autor zatwierdził wąski wyjątek LGPL dla pakietu Linux w [NOTICE](NOTICE). Zasady budowania lokalnego są w [instrukcji wydawania](doc/wydawanie.md), a warunki zależności w [rejestrze licencji](doc/licencje.md).

- [ ] **Empik Foto.** Potwierdzić import próbek z przywróconym neutralnym JFIF. Zweryfikować osobno JPEG SOF0 i SOF1.

### P1 — ergonomia

- [ ] Kolejny etap zestawienia chronologicznego — miniatura mapy Google z pinezką. Szczegóły ustalić po wdrożeniu lokalnego HTML-a.
- [ ] Własne proporcje, kolejne formaty odbitek, zapamiętywanie ostatniego formatu, katalogów i ustawień okna.
- [ ] Trwałe sesje, wznawianie, undo, filtry statusów, drag & drop i siatka trójpodziału.
- [ ] Wirtualizowana siatka, prefetch i optymalizacja na podstawie pomiarów.
- [ ] Opcjonalny zapis natychmiast po zatwierdzeniu.

### P2 — optymalizacja i rozszerzenia dystrybucji

- [ ] Benchmarki dla 100 i 1000 zdjęć obejmujące czas eksportu, pamięć i responsywność. Porównanie exec z CGO, jeśli uzasadnią je pomiary.
- [ ] Zarządzanie kolorem podglądu i DMG.

## Architektura i kontrakt eksportu

- Go odpowiada za geometrię, pliki, metadane, sesje i eksport. Wails v3, Svelte i TypeScript obsługują UI w systemowym WebView. Ramkę rysujemy w SVG lub Canvas. Ustawienia i sesje zapisujemy w JSON. Wersje zależności przypinamy.
- Eksport JPEG działa przez transformacje DCT w libjpeg-turbo / jpegtran uruchamianym przez `exec.CommandContext` bez powłoki. Dekodowanie służy do podglądu. Finalny JPEG zachowuje kwantyzację i DCT zachowanego obszaru, bez skalowania i rekompresji. Aplikacja działa offline i bez telemetrii.
- Go oblicza kadr na podstawie rzeczywistego próbkowania i siatki iMCU surowego JPEG. Weryfikujemy zachowanie częściowych bloków przy krawędziach. Proporcje zapisujemy jako liczby całkowite. Niewykonalna dokładna proporcja wymaga pokazania odstępstwa i zgody. Podgląd mapuje wynik dla EXIF 1–8, także orientacji lustrzanych.
- Zwykły tryb zachowuje obsługiwane metadane i preferuje zachowanie EXIF Orientation. Pola wymiarów i osadzone miniatury aktualizujemy lub usuwamy, gdy stały się nieaktualne. Tryb prywatny usuwa tylko informacje, których usunięcie nie wpływa na obraz, jego orientację, kolory ani zakres tonalny. Zachowuje osadzony ICC, techniczne oznaczenia kolorów, mapę HDR i dane potrzebne do jej interpretacji. Jeżeli nie da się bezpiecznie zachować warstwy lub ustalić jej roli, zgłasza jawny błąd.
- Oryginały otwieramy tylko do odczytu. Wynik zapisujemy do pliku tymczasowego w katalogu docelowym, sprawdzamy poprawność JPEG, wymiary i metadane, a potem publikujemy pod oryginalną nazwą bez nieautoryzowanego nadpisania. Sprawdzamy kolizje, aliasy i symlinki.

## Kryteria akceptacji P0

- Na **Windows, Linux i macOS** użytkownik buduje pakiet z kodu i uruchamia go, importuje setki JPG/JPEG z katalogu lub wyboru plików, przegląda naturalnie posortowaną siatkę, koryguje kadry i eksportuje zbiorczo do osobnego katalogu. Natywny pakiet macOS ARM64 pozostaje częścią weryfikacji.
- Domyślny kadr ma format 10 × 15 cm. Dostępne są pozostałe formaty z zakresu MVP, orientacje Auto, Portrait i Landscape oraz edycja, reset i obrót ramki. Podgląd, maska i wymiary odpowiadają eksportowi. Każdy kadr można zatwierdzić lub pominąć. Zmiana kadru cofa zatwierdzenie, a zatwierdzenie zbiorcze wymaga świadomej akcji.
- Eksport zatwierdzonych lub wybranych zdjęć pokazuje postęp i raport błędów per plik oraz daje się anulować. Skróty działają z właściwym modyfikatorem systemowym i z ochroną pól tekstowych. Miniatury ładują się na żądanie z ograniczonym cache i liczbą workerów.
- Testy obejmują geometrię, wszystkie orientacje EXIF, mapowanie i interakcje UI, 4:4:4, 4:2:2, 4:2:0, grayscale, baseline/progressive, nieparzyste wymiary i uszkodzone pliki. Testy integracyjne porównują DCT, tablice kwantyzacji, metadane i hash oryginału oraz sprawdzają Unicode, spacje, kolizje i anulowanie. Wyniki GUI i dystrybucji raportujemy osobno dla każdego systemu.

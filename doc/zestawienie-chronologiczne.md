# Zestawienie chronologiczne odbitek

Funkcja P0. Celem jest rozpoznawanie odbitek i układanie ich w albumie w kolejności wykonania zdjęć.

## Dwa sposoby zapisu

- **Samodzielnie.** Natywne menu aplikacji **Narzędzia → Zestawienie chronologiczne**, na macOS w systemowym górnym pasku. Polecenie korzysta z oryginałów wczytanych do bieżącej sesji. Zapis działa przed kadrowaniem i bez zatwierdzania ani eksportowania zdjęć.
- **Przy eksporcie zdjęć.** Zarówno „Eksportuj zaznaczone”, jak i „Eksportuj gotowe” przypomina przed rozpoczęciem o możliwości zapisania HTML-a. Użytkownik może kontynuować eksport z zestawieniem lub bez niego. Zestawienie korzysta z oryginałów wybranych do tej operacji i odczytuje EXIF przed eksportem JPEG-ów. Działa również z opcją „Usuń dane prywatne”. Wynik zapisu HTML i wynik eksportu JPEG są raportowane osobno. Przy ponowieniu pomijane są kopie, których zapis aplikacja potwierdziła w tej sesji i których pliki pozostają w katalogu docelowym. Inne istniejące pliki o tej samej nazwie zgłaszają kolizję.

W obu przypadkach plik `zestawienie-chronologiczne.html` trafia do wskazanego katalogu docelowego na obrobione zdjęcia. Jeżeli katalogu jeszcze nie wybrano, pokaż istniejące okno wyboru. Kolizję nazwy obsłuż jawnie. Zachowaj bieżące kadry, zaznaczenia i statusy zdjęć.

## Dane i prezentacja

- Pierwsza wersja obejmuje wczytane oryginały JPEG z EXIF. Orientację miniatury odczytaj z EXIF i pokaż całe zdjęcie z zachowaniem proporcji. Miniatura służy do rozpoznania odbitki. Rozsądny rozmiar startowy to do około 240 px na dłuższym boku. Do generowania użyj istniejącej ścieżki podglądu oryginału, jeśli spełnia te warunki.
- Tabela ma kolumny **Miniatura**, **Data wykonania**, **Godzina**. Nazwa pliku może znaleźć się w komórce miniatury, żeby ułatwić rozróżnienie podobnych odbitek.
- Źródłem czasu wykonania jest EXIF `DateTimeOriginal`. Zachowaj datę i godzinę aparatu. Przy identycznych znacznikach czasu zachowaj stabilną kolejność. Gdy EXIF jest obecny, ale czas wykonania jest brakujący lub błędny, pokaż „Brak daty wykonania” i umieść taki wiersz na końcu. Pliki bez EXIF pomiń z podsumowaniem. Data modyfikacji pliku nie służy jako zastępstwo.
- Domyślnie sortuj od najstarszej daty i godziny. Nagłówki daty i godziny pozwalają przełączać kierunek sortowania. Sortowanie działa według wartości czasowych. Przy sortowaniu po dacie godzinę traktujemy jako klucz wtórny. Przy sortowaniu po godzinie równe godziny zachowują kolejność wejściową.
- Zestawienie działa jako samodzielny HTML otwierany z dysku w Chrome. Osadź miniatury i kod sortowania. Generuj lokalnie, bez sieci, z ograniczoną pamięcią i obsługą anulowania. Oryginały otwieraj wyłącznie do odczytu. Do HTML-a trafia miniatura bez źródłowych metadanych oraz wyświetlana data i godzina. Zapis nie obejmuje GPS, ścieżek źródłowych ani metadanych innych niż te jawnie wyświetlane. Zabezpiecz nazwy plików i dane wyświetlane przed wstrzyknięciem HTML lub JavaScript.

## Kryteria odbioru

1. Polecenie pojawia się w natywnym menu. Zapis samodzielny wykonuje się przed ustawieniem lub zatwierdzeniem choćby jednego kadru. Test potwierdza pełny obraz w miniaturze także po ustawieniu kadru oraz poprawną orientację kilku wariantów EXIF.
2. Na próbce z kilkoma dniami i porami tego samego dnia plik otwiera się w Chrome offline. Kolumny sortują rosnąco i malejąco. Test obejmuje również identyczne czasy, brak czasu, brak EXIF i nazwy wymagające escapowania.
3. Obie akcje eksportu zdjęć pokazują przypomnienie. Wybór HTML używa EXIF oryginałów także w trybie prywatnym. Odrzucenie propozycji pozwala wyeksportować zdjęcia. Błąd zestawienia jest widoczny oddzielnie. Test obejmuje kolizję, anulowanie i brak zmian w plikach wejściowych.

## Weryfikacja

- W macOS sprawdzono pozycję w górnym menu. W testowej kopii z syntetycznym wejściem i wskazywanymi przez test katalogami przeszły samodzielny zapis przed zatwierdzeniem, eksport zaznaczonego zdjęcia z HTML w trybie prywatnym, eksport gotowych bez HTML i ponowienie z pominięciem zapisanych kopii.
- Chrome otworzył wygenerowany HTML z dysku offline. Sprawdzono domyślną kolejność, oba kierunki obu kolumn, stabilne remisy, wiersz bez daty, osadzone miniatury i nazwę zawierającą znaki HTML. Test Go porównał narożniki miniatur dla orientacji EXIF 2 i 6 oraz sprawdził kolizje, anulowanie i wyniki obu rodzajów eksportu.
- W lokalnej serii 201 oryginałów zestawienie zawierało 188 zdjęć. Pominięto 13 plików bez EXIF. Nie było błędów odczytu. SHA-256 wszystkich źródeł pozostało zgodne. Natywne próby na Windows i Linuksie pozostają otwarte.

## Kolejny etap

Zdjęcie lub zrzut mapy Google z pinezką lokalizacji. Przed wdrożeniem ustal format, sposób jawnego udostępniania GPS i zasady użycia map. Pierwszy etap nie odczytuje GPS na potrzeby zestawienia i nie kontaktuje się z usługami mapowymi.

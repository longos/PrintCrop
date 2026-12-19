# Historia zmian

Daty oznaczają dzień przygotowania wersji. Dla 0.1.1–0.1.6 podano datę pierwszego zapisu tych wersji w Git.

## 0.1.11 — powtarzalne pakowanie macOS, 2026-12-19

- `make app` i testy integracyjne używają przypiętego libjpeg-turbo 3.2.1 niezależnie od wersji z Homebrew.
- `make app` zapisuje zweryfikowany ZIP i instaluje rozpakowaną aplikację w `bin/PrintCrop.app`. Poprzedni pakiet zachowuje w cache.

## 0.1.10 — zestawienie chronologiczne i lokalne pakiety, 2026-12-19

- Dodano lokalne zestawienie chronologiczne odbitek z pełnymi miniaturami, datą i godziną z EXIF oraz sortowaniem offline. Zapis jest dostępny z menu Narzędzia i opcjonalnie przy obu eksportach JPEG.
- GitHub Actions sprawdza kod. Pakiety Windows, Linux i macOS użytkownik buduje lokalnie ze źródeł.
- Windows i Linux używają Ctrl+O do otwierania plików. Pakiety zawierają informacje o autorstwie i licencjach zależności.

## 0.1.9 — Ultra HDR w eksporcie prywatnym, 2026-12-16

- Eksport prywatny zachowuje ICC oraz bezstratnie kadruje obsługiwane mapy Ultra HDR. Zapisuje techniczne XMP i parametry ISO 21496-1 oraz aktualizuje indeks MPF. Przy nieobsługiwanej warstwie aplikacja podpowiada sprawdzenie podglądu eksportu z metadanymi.
- Eksport prywatny zgłasza błąd, gdy wykryje dodatkową warstwę, której nie potrafi bezpiecznie zachować.

## 0.1.8 — zgodność JPEG i publikacja macOS, 2026-12-16

- W trybie prywatnym zachowujemy techniczne oznaczenie kolorów z kodera, w tym neutralny JFIF, by poprawić zgodność JPEG z importerami.
- Skrypt publikacji pobiera identyfikator wersji roboczej z odpowiedzi GitHuba i weryfikuje sumy przesłanych plików przed publikacją.

## 0.1.7 — wydanie dla macOS ARM64, 2026-12-16

- GitHub Actions buduje i sprawdza pakiet macOS ARM64. Wydanie zawiera ZIP i plik `SHA256SUMS`.
- Poprawiono sprawdzanie architektury aplikacji i jpegtran w Xcode 16.4.
- Ponowne lokalne pakowanie może zastąpić pliki licencji tylko do odczytu.

## 0.1.6 — bezstratne kadrowanie map Ultra HDR, 2026-12-16

- Eksport MPF kadruje zdjęcie i mapę Ultra HDR we współczynnikach DCT, gdy granice kadru dokładnie odpowiadają siatce mapy.
- Eksport aktualizuje długości i przesunięcie obrazu pomocniczego w MPF oraz długość mapy w XMP. Niespójne indeksy i nieobsługiwane warianty zgłaszają błędy.

## 0.1.5 — metadane Samsung SEF, 2026-12-16

- Eksport zachowuje zweryfikowane metadane Samsung SEF 107, sprawdzając przesunięcia i kompletność rekordów po kadrowaniu.
- JPEG Motion Photo z dołączonymi danymi zgłasza osobny błąd w trybie zachowania metadanych. Przełącznik „Usuń dane prywatne” pozwala świadomie wyeksportować samo zdjęcie z osadzonym ICC.

## 0.1.4 — rozszerzony XMP i miniatury Photoshop, 2026-12-16

- Eksport z metadanymi sprawdza kompletność rozszerzonego XMP i aktualizuje odsyłacz po zmianie wymiarów.
- Eksport usuwa nieaktualne miniatury Photoshop 4 i 5, zachowując pozostałe zasoby APP13, w tym IPTC.

## 0.1.3 — ochrona prywatności z zachowaniem ICC, 2026-12-16

- Zmieniono nazwę przełącznika na „Usuń dane prywatne”. Oba rodzaje eksportu zachowują oryginalny profil ICC. Nadal usuwamy EXIF, GPS, IPTC, XMP, komentarze, miniatury i dodatkowe obrazy.
- Dodano kontrolę kompletności wieloczęściowych profili ICC i testy odrzucania niepowiązanych segmentów APP2.

## 0.1.2 — kopie bez metadanych, 2026-12-16

- Dodano przełącznik „Usuń metadane” dla podglądu, eksportu gotowych i zaznaczonych zdjęć. W raporcie widać użyty tryb.
- Dodano bezstratne odtwarzanie orientacji EXIF, propozycję dopasowania kadru oraz sprawdzanie braku dodatkowych markerów i danych po końcu obrazu.
- Tryb usuwa również profil ICC i dodatkowe obrazy HDR. Oryginały pozostają bez zmian.

## 0.1.1 — poprawka importu JPEG, 2026-12-16

- Obsłużono EXIF Orientation typu LONG z wartością 0 jako brak wskazanego obrotu oraz odczyt 8-bitowego SOF1 z jpegtran.
- Dodano podpowiedź do pola zaznaczania oraz polskie komunikaty dla ograniczeń eksportu JPEG.

## 0.1.0 — MVP lokalne, 2026-12-15

- Dodano uruchamiany z Findera pakiet ARM64 PrintCrop.app z dołączonym jpegtran i libjpeg.
- Dodano polski interfejs, import folderu i wielu plików, sortowanie naturalne, siatkę, edycję i podgląd rzeczywistego kadru.
- Dodano zatwierdzanie, pomijanie, skróty klawiaturowe, zbiorczy eksport, postęp, anulowanie i raport.
- Dodano kontrolę SHA-256 przy ponownym odczycie, usuwanie typowych miniatur oraz aktualizację standardowych wymiarów EXIF i XMP.
- Przeniesiono pomocnicze CLI do bin/tools, by uniknąć pomyłki przy uruchamianiu.
- Dodano obliczanie dokładnego kadru odbitki w Go, inspekcję JPEG i obsługę orientacji EXIF 1–8.
- Dodano lokalne CLI do sprawdzania geometrii i bezstratnego eksportu jednego pliku bez nadpisywania.
- Dodano testy integracyjne DCT, kwantyzacji, segmentów metadanych i nienaruszalności źródła.

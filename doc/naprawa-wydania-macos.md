# Naprawa publicznego wydania macOS 0.1.9

> Notatka historyczna. Projekt przeszedł na [budowanie lokalne](wydawanie.md). Poniższe zadania dotyczą wycofanego wariantu publicznego wydania binarnego.

## Diagnoza

Sprawdzony plik to `PrintCrop-0.1.9-macos-arm64.zip` o SHA-256 `2388e09b04a7a3ea4afc2b8209629842e2a038d756ca5cbba23a3320c38923d5`. Metadane pobrania wskazują GitHub Releases projektu `longos/PrintCrop`, podobnie jak ówczesny workflow w repozytorium.

- `unzip -t` przeszło. Rozpakowany `Info.plist` jest poprawny, wskazuje wersję 0.1.9 i istniejące binarium. PrintCrop i jpegtran są wykonywalnymi plikami ARM64. jpegtran ma wyłącznie systemową zależność dynamiczną od libSystem.
- `codesign -dv --verbose=4` pokazało podpis `adhoc,linker-signed`, brak TeamIdentifier i `Sealed Resources=none`. W archiwum brak `Contents/_CodeSignature/CodeResources`. `codesign --verify --deep --strict` na rozpakowanym pakiecie odrzuciło go z komunikatem `code has no resources but signature indicates they must be present`.
- Pobrany ZIP ma atrybut kwarantanny. Lokalny smoke test uruchamia binarium bezpośrednio, więc nie sprawdza scenariusza pobrania i otwarcia pakietu z Findera. Ówczesna instrukcja wydawania potwierdza brak podpisu Developer ID i notaryzacji w workflow.

## Zadania dla agenta implementacji

1. **Rozdziel pakiet testowy od publicznego wydania.** Sprawdź `scripts/package.py`, `.github/workflows/ci.yml` i `scripts/release.py`. Zachowaj testy PR bez dostępu do podpisu i poświadczeń. Przygotuj osobny chroniony etap wydania macOS, który może działać po zatwierdzeniu właściciela. Brak poświadczeń, odrzucony wynik notaryzacji lub błąd weryfikacji ma blokować publikację publicznego ZIP-a.
2. **Podpisz kompletny pakiet od środka na zewnątrz.** Najpierw zbuduj i skopiuj pliki wykonywalne, plist, ikonę i licencje. Zaplanuj podpis Developer ID Application z bezpiecznym znacznikiem czasu i Hardened Runtime. Podpisz jpegtran i ewentualne inne komponenty wykonywalne przed zewnętrznym `PrintCrop.app`. Użyj `--deep` do weryfikacji. Ogranicz uprawnienia aplikacji do faktycznie potrzebnych. Certyfikat i poświadczenia usługi Apple mają pochodzić z chronionych sekretów. Podpisywanie, notaryzacja i publikacja wymagają wyraźnego polecenia właściciela.
3. **Przygotuj notaryzację i końcowy ZIP.** Prześlij archiwum podpisanej aplikacji przez `xcrun notarytool submit --wait`. Wymagaj statusu `Accepted` i zachowaj dziennik w razie odmowy. Dołącz bilet do `.app` przez `xcrun stapler staple`, następnie sprawdź `stapler validate` i utwórz końcowy ZIP z całym pakietem. Zweryfikuj, że opcje archiwizacji zachowują podpis i bilet. SHA256SUMS oblicz z końcowego pliku, który będzie opublikowany.
4. **Sprawdź dokładnie artefakt dystrybucyjny.** Rozpakuj końcowy ZIP w nowym katalogu. Wymagaj sukcesu `codesign --verify --deep --strict`, `stapler validate`, oceny dystrybucji Gatekeeper przez `syspolicy_check distribution`, jeśli dostępne, oraz istniejącego smoke testu JPEG i WebView. Na czystym środowisku macOS ARM64 sprawdź osobno pobranie z przeglądarki, rozpakowanie i dwuklik w Finderze z włączonym Gatekeeperem. Weryfikuj wersje macOS zgodnie z deklarowanym wsparciem.
5. **Zapisz wynik i przygotuj nowe wydanie.** Uzupełnij `doc/wydawanie.md` o kroki dla właściciela oraz `PLAN.md` i `CHANGELOG.md` o faktyczne wyniki. Przygotuj nowy numer wydania zgodnie z procedurą repozytorium. Kryterium odbioru to pomyślne otwarcie aplikacji z Findera po pobraniu i rozpakowaniu ZIP-a, bez zmian ustawień Gatekeepera. Windows i Linux pozostają poza zakresem tej poprawki.

[Apple — podpisywanie pakietów i zagnieżdżonego kodu](https://developer.apple.com/library/archive/technotes/tn2206/_index.html) · [Apple — notaryzacja dystrybucji macOS](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution/) · [Apple — automatyzacja notaryzacji](https://developer.apple.com/documentation/security/customizing-the-notarization-workflow/)

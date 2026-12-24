# Blockers Log (Symptom / Cause / Fix)

Use this file to record the bugs that took the longest during build days (Day 72 format).

## 1. JSON fields missing or unexported
- **Symptom:** Response object comes back as `{}`.
- **Cause:** Struct fields were lowercase (unexported) or missing json tags.
- **Fix:** Capitalise all exported fields and keep exact `snake_case` json tags.

## 2. Uploaded images corrupted after MIME sniffing
- **Symptom:** Saved dish image fails to open in the browser even though upload returned `200`.
- **Cause:** Reading the first 512 bytes for `http.DetectContentType` moved the file cursor.
- **Fix:** Call `file.Seek(0, io.SeekStart)` right after sniffing bytes.

## 3. Service fee off by one santim
- **Symptom:** Calculated total disagrees with expected value on odd subtotals.
- **Cause:** Rounding with `math.Round` instead of integer truncation.
- **Fix:** Compute `subtotal * 5 / 100` using integer division (matches Day 52 & Day 72).

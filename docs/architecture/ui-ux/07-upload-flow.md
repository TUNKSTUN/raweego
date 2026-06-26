# 07. Upload Experience Flow

The document upload process heavily relies on Bottom Sheets rather than dedicated screens, keeping the user anchored to their current context (e.g., Home or Library).

## User Flow

1. **Trigger:** User taps a floating action button or "Upload" button.
2. **BottomSheet:** `<UploadSheet />` (`src/components/sheets/UploadSheet.tsx`) slides up from the bottom.
3. **Picker:** Invokes native iOS/Android file picker via `expo-document-picker`.
4. **Validation:** Checks if the file is a PDF/EPUB.
5. **Upload:** File is sent to the backend.
6. **Processing State:** The document appears in the Library or Home feed with a `status: 'processing'`.

## UX Gaps in Upload Flow
- **Progress Tracking:** The actual byte-upload progress is not visually represented; it snaps from "Selected" to "Processing".
- **Processing Granularity:** The UI only understands `processing` vs `ready`. It does not inform the user if the backend is currently extracting text, splitting sentences, or generating audio.
- **Failures:** If generation fails, there is no explicit "Failed" visual state or retry button built into the Document Cards yet.

# 08. Reading & Listening UX

The core value proposition screen is `/document/[id].tsx`, serving as a hybrid reader and player.

## Current Layout
1. **Hero Header:** Displays the document title, author, total pages, and a large AI-generated gradient cover art based on the title string hash.
2. **Global Progress:** A `<ProgressBar />` sits directly under the cover art, mapping global percentage completion.
3. **Primary Actions:** Huge `Listen Now` (Primary Accent) and `Download` buttons.
4. **AI Insights Grid:** Prominently placed options for `Generate Summary`, `Study Mode`, and `Ask Document`.
5. **Chapters List:** A vertically scrolling list of chapters. Completed chapters show a checkmark, incomplete chapters show the index number.
6. **Bookmarks:** A list of previously saved quotes.

## Analysis of Flow
- **Play Button Invocation:** Tapping "Listen Now" routes to `/document/[id]/player` (which currently seems to be a conceptual overlay or nested route).
- **Missing Inline Reader:** There is currently NO visible full-text reading interface. The UX treats the document as an Audiobook (Chapters -> Play) rather than a Kindle with audio overlay. The user cannot see the sentences highlighting as they listen.

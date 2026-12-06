---
title: Typography
description: Learn about Solsynth Works' typography standards and best practices.
---

# Typography

Typography covers physical print publications and the presentation of
digital content. Good typography makes content easier to read and use.
Solsynth Works has a set of typography standards so that products and
documentation look and work consistently.

## Font Selection

- Use readable sans-serif fonts as the primary typeface. Solar Network's brand font is **Nunito**; for CJK (Chinese, Japanese, and Korean) languages, use the **Noto Sans** series as a supplement.
- Avoid using too many different fonts; typically, limit usage to no more than two fonts (one for headings and one for body text) to maintain consistency.
- When you need a serif font, do not mix sans-serif and serif fonts on the same surface.

## Font Size and Line Height

- The recommended body font size is 16px to 18px for comfortable reading.
- Heading font sizes should follow the heading hierarchy so the structure stays clear.
- Do not set line height too large; it wastes space and makes the text feel disconnected.
- Add a margin of 2x to 3x the font size between paragraphs to separate content blocks.
- When using non-CJK characters within Chinese text, add a space before and after them.
    - ✅ `这是一个 Solsynth Works 标准的例子。我们的稳定性达到了 100%，真是可喜可贺！` (This is an example of a Solsynth Works standard. Our stability has reached 100%, which is truly gratifying!)
    - ❌ `这是一个Solsynth Works标准的例子。我们的稳定性达到了100%，真是可喜可贺！`
- Pay attention to languages with case distinctions (such as English) and use the correct capitalization for brand names.
    - ✅ `Solian / Solar Network / iPhone / iOS / macOS`
    - ❌ `solian / solar network / Iphone / ios / MacOS`
    - For brand names without a clearly defined capitalization, use Title Case (capitalize the first letter of each word).
    - ✅ `Open Source / Pull Request / Code Review / Android`
    - ❌ `open source / pull request / code review / android`

## Wording and Diction

- Use concise, clear language and avoid complex sentence structures.
- Avoid excessive jargon. Explain technical terms the first time they appear so a broad audience can follow. After the first mention of a foreign word, put the original term in parentheses.
- If you use honorifics (polite language), use them consistently through the whole article. If you don't, keep that tone throughout; don't mix the two.
- Use appropriate punctuation. Choose between Chinese and English punctuation based on the primary language of the sentence, and don't mix them.
- Emojis display inconsistently across platforms and devices, and most of them aren't particularly cute, so avoid them in formal documentation. Use Kaomoji or ASCII art instead to express emotion or emphasize content.

## Markdown Writing

Most Solsynth Works documentation and content is written in Markdown.
In Markdown, a blank line is what starts a new paragraph.
So, without soft breaks, keep each line in the source file no longer than
80 characters, and never wider than the editor width of VS Code with
default sidebars on a 14-inch screen. Also leave a blank line between
different syntax blocks so the page renders correctly and the source stays
readable.

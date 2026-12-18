# Changelog fragments

Each pull request with a user-visible change adds a kebab-case Markdown file here, such as `choose-receive-folder.md`, instead of editing `CHANGELOG.md`:

```markdown
### Added

- Choose the receive folder on Android. (#6 by @houko)
```

Use only the Keep a Changelog headings `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` and `Security`, with one plain sentence of at most 120 characters per bullet, ending with its pull request and author. A release rewrites `CHANGELOG.md` from these fragments and deletes them; keep this file.

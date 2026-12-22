# Changelog

## 0.0.7 (2026-12-22)

- fix: build universal macOS packages by default (f22ede7)

[Full Changelog](https://github.com/ntnyq/rivu/compare/v0.0.6...v0.0.7)

## 0.0.6 (2026-12-19)

- feat: adopt MyGo native desktop improvements (a3e0222)
- fix: isolate updater test proxy environment (4f974ed)
- feat: upgrade to MyGo 1.0 beta and adapt desktop UI across platforms (4aa48c5)
- feat: add super seeding, tracker reannounces and native folder watching (4ae6dea)

[Full Changelog](https://github.com/ntnyq/rivu/compare/v0.0.5...v0.0.6)

## 0.0.5 (2026-11-22)

- fix: harden torrent admission and desktop lifecycle (717842a)
- fix(session): harden torrent imports and recovery (cdb4fea)
- fix(app): serialize desktop actions and coordinate shutdown (a955342)
- fix(i18n): label tracker announce times as estimates (c0eae68)
- fix: report peer proxy failures and allow system route retries (7db6226)
- fix: support opt-in Web Seeds and move updater progress to a window (c976fe1)

[Full Changelog](https://github.com/ntnyq/rivu/compare/v0.0.4...v0.0.5)

## 0.0.4 (2026-10-23)

- fix: recover interrupted Windows update checks (23b32f9)
- fix: support proxy downloads and restore windows from tray (3759848)

[Full Changelog](https://github.com/ntnyq/rivu/compare/v0.0.3...v0.0.4)

## 0.0.3 (2026-10-18)

- feat: add feedback button to update settings (9e20fe3)
- fix: adapt desktop windows and storage across platforms (a0d507f)
- fix: use platform-neutral localized copy (5f5ed16)

[Full Changelog](https://github.com/ntnyq/rivu/compare/v0.0.2...v0.0.3)

## 0.0.2 (2026-10-17)

- feat: add signed cross-platform release packages (15ed2d4)

[Full Changelog](https://github.com/ntnyq/rivu/compare/v0.0.1...v0.0.2)

## 0.0.1 (2026-10-17)

- fix: center empty downloads and enable sidebar toggle (b1371f4)
- feat: add multilingual support and refine interface controls (7c70296)
- fix: harden torrent handling and preserve transfer intent (bb30aa6)
- feat: refactor session ownership and expand transfer workflows (3c40c96)
- refactor: use semantic keys in translation catalogs (0d2a854)
- fix: refine sidebar layout and empty state (c8681c4)
- refactor(i18n): migrate to MyGo typed translation catalogs (0e85491)
- refactor: consolidate native application structure (1098ded)

## Unreleased

- Add Simplified Chinese, Traditional Chinese, English, Japanese and Korean translations for the interface, native menus, notifications and application messages.
- Follow the system language by default, with a saved override in General settings that applies immediately.

# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `goalimtalk`: provider-neutral `Sender` interface, `Message`/`Recipient`/`Button`/`Fallback`/`Result` types and validation.
- `goalimtalk/aligo`: Aligo provider with send (buttons, SMS fallback, reservations, test mode), automatic token management, reservation cancel, template list and remaining balance.
- `goalimtalk/goalimtalktest`: in-memory `Recorder` for tests.

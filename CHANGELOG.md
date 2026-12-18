# Changelog

All notable changes to charlotte are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and charlotte uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - YYYY-MM-DD

First release.

### Added

- Ported over existing files from the old repo
- Fixed issue with missing go.sum
- Fixed crash when Last-Modified header is missing
- Fixed issue where an overwritten sitemap could become corrupted
- Fix date issue where the Format call was producing the wrong dates
- Added support for using a port number with URLs
- Added some error handling for unreachable URLs and require http or https
- Upgrade to Go 1.26.12
- Check for errors when saving the sitemap file
- Prevent colly from adding duplicate pages

[Unreleased]: https://github.com/mobiusdroid/charlotte/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/mobiusdroid/charlotte/releases/tag/v0.1.0

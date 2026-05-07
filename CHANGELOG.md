# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial release with structured JSON logging
- Hourly log file rotation with configurable naming (`appId-YYYYMMDD-HH.json`)
- Configurable output streams: stdout, file, or both
- Automatic log file cleanup based on retention policy
- Grafana-ready filtering with `project`, `appId`, and `serverId` fields
- Support for multiple log levels: trace, debug, info, warn, error
- Thread-safe logging with mutex protection
- Comprehensive test coverage

### Features
- Built on `github.com/rs/zerolog` for high-performance structured logging
- Global `Log` instance for use across application packages
- YAML configuration support for all logger settings
- Graceful shutdown via `Close()` method

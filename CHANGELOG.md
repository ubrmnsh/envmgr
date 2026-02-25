# Changelog

All notable changes to this project will be documented in this file.

## [1.3.0] - 2026-02-25

### Improved
- Better visual formatting in edit command
  - Variables now display with spacing: `KEY = value`
  - Added visual separator between variables and actions

## [1.2.0] - 2026-02-20

### Fixed
- Pressing ESC now exits cleanly from edit prompts

## [1.1.0] - 2026-02-20

### Added
- `.env` fallback support
  - `run` command falls back to `.env` in current directory if env not found
  - Use `.` as env name to explicitly use `.env` from current directory
  - `edit` command now shows `.env (current)` option if `.env` exists

## [1.0.0] - 2026-02-20

### Added
- Initial release of envmgr CLI tool
- `create` command - interactively create new environment files
- `list` / `ls` command - list all saved environments
- `delete` / `rm` command - delete an environment file
- `edit` command - interactive editor with search/selection
  - Search and select environment to edit
  - Select specific key-value pair to modify
  - Edit key or value independently
  - Add new variables
  - Delete existing variables
- `run` command - execute commands with specified environment loaded
- Configurable env storage directory with `--dir` flag (default: `.envs`)

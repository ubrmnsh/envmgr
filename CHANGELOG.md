# Changelog

All notable changes to this project will be documented in this file.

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

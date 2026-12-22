# File index

Generated from first-line comments by `scripts/update_agents_file_index.py`. Do not edit below the heading.

- `.custom-gcl.yml`: Build the golangci-lint binary with the shared project linters.
- `.github/workflows/ci.yml`: Run cross-platform checks with shared setup, coverage and generation gates.
- `.golangci.yml`: Static analysis and formatting rules for the Go code.
- `AGENTS.md`: Working in genaitools
- `Makefile`: Format, verify and test the Go tools and agent file index.
- `README.md`: genaitools
- `example_test.go`: Demonstrate streaming tool calls.
- `genaitools.go`: Built-in tools: arithmetic calculator, current date and clock time
- `genaitools_test.go`: Test tool call execution and error handling.
- `pyproject.toml`: Locked Python development tools and repository script checks.
- `scripts/check-staged.sh`: Checks that the staged snapshot has a current file index.
- `scripts/install-git-hooks.sh`: Configures this checkout to run the repository's versioned Git hooks.
- `scripts/lint_binaries.py`: Lint git-tracked files for unexpected binary data and executable files.
- `scripts/update_agents_file_index.py`: AGENTS_INDEX.md generation, first-line topic validation
- `shelltool/shelltool.go`: Shell tool entry point: per-OS sandbox selection, network toggle, script temp file
- `shelltool/shelltool_darwin.go`: Run shell tools in the macOS sandbox.
- `shelltool/shelltool_other.go`: Run shell tools in the bubblewrap sandbox.
- `shelltool/shelltool_test.go`: Test shell sandboxing, command execution and network access.
- `shelltool/shelltool_windows.go`: Report unsupported shell sandboxing on Windows.

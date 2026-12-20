# Command definition fixtures

Hand-written fixtures shared by the Go and Python test suites (they are not generated). Both SDKs must
produce exactly the same results from them:

- `confiot_commands.json`: a `.confiot` file (namespace `COMMANDS`). Decoding it and encoding it back must
  give the same JSON, and `commandsConfiguration` / `CommandsConfiguration()` must keep the valid entries only.
- `validation_cases.json`: one command definition and a table of payloads with the exact violations
  (`path` + `message`, in order) that `ValidatePayload` (Go) and `validate_payload` (Python) must report.

Consumers: `go/entities/command_validation_test.go`, `go/entities/confiot_file_test.go`,
`python/tests/test_command_validation.py`, `python/tests/test_confiot_file.py`.

# Changelog

## 4.42.1

### Python

* No changes in this release (version aligned).

### Dart

* Fixed the Tenvio lists coming back empty when the backend answers a nested warehouse with a `null` name (for example `{"id": "35101", "name": null, "mode": null}`): one such record made the whole `fetchAll` fail with `internalError`.
* **Behaviour change (JSON)**: a Tenvio warehouse without `name` now decodes as `null` in `TenvioItem.warehouse`, `TenvioOrder.warehouse/destinationWarehouse`, `TenvioPackage.warehouse/destinationWarehouse`, `TenvioDispatchGuide.warehouse` and `TenvioHomeDriverItem.warehouse`. The `warehouseId` and `destinationWarehouseId` fields are decoded as before. `Asset.name` is still required.

### Go

* No changes in this release (version aligned).

## 4.42.0

### Python

* No changes in this release (version aligned).

### Dart

* Added the `tenvio` module (`package:layrz_sdk/layrz_sdk.dart`), ported from `layrz_models` and aligned with the backend GraphQL schema, so the Tenvio apps no longer need `layrz_models`. Models: `TenvioMatrixItem`, `TenvioItem`, `TenvioItemQuantity` (backend type `TenvioOrderItemQuantity`), `TenvioOrder`, `TenvioOrderPhotos`, `TenvioPackage`, `TenvioPackageQuantity`, `TenvioPackageHistory`, `TrackedTenvioPackage`, `TenvioDispatchGuide`, `TenvioRoute`, `TenvioDriver`, `TenvioHomeDriverItem`, `TenvioHomeDispatchGuideItem`, `TenvioUnregisteredUser`, `TenvioMonitorAccess`, `TenvioCustomProperty` and `TenvioDestinationSetup`, each mutable `*Input` as an `@unfreezed` class, and the enums `TenvioOrderStatus`, `TenvioPackageStatus`, `TenvioDispatchGuideStatus`, `TenvioItemLocation`, `TenvioItemStatus`, `TenvioOrderPhotoStatus`, `TenvioDestinationType`, `TenvioPropertyDataType` and `LabelFormat`. Statuses expose `Color` literals and the destination type exposes an `MdiIcons` icon. The old `*Converter` classes were not carried over, the models use `@JsonEnum`.
* Added the API callers used today by the Tenvio apps. They authenticate only through the connector's `Authorization` header (an `apiToken` variable is never sent) and require `appId`, except `TenvioPackage.track`: `TenvioMatrixItem.fetchAll/fetch/deleteMultiple` and `TenvioMatrixItemInput.save`; `TenvioItem.fetchAll/fetch/deleteMultiple/generateLabel/bulkAdd` and `TenvioItemInput.save`; `TenvioDriver.fetchAll/fetch/deleteMultiple` and `TenvioDriverInput.save`; `TenvioOrder.fetchAll/fetch/initialize/startPacking/close` and `TenvioOrderInput.save` (with `shouldStart`); `TenvioPackage.fetchAll/fetch/open/track/fetchReceiving/initialize/loadItems/closeCurrent/generateLabel`; `TenvioDispatchGuide.fetchAll/fetch/initialize/startLoading/load/startValidation/generateLabel` and `TenvioDispatchGuideInput.save` (with `shouldStart`); `TenvioMonitorAccess.fetch` and `TenvioMonitorAccessInput.save`; and `TenvioDestinationSetup.save`. The operations that have no `result` in the backend (`deleteTenvioDrivers`, `deleteTenvioItems`, `deleteTenvioMatrixItems`, `closeCurrentTenvioPackage`, `loadTenvioItemsIntoAPackage`) do not select it. The label mutations return the base64 PNG. Every entity has a `static GqlFragment get fragment` with only fields that exist in the backend (`User.tenvioPhone` is never selected).
* The driver app flow (confirm, departure, finish, deliver, drop off failed, returned, set active, route optimization, drivers home, driver login, driver session and start load wait) has models but no callers yet. `generateTenvioMatrixItemLabel` and `generateTenvioLabel` do not exist in the backend and were not ported, so there is no matrix item label caller.
* **Behaviour change (JSON)** compared with the same models in `layrz_models`: `TenvioPhotos` is now `TenvioOrderPhotos`, with `urls` as `List<String>` (it was a single `String?` and decoded wrongly) and `packageId` (was `packagedId`); `TenvioPropertyDataType.mutipleChoices` is now `multipleChoices` (the wire value `MULTIPLE_CHOICES` is unchanged); `TenvioDispatchGuideInput` no longer has `warehouseId` nor `status` (the backend rejected them), and its `save` answers `badRequest` locally when `id` is `null`.
* **Behaviour change (JSON)**: removed what the backend does not have: `TenvioItem.movements`, `TenvioOrder.packedImage`, `TenvioItemMovement` and `DropoffFailedReason`.
* **Behaviour change (JSON)**: fields that are nullable in the backend are nullable in Dart: `TenvioMatrixItem.code`, `TenvioOrder.warehouse` and `warehouseId`, `TenvioDriver.name`, `TenvioDispatchGuide.ownerId`, `TenvioUnregisteredUser.name` and `email`. The list fields that the backend may answer as `null` decode as an empty list when the model has a default.
* Added the fields and enums that the backend has and Dart lacked: `TenvioItem.status/packageId/package/orderId/order`, `TenvioPackage.order/orderId/dropOffFailedReason/packers/packersIds/driver/driverId/totalItems/appId`, `TenvioMatrixItem.orders/totalOrdered`, `TenvioDispatchGuide.ownerId`, `TenvioUnregisteredUser.addressIsPlusCode/orders` (and `TenvioUnregisteredUserInput.addressIsPlusCode`), `TrackedTenvioPackage.id`, `TenvioPackageHistory.madeById`, `TenvioItemQuantity.orderId/order`, `TenvioOrder.itemsIds`, and the enums `TenvioItemStatus`, `TenvioOrderPhotoStatus` and `LabelFormat`.
* The `unknown` values of `TenvioOrderStatus`, `TenvioPackageStatus`, `TenvioDispatchGuideStatus` and `TenvioItemLocation` are only decoding fallbacks, the `*Input` models never send them. `TenvioCustomProperty.defaultValue` accepts a string, a number or a JSON structure through `TenvioDynamicValueConverter`.

### Go

* No changes in this release (version aligned).

## 4.41.0

### Python

* Added the `.confiot` command-definition entities, ported from Dart: `CommandDefinition`, `CommandPayloadDefinition`, `CommandPayloadDataType`, `CommandDefinitionSource`, `ConfIoTNamespace` and `ConfIoTFile` (with the `commands_configuration` property). They use camelCase JSON aliases, accept snake_case names too, and always dump every key (`null` when unset). Unknown enum strings fall back to `CUSTOM`, `STRING` and `UNKNOWN`.
* Added `CommandDefinitionSource.NATIVE` (the device's native protocol, for example the Teltonika text commands).
* Added the payload validator `validate_payload(definition, payload)`, which raises `CommandValidationError` carrying every `CommandViolation` (`path` + `message`, for example `params[1].id`). It rejects unknown keys and checks required, STRING (length, full-match regex), INTEGER (no decimals), FLOAT, BOOLEAN, CHOICE, CHOICE_INDEX, NESTED, LIST (`nested` describes each element, `max_quantity`) and BLUETOOTH_PAIR (MAC address or list of them). Regexes must avoid lookarounds and backreferences so they also work in Go RE2.

### Dart

* Added `CommandDefinitionSource.native` (`NATIVE`), the device's native protocol, for example the Teltonika text commands. Older SDK versions decode it as `custom`.
* Fixed saving an inbound protocol failing with `Field "translationKey" is not defined by type "CommandDefinitionInput"`. **Breaking change**: `InboundProtocolInput.commandsStructure` is now `List<CommandDefinitionInput>` (was `List<CommandDefinition>`). Added `CommandDefinition.toInput()` and `CommandPayloadDefinition.toInput()` to convert fetched definitions; callers that assigned `CommandDefinition` values must call `.toInput()`.
* **Breaking change**: removed `CommandDefinition.translationKey`; the API never had it. Parsing a command JSON that still contains `translationKey` (for example old `.confiot` files) keeps working, the key is ignored and never serialized.

### Go

* Added the `.confiot` command-definition entities, ported from Dart: `entities.CommandDefinition`, `entities.CommandPayloadDefinition`, `entities.ConfIoTFile` (with `CommandsConfiguration()`), and the enums `enums.CommandDefinitionSource`, `enums.CommandPayloadDataType` and `enums.ConfIoTNamespace`. Nullable fields are pointers, every key is always marshaled (`null` when unset) and unknown enum strings fall back to `CUSTOM`, `STRING` and `UNKNOWN`.
* Added `enums.CommandDefinitionSourceNative` (`NATIVE`).
* Added `entities.ValidatePayload(def, payload)`, which returns a `*entities.CommandValidationError` with every `CommandViolation` found; it applies the same rules and messages as the Python `validate_payload`. Shared fixtures live in `interop/commands/`.

## 4.40.1

### Python

* No changes in this release (version aligned).

### Dart

* No changes in this release (version aligned). `Asset.primary` is a stored API field in Dart, not a computed property.

### Go

* `Asset.Primary()` was a stub that always returned `nil`. It now matches the Python `Asset.primary` property: it returns `nil` unless the operation mode is `SINGLE` or `MULTIPLE`, otherwise the first device in `Devices` with `IsPrimary` set, or `nil` when there is none. It is also safe on a nil receiver.

## 4.40.0

### Python

* `AtsPossibleEntry` adds the required `pk` field (JSON `id`), matching Go and the entities the ATS service reads. **Behaviour change (JSON)**: payloads without `id` no longer validate and the dump now includes `id`.
* `AtsReception` adds `is_calculated` (`bool`, default `False`).
* `Function` now serializes `maximum_time` and `minutes_delta` as float seconds (like `Trigger` timedeltas) instead of the ISO 8601 pydantic default. **Behaviour change (JSON)**: needed so Python and Go exchange the same wire format; float seconds are still accepted on input.

### Dart

* No changes in this release (version aligned). Dart has no `AtsPossibleEntry` or `AtsReception` equivalent with these fields, and its `Function` is an API model with a different shape.

### Go

* Added the `Function` entity (`id`, `name`, `maximum_time`, `minutes_delta` as `*types.Duration` float seconds, `external_identifiers`, `credentials`, `assets`, `owner_id`, `algorithm_id`).
* `AtsPossibleEntry` adds `ID` (JSON `id`).
* `AtsReception` adds `IsCalculated` (JSON `is_calculated`, always emitted).

## 4.39.0

### Python

* `Locator.mqtt_config` now defaults to `None` (still nullable, still always dumped as `null`), so a payload that omits the key validates instead of failing. Previously the field was required.

### Dart

* No changes in this release. (`Trigger.hasCaseExpirity`, `Locator.mqttConfig` and `Locator.updatedAt` already exist in the GraphQL model.)

### Go

Goal: the JSON of `Trigger`, `Locator`, `Asset` (with its nested entities), `AssetMessage` and the new `AssetConstants` now equals Python's `model_dump(mode='json', by_alias=True)`, so Python services (`Trigger.model_validate`, `Locator.model_validate`, ...) can consume payloads produced by Go services. Golden fixtures generated from Python (`interop/parity/generate_current.py`) are asserted in `go/entities/parity_current_test.go`.

* **Behaviour change (JSON) / breaking:** `Trigger.HasCaseExpiry` is now serialized as `has_case_expirity` (it was `has_case_expiry`, a key Python never read). The Go field name is unchanged.
* **Breaking (Go API):** `Trigger.Sequence` is now `int` (was `*int`) and `Trigger.IsPlainCrontab` is `bool` (was `*bool`); both are always serialized (`0` / `false` by default), like Python.
* **Behaviour change (JSON):** `Trigger` writes every key, with `null` / `[]` / `false` instead of omitting empty values (`omitempty` removed), an empty `Type` as `null`, and a zero `when_case_expires_delta`, `search_time_delta` or `locator_expires_delta` as `null` (Python returns `None` for a zero timedelta there). A missing `color` decodes as `#2196F3`, `priority` accepts numeric strings and falls back to `0`, and a non-list `manual_action_fields` becomes `[]`.
* **Behaviour change (JSON) / breaking:** `enums.Weekday` values are now `MON`, `TUE`, `WED`, `THU`, `FRI`, `SAT`, `SUN` (were `MONDAY`..`SUNDAY`), the values Python and Dart use. The Go constants keep their names.
* **Behaviour change (JSON):** `Locator` adds `updated_at` (`UpdatedAt types.UnixTime`) and `mqtt_config` (`MqttConfig *LocatorMqttConfig`, always written, `null` when nil); `assets`, `geofences` and `triggers` are always written (`[]` when nil) and `expires_at` / `customization_id` are written as `null` instead of omitted. New `entities.LocatorMqttConfig`.
* New `entities.AssetConstants` (`distance_traveled`, `primary_device` default `N/A`, `elapsed_time` in seconds).
* **Behaviour change (JSON):** `Sensor` now carries every Python field (`slug`, `type`, `subtype`, `has_validator`, `min_value`, `max_value`, `is_instant`, `ranges`, `has_headers`, `headers`, `csv_separator`, `parameter`, `parent_id`, `function_id`, `is_legacy`, `max_history_search`) and always writes `formula`, `script`, `mask` and `measuring_unit`. `max_history_search` is written as an ISO 8601 duration (`PT1M`), exactly as Python does. New `enums.SensorType`, `enums.SensorSubtype`, `entities.SensorRange`, `types.IsoDuration` and `types.IntOrFloat`. `SensorMask` always writes its four keys and keeps the int/float kind of `value` (numeric strings become floats, like Python).
* **Behaviour change (JSON):** `CustomField` adds `id` (`null` when unset); `Geofence.owner_id` is always written (`null` when unset), nil geometries are written as `{}` and geometry numbers keep their input text.
* `types.Time` (`exact_hour`) writes and reads microseconds (`08:30:00.250000`) and accepts `HH:MM`.
* Documented difference kept on purpose: `Device.model` (when `nil`) and `Asset.authenticated_users` / `authenticated_assets` (when empty) are still omitted, because the Kafka devices service contract is Python 4.2.11 where those keys do not exist. Python fills the same defaults, so the decoded models are identical.

## 4.38.3

### Python

* No changes in this release (version aligned).

### Dart

* `device`: `Device.fetch` now accepts an optional `extraFields` list of `GqlField`, rendered next to the fragment in the `result` field, so callers can request fields such as `additionalFields` on a single device fetch. Mirrors `Device.fetchAll`.

### Go

* No changes in this release.

## 4.38.2

### Python

* No changes in this release (version aligned; 4.38.1 was never published after a failed release).

### Dart

* `geofences`: `ExternalGeofence.import` now sends `apiToken` as an explicit `importGeofencesFromExternal(apiToken: $apiToken, data: $data)` argument, matching the backend schema. The mutation previously only sent `data`, so the API token relied solely on the connector's auth header. (Published as 4.38.1 before this release; see note below.)

### Go

* No changes in this release.

> Note: 4.38.1 only partially released — the Dart package published to pub.dev, but the Python upload failed (version wasn't bumped there) and the release tag was rolled back. 4.38.2 re-releases the same Dart change with Python aligned, so pub.dev has both 4.38.1 and 4.38.2 of the Dart package with identical content.

## 4.38.0

### Python

* `BroadcastPayload` adds `parent_devices` (`list[Device]`, default empty): the devices that have the primary device as a peripheral (e.g. the gateway of a sensor), ordered by id.

### Dart

* No changes in this release (version aligned).

### Go

* `BroadcastPayload` adds `ParentDevices` (`[]Device`, JSON `parent_devices`, omitted when empty): the devices that have the primary device as a peripheral (e.g. the gateway of a sensor), ordered by id.

## 4.37.0

### Python

* Added `SALE_RETURN`, `LOAN`, and `LOAN_RETURN` to `OrderCategories`, matching the Dart SDK. Operations with these categories failed validation in `AtsOperation`.

### Dart

* No changes in this release (version aligned).

### Go

* Added `SALE_RETURN`, `LOAN`, and `LOAN_RETURN` to `OrderCategories`.

## 4.36.0

### Python

* No changes in this release (version aligned).

### Dart

* Added `OutboundServiceInput.blank` and `OutboundStructureInput.blank`, which build growable collections. The default constructors fall back to `const` collections that throw on write, so a form that mutates a new input in place lost its credentials (the mutation was sent with `credentials: {}`).

### Go

* No changes in this release (version aligned).

## 4.35.2

### Python

* Report export now records the workbook title (report name) and author (`XLSX_AUTHOR`) in the document properties via `set_properties`; xlsxwriter already stamps the UTC time and the application.

### Dart

* No changes in this release (version aligned).

### Go

* Report export writes the same document properties as the Python engine instead of the excelize placeholders (author `xuri`, fixed 2006 date, `Go Excelize`): title = report name, author and last modified by `Layrz` (exported as `XLSXAuthor`), created/modified = export instant in UTC, application `Microsoft Excel` `12.0000`. The instant comes from `ExportOptions.Now` (defaults to `time.Now`) and is read once, so the file name and the properties match.
* Parity with Python `layrz_sdk` 4.2.11 for the Kafka devices service paths, proven by golden fixtures under `go/entities/testdata/parity` (generated by `interop/parity/generate.py`) and `go/entities/parity_test.go`. Deliberate differences are listed in `knownDivergences` and asserted by the tests.
* **Behaviour change (JSON):** `Asset` now serializes every field in the Python order (`id, name, vin, plate, kind_id, operation_mode, sensors, custom_fields, devices, children, static_position, points, primary_id, contacts, owner_id, partition_number, authenticated_users, authenticated_assets`): nil slices become `[]` and nil pointers `null`, except `authenticated_users` and `authenticated_assets`, which Python 4.2.11 does not have and which keep `omitempty` (absent when empty). `StaticPosition.altitude` is `null` when nil. `Device.protocol_id` and `Device.modbus` are `null` when nil (`model` is still omitted when nil). `ModbusConfig.parameters` is `[]` when nil.
* **Behaviour change (JSON floats):** floats are written with Python `repr` text like `json.dumps` (`0.0`, `19.0`, `1e-05`, `1e+21`) instead of Go's `0`, `19`, `0.00001`. Affects `types.Duration`, `types.UnixTime`, `StaticPosition` (latitude, longitude, altitude), and `DeviceMessage` / `AssetMessage` (`distance_traveled`, `elapsed_time`, `received_at` and every `float64`, recursively, inside `position`, `payload` and `sensors`; `json.Number` is still emitted verbatim). NaN and Inf are a marshal error (Python would emit the invalid tokens `NaN` / `Infinity`). Added `types.PyFloat`, `types.PyValue` and `types.FormatPyFloat`; the parity tests now also compare number token text.
* `Asset` unmarshal is lenient like Python: a `static_position` that is not a valid JSON object becomes nil, ASSETMULTIPLE assets drop their devices and every other mode drops its children, and a null or unknown `operation_mode` is an error (a missing or empty one is still accepted). `points: null` is accepted (Python rejects it). Added `AssetOperationMode.IsValid()`.
* **Behaviour change (`DeviceMessageFromMap`):** `timestamp` must be a JSON number (float, integer kinds or `json.Number`); strings, null, bool, negative values and values beyond year 9999 (for example millisecond timestamps) now return an error. A missing `timestamp` still falls back to now. A device with `protocol_id` 0 is rejected like nil. Position values accept `json.Number` (decode Kafka JSON with `UseNumber()` to keep large integers exact) and keep the int/float distinction; bool position values are dropped (Python coerces them). The UUIDv7 id uses Python's `compose_uuid` millisecond rounding.
* **Behaviour change (`PointGis`):** `DeviceMessage.PointGis` and `AssetMessage.PointGis` format coordinates like Python (`POINT(-99.1332 19.4326)`, `POINT(-99 19)` for integers, `POINT(-1e-05 1e-05)`) instead of `%f`.
* Added `ModbusWait` and `enums.ModbusStatus`, with Python's coercions (`port_id` int or numeric string; `split_each` lenient; hexadecimal strings for the address, length, function code and controller address).
* `ModbusConfig` / `ModbusParameter` unmarshal is strict like Python: `port_id` is required and must be a string, hexadecimal fields accept ints or base-16 strings (optional `0x`), and `split_each` accepts an int or a decimal string (floats are rejected). Added `ModbusSchema.IsValid()`.
* **Deprecated:** `ModubsParameter` is renamed `ModbusParameter`; the old name remains as a type alias.
* Fixed `types.Uuid.UnmarshalJSON` to unquote the JSON string before parsing and to reject non-strings.
* Added package `helpers` (`go/helpers/uuid.go`), the counterpart of Python `layrz_sdk.helpers.uuid`: `ComposeUUIDv7(t, bound)` / `ComposeUUIDv7String` (`BoundLower` / `BoundUpper`, same bit layout and millisecond rounding as `compose_uuid`), `ExtractTimestampFromUUIDv7(string)` and `ExtractTimestampFromUUID(uuid.UUID)` (UTC, millisecond precision; error for non-UUIDv7 or beyond year 9999, like Python), `MillisFromTime` and `ErrNotUUIDv7`. Added `types.Uuid.Time()`. `DeviceMessage` now uses them, behaviour unchanged.

## 4.35.1

### Python

* LCL (`LclCore`) is not supported on musl-based systems (Alpine): Go shared libraries cannot be loaded by musl, so `perform()` raises a clear `ImportError` there. The rest of the SDK installs from the sdist on Alpine without Go or a C compiler. This fixes the 4.35.0 release, which was not published to PyPI because the Alpine verification failed.
* CI: the release no longer verifies the sdist on Alpine; musl-based systems are not supported for LCL.

### Dart

* No changes in this release (version aligned).

### Go

* No changes in this release.

## 4.35.0

### Python

* `LclCore` now runs on the Go LCL engine through `ctypes`. The library is loaded lazily on first use, and the `LAYRZ_SDK_LCL_LIB` environment variable overrides its path. The public API is unchanged, and `perform()` still returns a JSON string.
* **Deprecated:** the `additional_globals` and `additional_locals` arguments of `perform()` are ignored and emit a `DeprecationWarning`. They will be removed in a future major release.
* **Behaviour change (formulas):** only LCL function calls, literals, arithmetic, comparisons, `and` / `or` / `not` and parentheses are supported. Subscripts, attribute access, keyword arguments, Python builtins (such as `len`), f-strings, list and dict literals, lambdas and `%` string formatting now return an `Invalid arguments - ...` result.
* **Behaviour change (REGEX):** `REGEX` uses Go RE2, so look-around, back-references and atomic groups are not supported, and `\D`, `\W` and `\S` inside character classes are ASCII-only.
* **Behaviour change (UNIX_TO_STR):** `%s` in `UNIX_TO_STR` formats is epoch seconds.
* Packaging: platform wheels bundle the library for Linux x86_64 and aarch64 (manylinux_2_28) and macOS arm64 and x86_64 (12+). An sdist embeds the Go source so other platforms (Alpine/musl, Windows, older glibc) compile the library on install, which requires Go, a C compiler and `CGO_ENABLED=1`. `setuptools-scm` was removed from the build requirements.
* CI: wheels are built with cibuildwheel, the sdist build is verified on Alpine, and the Python checks install the Go toolchain.

### Dart

* No changes in this release.

### Go

* Added the `lcl` package (`github.com/layrz-software/layrz-sdk/go/v4/lcl`), a Go port of the LCL engine. It includes a parser and evaluator for the supported subset of Python expressions and all 50 LCL functions.
* Parity evidence: output is byte-identical to the 4.34.0 Python engine across 10,901 fixtures under `go/lcl/testdata/parity`. The fixtures are regenerable from a frozen `reference_core.py`.
* Added the `cabi` package, which exports `LclPerform` and `LclFree` as a C shared library. Build it with `make -C go cabi`.
* The LCL engine resolves time zones from an embedded copy of the Python `tzdata` database (version in `go/lcl/internal/tzdb/VERSION`, currently 2026.6 / IANA 2026f), falling back to the host zoneinfo only for zones it does not contain, so results are identical on every host.

## 4.34.0

### Python

* Duplicate sheet names no longer crash the XLSX export. Colliding names get a numeric suffix (`_2`, `_3`, ...), compared case-insensitively and kept within Excel's 31-character limit. For example, `Report`, `report` and `Report` are written as `Report`, `report_2` and `Report_3`.
* Password encryption now uses `msoffcrypto-tool` in memory (Agile AES-256 / SHA-512, up from msoffice-crypt's AES-128 / SHA-1). There is no external binary and no shell call, and the password is no longer written to the logs.
* `msoffice_crypt_path` is deprecated and ignored. Its default is now `None`, and passing a value emits a `DeprecationWarning`.
* Passwords longer than 255 UTF-16 code units raise `ValueError`. An empty password means no encryption.
* An encryption failure raises and leaves no file. A pre-existing file at the target path is now replaced only right before the final write, so a failed export no longer deletes it.
* New dependency: `msoffcrypto-tool>=6.1.0,<7.0.0`.

### Dart

* No changes in this release.

### Go

* Added the `reports` package (`github.com/layrz-software/layrz-sdk/go/v4/reports`), a port of the Python report engine built on excelize v2.11.1. It provides the report models, the header layout, JSON export, and XLSX export through `Report.Write(io.Writer, ExportOptions)` and `Report.Export(dir, ExportOptions)`. Custom pages are supported through `CustomReportPage{Builder: func(f *excelize.File, sheet string) error}`.
* **Behaviour change:** `enums.TextAlignment` values are now lowercase (`left`, `center`, `right`, `justify`) to match the Python JSON. Uppercase values still decode.
* The XLSX export follows the same sheet-naming rule as Python (numeric suffixes, case-insensitive, 31-character limit) and the same password rules: an empty password means no encryption, a password over 255 UTF-16 code units returns `ErrPasswordTooLong`, and no file is left behind on failure.
* Encryption differs from Python: Go writes ECMA-376 Standard encryption (AES-128 / SHA-1, built into excelize), while Python writes Agile encryption (AES-256 / SHA-512, `msoffcrypto-tool`). Each opens the other's files. Files from both languages open with the password in LibreOffice, and Go output is also read by an independent Python reader (openpyxl) in the parity check; Microsoft Excel itself was not tested.
* Parity evidence: fixtures under `go/reports/testdata/parity/` are generated by the Python exporter, the Go tests compare the JSON export and the XLSX content of 20 cases against them, and `generate_fixtures.py --check-xlsx-dir` re-reads Go-written workbooks with the same openpyxl-based dumper.
* Strings starting with `=` are written as formulas and URL-like strings as hyperlinks, kept for parity with the Python engine. Untrusted cell content can therefore inject formulas.
* Remaining deviations from Python:
  * Non-finite numbers are rejected with an error.
  * Strings with non-ASCII decimal digits are not parsed as numbers by the `INT` and `FLOAT` cell types (Python's `int()` and `float()` accept them); the cell falls back to its raw content.
  * Slices and maps in text cells print in Go `%v` form.
  * Dynamic-array formulas are written as plain array formulas, with a warning.
  * Column widths are clamped at 255, with a warning.
  * Sheet names and the `repr` escaping of error messages use the Unicode tables of the Go toolchain (Unicode 17 at the time of writing) while Python uses its own (Unicode 16); the two differ only for characters assigned in the newer version.
  * A datetime in a text cell always shows a UTC offset, because Go times always carry a zone.
  * Two sheet names that the shared rule treats as distinct but excelize folds together (for example names differing only by `ς` and `σ`) return `ErrSheetNameCollision` instead of producing two sheets.
  * Warnings are returned in `Result.Warnings` with 1-based sheet coordinates instead of being logged.
  * Colours must be exactly `#RRGGBB`; other forms return an error, including `#RRGGBBAA`, which Python accepts, and the empty string where no default applies. Header and cell colours and datetime formats cannot be an explicit empty string, which means "use the default".
  * A formula consisting of `=` alone becomes an empty cell.
  * Formulas are stored without a cached result where xlsxwriter stores a cached `0`; both engines set full recalculation on load, so an application that recalculates on open shows the same values for both, an application that computes formulas lacking a cached value (LibreOffice was observed doing so) shows the value it computes for the Go file and the stale 0 for the Python one, and a reader that returns stored values only (such as openpyxl with `data_only=True`) gets nothing for the Go file and 0 for the Python one.
  * A date in a header, like any `time.Time` written as a cell value, must have a zero UTC offset (Go cannot tell naive from aware datetimes); other offsets return an error.
  * JSON decoding does not coerce types like pydantic: `"2"`, `2.0` and `true` for an integer field, and `"true"` or `1` for a boolean one, are rejected with an error wrapping `ErrInvalidJSON`. Integer fields are limited to the range of `int`.
  * Date formats support a fixed set of strftime directives (`%Y %y %C %G %g %m %d %e %k %H %I %l %M %S %f %j %U %W %V %u %w %a %A %b %B %h %p %P %z %Z %T %R %r %F %D %c %x %X %n %t %%`) and the `-`, `_`, `0` and `^` flags (not on `%f %z %Z`, on the composite directives or on `%n %t %%`). `%s`, `%+`, the `E` and `O` modifiers, the `#` flag, field widths, flags on composite directives, unknown letters and a trailing lone `%` return an error, where Python on glibc may render them. `%c`, `%x` and `%X` use the C locale, and month and weekday names are always English.
  * Error messages keep Python's wording for layout errors, but Go returns the bare message instead of pydantic's validation-error wrapper, and a `colspan` or `rowspan` below 1 reports Go's own text (for example `colspan must be at least 1, got 0`) instead of pydantic's generic one. Header content that is a time or a composite value is written like `str()` and `%v`, not like Python's `repr`, and malformed-JSON errors use the wording of `encoding/json`.
  * Some stylesheet details differ in form, not in content: cell borders have an explicit black colour where xlsxwriter writes the automatic one, fills omit the background index, fonts omit the theme scheme, and the default table style name and the sheet-protection permission attributes differ.
  * On a page with no compact rows, Python writes `collapsed="1"` on every data row and Go does not; without an outline the attribute has no effect.
  * Custom pages size columns by the rule of xlsxwriter's autofit, so strings and booleans get the same widths as Python and a merged range counts toward its first column only; a number is measured by the text excelize stores (at most 15 significant digits, never exponent form) where Python measures `len(str(number))`, so the width can differ in either direction (`1.0` is one character shorter, `0.1+0.2` sixteen shorter, `1e16` twelve longer, while integers and ordinary short decimals match), a date is recognised only when it has a built-in date format, no extra width is added for an autofilter arrow, a width set by the builder is overwritten where Python keeps the larger of the two, and the cap is 255 where xlsxwriter writes up to 255.7.
  * Finite integers outside the 64-bit range are not converted and fall back to the raw content.
  * Not ported: PDF export, deprecated members, and streaming for very large files.
* Compact rows are written as a collapsed row group like the Python engine: the same `outlineLevelRow` and `collapsed` attributes are added by a post-write patch of the sheet XML, because excelize has no setter for them. Verified by a LibreOffice round trip; Excel itself was not tested on the build machine.

## 4.33.0

### Python

* No changes in this release.

### Dart

* Added `suspendedAt`, `lastSuspendedAt` and `lastReactivatedAt` to `Asset` and `Device`, next to the existing `isSuspended`. `lastSuspendedAt` is kept after the entity is reactivated, while `suspendedAt` is cleared.
* `Asset.fetchAll`, `Asset.fetch`, `Device.fetchAll`, `Device.fragment` and `Device.reducedFragment` now request `isSuspended` and the three dates. Until now `isSuspended` was in the model but no query selected it, so it always decoded to `null`.
* Added `Asset.editSuspension`, a wrapper of the `editSuspension` mutation. It suspends or reactivates an asset, a device, or both. Each id travels with its flag, and the API takes one asset and one device per call.
* Corrected the doc of `Device.isSuspended`, which said "asset".

### Go

* No changes in this release.

## 4.32.2

### Python

* No changes in this release.

### Dart

* Added `atsCaclWizard` (`ATS_CACL_WIZARD`) to `ReferenceCategory`, gating access to the CACL wizard.

### Go

* No changes in this release.

## 4.32.1

The GitHub organization moved from `goldenm-software` to `layrz-software`. Previous tags declare the old Go module path, so this release republishes every package under the new one.

### Python

* Repository, changelog and README links point to `github.com/layrz-software/layrz-sdk`.
* Dependencies upgraded to the latest compatible versions (`uv lock --upgrade`).

### Dart

* Homepage, repository and README links point to `github.com/layrz-software/layrz-sdk`.
* Dependencies upgraded to the latest compatible versions (`flutter pub upgrade`); no constraint changes.

### Go

* **BREAKING**: the module path moved to `github.com/layrz-software/layrz-sdk/go/v4`. Consumers must update their `go.mod` and every import from `github.com/goldenm-software/layrz-sdk/go/v4/...` to `github.com/layrz-software/layrz-sdk/go/v4/...`.
* Dependencies checked and tidied; `github.com/google/uuid` is already at the latest version.

## 4.32.0

### Python

* No changes in this release.

### Dart

* `app`: new `RegisteredAppVariant`. `RegisteredApp.fetch` and `RegisteredApp.fillAuthorizations` accept `variant` (default `standard`); `mappit` queries `mappitRegisteredApps`, because on the public API `registeredApps` resolves to the Layrz apps and does not return the Mappit apps. Both return `null` instead of throwing when the result is empty.

### Go

* No changes in this release.

## 4.31.1

### Python

* No changes in this release.

### Dart

* No changes in this release.

### Go

* The Go module was not published as `v4.31.0`, so `4.31.1` ships the `4.31.0` changes for Go, including the **BREAKING** replacement of `OperationPayload.PushServiceAccount` (`json.RawMessage`) by `OperationPayload.PushSecrets` (`*string`, wire key `pushSecrets`). Consumers must decrypt it before use.

## 4.31.0

### Python

* **BREAKING**: `OperationPayload.push_service_account` (`pushServiceAccount`, the decrypted Firebase service-account dict) is replaced by `OperationPayload.push_secrets` (`pushSecrets`), the encrypted service-account secrets as a string. Consumers must decrypt it before use.

### Dart

* `report_template`: new API callers. `ReportTemplate.fragment` (linked asset and outbound service IDs, structure with columns and script, and ID based access), `ReportTemplate.fetchAll` (lightweight selection: `id`, `name` and the `title` of each page of the `structure`, enough to list templates and count their pages), `ReportTemplate.fetch` (full fragment by id) and `ReportTemplate.deleteMultiple` (declares `$ids: [ID]!`, as the backend does). `ReportTemplateInput.save` runs `addReportTemplate` or `editReportTemplate` and removes every nested `null` from the payload.
* `reports`: new API callers for the report schedulers. `ReportScheduler.fragment`, `ReportScheduler.fetchAll`, `ReportScheduler.fetch`, `ReportScheduler.deleteMultiple` (declares `$ids: [ID]`, optional as in the backend), `ReportScheduler.toggle` (declares `$ids: [ID]` and selects only `status` and `errors`, because the backend declares `result` but does not resolve it properly) and `ReportSchedulerInput.save` (`addReportScheduler` or `editReportScheduler`). The fragment does not select `access` (the backend does not filter schedulers by access) nor `ownerId`.
* `reports`: `ReportScheduler.ownerId` is now `@Deprecated`. The backend entity has no such field, so it is always `null`, and selecting it in a query fails the whole request. The field and its type are kept, so nothing breaks.
* `reports`: the default of `ReportSchedulerInput.relativeTime` changes from `RelativeChoices.unknown` to `RelativeChoices.yesterday` (the backend default). `ReportSchedulerInput.save` never sends `RelativeChoices.unknown` (the backend enum rejects it): it sends `YESTERDAY` instead. Code that relied on the old default now gets `yesterday`.
* `report_template`: tolerant decoding. `ReportTemplatePage.title` (`@Default('')`), `ReportTemplatePage.source` (`@Default(ReportSource.messages)`), `ReportTemplateCol.visible` (`@Default(true)`), `ReportTemplateCol.isCustom` (`@Default(false)`), `ReportTemplate.name`, `ReportHeader.content`, `ReportPage.name` and `ReportPreview.name` (`@Default('')`) are no longer `required`, since the backend allows `null` for them and a single incomplete template made the whole `fetchAll` fail. Their types do not change and callers passing them keep working.
* `report_job`: new `ReportJobInput` (mutable, with `functionsIds` and `utcOffset`) and `ReportJob.runInput` to start a job with it. New `ReportJob.pollWithPreview`, which also selects the report `preview` and returns it as `ReportPreview?`. `ReportJob.run` and `ReportJob.poll` keep their signatures.
* `scripting`: new `ReportSource.toPythonSource` extension (`broadcast` maps to `broadcasts` and `lastMessages` to `messages`) to lint the script of a report page with `Scripting.lintPython`.

### Go

* **BREAKING**: `OperationPayload.PushServiceAccount` (`json.RawMessage`, the decrypted Firebase service-account JSON) is replaced by `OperationPayload.PushSecrets` (`*string`, wire key `pushSecrets`), the encrypted service-account secrets as a string. Consumers must decrypt it before use.

## 4.30.0

### Python

* No changes in this release.

### Dart

* `ats`: **requires the ATS federation backend** (layrz-api `refactor/ats/federation-phase1`, #2088). The ATS callers now send the `ats`/`Ats`-prefixed twins, which work on both `/ats/graphql` and `/graphql`: `atsMonitors`, `addAtsMonitor`/`editAtsMonitor` (`AtsMonitorInput`), `deleteAtsMonitors`, `atsRecalculations`, `atsExitExecutions`, `atsGetCommandResult`, `atsAuthenticationCards`, `assignAtsCardsToUser` (`AtsAuthenticationCardMultipleInput`), `assignAtsCardsByRangeToUser` (`AtsAuthenticationCardRangeInput`), `unassignAtsAuthenticationCards`, `unsuspendAtsAuthenticationCards` and `uploadAtsCardsFromFileV2`. Backends without these operations fail validation.
* `asset`: the `ats` variant sends `addAtsAsset`, `editAtsAsset`, `deleteAtsAssets`, `cloneAtsAsset`, `recalculateAtsEntities`, `downloadAtsAssetsFormat`, `uploadAtsAssetsFromFile` and `uploadAtsExitsFile`, and selects `atsAuthenticationCard` (aliased as `authenticationCard`, so `AtsAsset` decoding is unchanged).
* `users`: the `ats` and `atsAdmin` variants send `addAtsUser`, `editAtsUser` and `deleteAtsUsers` and read the `User` type, which is what the backend returns (`AtsUser` never existed, so these variants always failed). `User.fetchAllForAppUsers` takes an optional `variant` (default `standard`) and queries `atsUsers` for the ATS variants.
* `asset`: `AssetInput.save` logs the API `errors` along with the status when the request fails.

### Go

* No changes in this release.

## 4.29.0

### Python

* No changes in this release.

### Dart

* `care_protocols`: new API callers. `CareProtocol.fragment` (tasks, pages with blocks, associated triggers, counters and ID based access), `CareProtocol.fetchAll` (lightweight selection: `id`, `name`, `mode`, `numOfTasks`, `numOfPages`, `numOfBlocks`), `CareProtocol.fetch` (full fragment by id) and `CareProtocol.deleteMultiple` (declares `$ids: [ID]!`, as the backend does). `CareProtocolInput.save` runs `addCareProtocol` or `editCareProtocol` and removes every nested `null` from the payload, since the backend fails when a block `configuration` arrives as an explicit `null`.
* `concierge`: **breaking change** in `ConciergeFormBlockConfiguration`. The `isInt` field is renamed to `asInt`, which is the name the backend exposes (`isInt` never existed there, so it was always `null`). Code reading `configuration.isInt` must read `configuration.asInt`; the JSON key changes from `isInt` to `asInt` too.
* `concierge`: `ConciergeFormBlockConfiguration.allowEmpty` is now `@Default(false)`, so a `null` or missing value sent by the backend no longer fails the decoding.

### Go

* No changes in this release.

## 4.28.0

### Python

* No changes in this release.

### Dart

* `ats`: `AtsFuelSubType.fromStock` maps a stock family label (`S10`, `S500`, also with a `DIESEL` prefix such as `DIESELS10`) to a representative subtype, and `toStock` returns the family label of a subtype (null when it has none). Unrecognized labels return `AtsFuelSubType.unknown`.
* `ats`: `AtsFuelSubTypeStockConverter` reads and writes those stock labels in JSON models.

### Go

* No changes in this release.

## 4.27.3

### Python

* No changes in this release.

### Dart

* `poi`: `Poi.deleteMultiple` declares its `ids` variable as `[ID!]!`, as the backend expects. With `[ID]!` the API rejected the mutation (`Variable "$ids" of type "[ID]!" used in position expecting type "[ID!]!"`) and no point of interest could be deleted.

### Go

* No changes in this release.

## 4.27.2

### Python

* No changes in this release.

### Dart

* `app`: `RegisteredApp.fetchAll` takes `isGoldenm` (default `false`). When `true` it queries `internalRegisteredApps` instead of the deprecated `registeredApps`; `instances.status` is not selected in that mode.
* `app`: `InternalRegisteredApp.owner` and `RegisteredApp.owner` decode leniently. An owner the API returns with only its `id` is kept with an empty `name` instead of failing, so `AvailableApp.fetchAll(isGoldenm: true)` no longer returns an empty list.

### Go

* No changes in this release.

## 4.27.1

### Python

* No changes in this release.

### Dart

* `app`: `RegisteredApp` now decodes `importedAssets`, `importedDevices` and `keychain` leniently. Entries the API returns with a null `name` (or a null device `ident`) are kept with an empty string instead of failing, so `fillAuthorizations` no longer returns `null` and saving an app does not drop those authorizations.

### Go

* No changes in this release.

## 4.27.0

### Python

* No changes in this release.

### Dart

* `device`: `DeviceVariant.mappit` now queries `mappitDevices` in `Device.fetchAll` and `Device.fetch`. On the public `/graphql` endpoint `devices` resolves to the standard schema and returns nothing for Mappit; `/mappit/graphql` does not expose `mappitDevices`.
* `sensors`: new `SensorVariant` (`standard`, `mappit`). `Sensor.fetchAll`, `Sensor.fetch`, `Sensor.deleteMultiple` and `SensorInput.save` take `variant`; `mappit` uses `mappitGlobalSensors`, `deleteMappitGlobalSensors`, `addMappitGlobalSensor` and `editMappitGlobalSensor`. Nested sensors keep `addSensor`, `editSensor` and `deleteSensors`.

## 4.26.2

### Python

* No changes in this release.

### Dart

* `token`: `Token.fetchAll`, `Token.create` and `Token.expire` now type `onResponse` as `void Function(ApiStatus status)?` and pass the `ApiStatus` directly, instead of `void Function(String statusCode)?` with the status JSON string. Breaking for callers passing a `String`-typed callback; use `ApiStatus` instead.
* `ats`: drop the `material.dart` import; colors are now explicit `Color` values with identical ARGB.
* `outbound`: `OutboundService.structureMaxDepth` lowered from `5` to `2` to match the backend `STRUCTURE_MAX_DEPTH`.

### Go

* No changes in this release.

## 4.26.1

### Python

* No changes in this release.

### Dart

* `checkpoint`: `Waypoint.toInputJson` (used by `CheckpointInput.save` in `editCheckpoint` and `addCheckpoint`) now sends `id: null` for waypoints without an id, instead of an empty string, which the edit backend cannot convert to a number.

### Go

* No changes in this release.

## 4.26.0

### Python

* `Device` adds the optional `model` field (`str | None`, default `None`): the hardware model name of the device (e.g. `MST01`).

### Dart

* No changes in this release.

### Go

* `Device` adds the optional `Model` field (`*string`, JSON `model`, omitted when nil): the hardware model name of the device (e.g. `MST01`).

## 4.25.0

### Python

* No changes in this release.

### Dart

* `presets`: `Preset` adds `fragment`, `detailFragment`, `Preset.fetchAll`, `Preset.fetch` and `Preset.deleteMultiple`. Added `PresetInput` with `save` (creates or edits a preset).
* `vision_profile`: `VisionProfile` adds `fullFragment`, `VisionProfile.fetch` and `VisionProfile.deleteMultiple`. Added `VisionProfileInput` with `save`.
* `exchange`: `ExchangeService` adds `fragment`, `ExchangeService.fetchAll`, `ExchangeService.fetch`, `ExchangeService.deleteMultiple` and `ExchangeService.toggle`. Added `ExchangeServiceInput` with `save`.
* `checkpoint`: `Checkpoint` adds `fragment`, `Checkpoint.fetchAll`, `Checkpoint.fetch` and `Checkpoint.deleteMultiple`; `Waypoint` and `LinkedAssetToCheckpointId` add their own `fragment`. `CheckpointInput` adds `save`, `toRequestJson` and the new `waypoints` field. `CheckpointInput.waypointsJson` is now `@Deprecated` (use `waypoints`); when `waypoints` is empty it is still used as a fallback.
* `locator` (new module): added `Locator`, `LocatorInput`, `LocatorBoundary`, `LocatorBoundaryPoint`, `LocatorBoundaryInput`, `LocatorBoundaryPointInput` and `LocatorMqttConfig`. `Locator` provides `lightFragment`, `fragment`, `Locator.fetchAll`, `Locator.fetch`, `expire` and `Locator.expireMultiple`; `LocatorInput` provides `save` and `simulateLink`. `Locator.createdAt` and `Locator.updatedAt` are nullable, and so are `LocatorMqttConfig.host`, `port` and `topic`.
* `poi` (new module): added `Poi` and `PoiInput`. `Poi` provides `fragment`, `Poi.fetchAll`, `Poi.fetch` and `Poi.deleteMultiple`; `PoiInput` provides `save`.
* `Poi` and `Locator` are now provided by `layrz_sdk` instead of only by `layrz_models`.

### Go

* No changes in this release.

## 4.24.0

### Python

* No changes in this release.

### Dart

* `Asset` adds the audit fields `createdAt`, `createdBy`, `updatedAt` and `updatedBy`. `createdAt` and `updatedAt` are nullable `DateTime`s and `createdBy` and `updatedBy` are nullable `User`s with only `id` and `name` selected.
* Added `LooseTimestampOrNullConverter`, a `TimestampOrNullConverter` that also accepts the timestamp as a numeric string. The API returns the `Unix` scalar of the asset audit dates as text (for example `"1631723578.06322"`), which `TimestampOrNullConverter` rejects with a cast error.
* The ATS and standard asset selections (`Asset.fetchAll`, `Asset.fetch`, clone and `AssetInput.save`) now request the audit fields. The Mappit selection does not, since its asset type does not expose them.

### Go

* No changes in this release.

## 4.23.0

### Python

* No changes in this release.

### Dart

* `AtsEntry` adds `createdAt` and `parentAsset` (the base of the entry tank), both selected by `AtsEntry.fields`.
* `AtsExit` adds `createdAt`, `parentAsset`, `connectionType`, `fromApp`, `generatedById` and `generatedBy` (the user who started the exit from an app), all selected by `AtsExit.fields`.
* Added `AtsExitConnectionType` (`wifi`, `bluetooth`, `local`, `undefined`); unknown values parse as `undefined`.

### Go

* No changes in this release.

## 4.22.0

### Python

* No changes in this release.

### Dart

* Added `MappitRecalculate.fetchAll` (`mappitRecalculates`, optional `limit`/`offset`, `fields` selection with the asset and requester plus `extraFields`) and `MappitRecalculate.request` (`requestMappitRecalc`, returns `StandardResponse<void>` with the field errors).
* Added Mappit assignment callers, each returning `bool`: `Asset.assignToMappitUser` (`mappitAssignAssetsToUser`), `Tag.assignToMappitUser` (`assignMappitTagsToUser`), `Geofence.assignToMappitUser` (`assignMappitGeofencesToUser`), `MappitRoute.assignToUser` (`assignMappitRoutesToUser`) and `MappitRoute.assignToSeller` (`assignMappitRouteToSeller`; a `null` route unassigns it).
* `Asset.fetchSensorsLastUpdate` accepts `variant`; `AssetVariant.mappit` uses `mappitSensorsLastUpdate`. The default keeps `sensorsLastUpdate`.
* Added `DeviceCommand.fetchAllMappit` (`mappitDeviceCommands`, filtered by `protocolsIds`/`modelsIds`, optional `includeGlobals`).
* Added `RegisteredApp.fetchAllMappit` (`mappitRegisteredApps`, optional `appIdentifier`), selecting the legal and design information and the instances with their builds.
* Added `Timezone.fetchAll` (`timezones`, token optional).
* `Geofence` reduced fragment selects `ownerId` and `owner` for `GeofenceVariant.mappit`.
* `User.fetchAll` selects `references` (`id`, `name`, `category`) for the Mappit variants.
* Fixed `GeofenceVariant.mappit` delete mutation name: `deleteMappitGeofences`.

## 4.21.0

### Python

* No changes in this release.

### Dart

* Added Mappit route API callers (Mappit API only): `MappitRoute.fetchAll` (`mappitRoutes`, lightweight `fragment` with `geofencesIds`, `ownerId` and `currentSeller`, plus `extraFields`), `MappitRoute.fetch` (geofences with custom fields, secondary sellers and the assignments history), `MappitRoute.deleteMany` (`deleteMappitRoutes`), `MappitRoute.export` (`exportMappitRoute`) and `MappitRoute.importFromWialon` (`importMappitGeofencesGroupsFromWialon`). Added `MappitRouteInput` (`save` through `addMappitRoute`/`editMappitRoute`, `fromRoute`).
* Added `ExternalGeofenceGroup` with `fetchAll` (`externalGeofencesGroups`) and `Geofence.saveMappitCustomFields` (`editMappitGeofenceCustomFields`, Mappit API only).
* Added `MappitFreeDay` with `fetchAll` (`mappitFreeDays`, `seePast`, `extraFields`), `fetch`, `deleteMany` (`deleteMappitFreeDays`) and `assignToSellers` (`assignMappitFreeDaysToSellers`), and `MappitFreeDayInput` (`save` through `addMappitFreeDay`/`editMappitFreeDay`, `fromFreeDay`).
* Ported the remaining Mappit models from `layrz_models` (same names, fields and JSON shape): `MappitProfile`, `MappitProfileGeofence`, `MappitHomeConfig`, `MappitDurationRange`, `MappitIntRange`, `MappitDoubleRange`, `PolygonDetails`, `ContainedRouteCategory`, `MappitRecalculate`, `MappitRecalculateStatus`, `MappitReportInput` and `MappitReportMultiInput`. Material colors are replaced by their `Color` values. Requires `layrz_models` 3.47.0, which removes its copies.
* Added `Geofence.exportMappit` (`exportMappitGeofences`, Mappit and public APIs): exports every visible Mappit geofence to an Excel file and returns its URL.
* Fixed `Geofence.export` and `Geofence.exportMany`: the `format` variable is now declared as `GeofenceExportFormat!` instead of `String!`, which the API rejected.
* Fixed `LayrzConnector.query` and `LayrzConnector.mutate` throwing when the API sends `errors` as a list: the status now reaches the caller (and its `onResponse`), and `errors` is empty unless it is a field map.

## 4.20.0

### Python

* No changes in this release.

### Dart

* Added asset API callers: `Asset.fetchAll` (listing selection per variant plus `extraFields`), `Asset.fetch` (full record, optional `withStorageTerminalRelations` for ATS), `AssetInput.save` (add/edit), `Asset.deleteMany`, `Asset.clone` and `Asset.updateWidgets` (`updateAssetWidgets`). Added the `AssetVariant` enum (`standard`, `ats`, `mappit`, `tenvioWarehouses`; Tenvio uses the standard operations) and `AssetInput.toVariantJson`, which drops the ATS and Mappit keys the other input types reject; `geofencesIds` is ATS-only, so other variants never send it and the backend keeps the asset's geofence links.
* Added asset operations: `Asset.fetchParameters` (`assetParameters`), `Asset.fetchSensorsLastUpdate` (`sensorsLastUpdate`), `Asset.fetchSensorImages` (`driveImagesFromSensors`, new `AssetSensorImage` model), `Asset.setSensorValue` (`setAssetSensorValue`), `Asset.convertSensorToGlobal` (`convertSensorToGlobalSensor`), `Asset.linkGlobalSensor` (`linkAssetToGlobalSensor`) and `Asset.loginAsSeller` (Mappit). ATS API only: `Asset.recalculateEntities`, `Asset.downloadAtsUploadFormat` (`downloadAssetsFormat`), `Asset.uploadAtsFromFile` (`uploadAssetsFromFile`) and `Asset.uploadAtsExitsFromFile` (`uploadExitsFile`), with `Asset.parseUploadResponse`.
* Added manual trigger callers to the `triggers` module: `Trigger.fetchManualFromAsset` (`findManualTriggersFromAsset`, lightweight fields plus `manualActionFields`), `Trigger.fetchManualAssets` (`findAssetsFromManualTrigger`, assets `id name`) and `Trigger.registerManualActivation` (`registerManualTriggerActivation`, answers as `Json`, returns `StandardResponse<void>` with the field errors).
* Added ATS monitor callers: `AtsMonitor.fetchAll` (`monitors`, optional `appId`/`id`), `AtsMonitor.deleteMany` (`deleteMonitors`) and `AtsMonitorInput.save` (`addMonitor`/`editMonitor`), plus the monitor card list callers `AtsPurchaseOrder.fetchAll` (`purchaseOrders`), `AtsEntry.fetchAll` (`entries`), `AtsExit.fetchAll` (`exits`), `AtsExecuteExitHistory.fetchAll` (`exitExecutions`, `fromAssetIds`) and `AtsRecalculation.fetchAll` (`recalculations`, `assetsIds`), each filtered by assets and dates with a `fields` selection plus `extraFields`. Added the `AtsRecalculation` model.

## 4.19.0

### Python

* No changes in this release.

### Dart

* Added trigger API callers to the `triggers` module: `Trigger.fetchAll` (lightweight `id name code kind isPaused` plus `extraFields`), `Trigger.fetch` (full record with `access`), `TriggerInput.save`, `Trigger.deleteMany`, `Trigger.toggle` (`toggleTriggerState`) and `TriggerActivation.fetchLast10` (`last10TriggerActivations`). Added `Trigger.fragment` and the `TriggerVariant` enum (`standard`, `mappit`).
* Added inbound service API callers: `InboundService.fetchAll` (lightweight `fragment` plus `extraFields`), `fetch` (`detailedFragment`), `toggle`, `generateManual` and `deleteMany`; `InboundServiceInput.save` (add/edit) and `InboundServiceInput.fromInboundService`. `InboundServiceInput.fromJson` deep-copies `credentials`.
* `InboundStructure` defaults `hasPosition`/`hasPayload` to `false` and `payload` to `[]`, so a `null` or missing value from the backend decodes.
* Added outbound service API callers: `OutboundService.fetchAll`, `fetch`, `deleteMany`, `toggle`, `importIntoApp` and `generateManual`, plus `OutboundService.fragment` and `structureMaxDepth`. Added `OutboundServiceInput` (`save`, `fromService`, `copy`), `OutboundStructureInput` (`fromStructure`) and the `AtsStreamExitStructureType` enum.
* Added the `report_job` module: `ReportJob.run`, `ReportJob.poll` and `ReportJobPollResult`.
* Added ATS authentication card operations: `AtsAuthenticationCard.fetchAll`, `fetch`, `assignToUser`, `assignByRangeToUser`, `unassignMany`, `unsuspendMany` and `uploadFromFile` (with `parseUploadResponse`, `uploadErrorRows` and `uploadRowErrorsKey`), and `AtsHistoryAuthenticationCard.fetchCommandResult`. Added `AtsAssignCardsResult` and `AtsCommandResult`.
* Added NS Tecnologia licenses: `AtsNsLicense` (`fetchAll`, `fetch`, `deleteMany`), `AtsNsLicenseInput.save`, `AtsNsAddress`/`AtsNsAddressInput`, the `AtsNsStatus`/`AtsNsProjectId`/`AtsIcmsType` enums and the `AtsNsCountryState`/`AtsNsCity` catalogs with `fetchAll`.
* Added `RegisteredAppInput`, `AppWithoutCustomizationInput` and `AppInstanceInput` with `save` (`editApp`/`registerAppWithCustomization`, `registerAppWithoutCustomization`, `requestInstance`), returning field errors. Added `AppLegalInput.fromLegal`, `AppDesignInput.fromDesign`, `kAppDefaultColor` and `kAppDefaultFontName`.
* Added `OperationInput.saveWithResponse`, which returns `StandardResponse<Operation>` with the field errors of a rejected save, and `OperationInput.fromOperation`, which keeps the external account that `Operation` serializes as `accountId`. `OperationInput.save` is deprecated in favor of `saveWithResponse`.
* `RegisteredApp.fetchAll` now selects `isCustomized`, `technology` and `legalInformation`, and accepts `extraFields`.
* The remaining ATS models moved from `layrz_models`: authentication identifiers, bookings, events, feedback messages, exits, entries, manifest and CACL inputs, monitors, SIL trailers and unloading orders, stock closings, and their enums and converters. Names, fields and JSON shape are unchanged.
* Added `AtsNsStatusOrNullConverter`.
* Added `AtsStreamExitStructureType.isCustom`; `AtsStreamExitStructureType.fromJson` falls back to `constant` for unknown values.
* Added `OutboundServiceInput.token`, serialized only when set.
* Added `ExternalResource` (`fetchAll`), `ExternalGeofence` (`fetchAll`, `import` returning `StandardResponse<void>` with the field errors) and `ReverseGeocode.fetchAddresses` to the `geofences` module, moved from `layrz_models`.

## 4.18.0

### Python

* No changes in this release.

### Dart

* Fixed `LayrzChart.delete`, which called a non-existent `deleteChart` mutation. It now calls `deleteCharts` with the chart ID, like `LayrzChart.deleteMultiple`. The public signature is unchanged.
* Added `ChartDataSource.coreProcesses` (`CORE_PROCESSES`), including its `pythonSource` mapping. `ChartDataSource.lastMessages` is kept for compatibility.

### Go

* No changes in this release.

## 4.17.0

### Python

* No changes in this release.

### Dart

* Added sensor API callers to the `sensors` module: `Sensor.fetchAll`, `Sensor.fetch` and `Sensor.deleteMultiple` for global sensors (or nested ones with `isGlobal: false`), and `SensorInput.save` to create or update global or nested sensors. Added `Sensor.fragment`.
* Added `SensorSubType.v8`.
* Added the `scripting` module with the `Scripting` callers `lintLcl`, `lintPython`, `runLcl` and `runPython`, the `LintError` model and the `PythonScope` and `PythonSource` enums.

### Go

* No changes in this release.

## 4.16.0

### Python

* No changes in this release.

### Dart

* Added tag operations to the `tag` module: `TagVariant` (standard, Mappit), `Tag.fetch` (detail with resolved associations), `Tag.deleteMany` and `TagInput` with `save` and `TagInput.fromTag`. `Tag.fetchAll` keeps its lightweight selection, accepts a `variant` and `extraFields`.
* Added `emailTemplatesIds` and `authenticationCardsIds` to `Tag`.

### Go

* No changes in this release.

## 4.15.0

### Python

* No changes in this release.

### Dart

* Added the ATS models that `layrz_models` used to provide to the `ats` module, with the same shape and JSON contracts: entries, exits (`AtsExecuteExitInput`), operations, loading orders, purchase orders, receptions (with their products, company and loading-parameter forms), manifests, CACL entities, command execution history, transport information, SIL unloading order input, and their enums and JSON converters.
* Added the `guide` module with the `Guide` video guide model.

### Go

* No changes in this release.

## 4.14.0

### Python

* No changes in this release.

### Dart

* Added `ExternalAccount.ownerId` and `ExternalAccount.sourceName`, both selected by `ExternalAccount.gqlFragment`.
* `ExternalAccount.gqlFragment` now selects the source `requiredFields` through `CredentialField.fragment` (including `seq` and `extensions`) and uses `Access.idFragment`.
* Added `ExternalSource.fragment` and `ExternalSource.fetchAll` to the `external` module.
* Added `WialonAccount` with `fragment` and `fetchAll`.
* Added `WialonAccountsInput` with `import`, to import Wialon accounts into Layrz.

### Go

* No changes in this release.

## 4.13.0

### Python

* No changes in this release.

### Dart

* **Breaking:** `FtpAccount.port` is now `String?`, matching the `FTPCredential` schema (it was an `int?`, which made the decode of any function with FTP credentials fail against the live API).
* Added `LayrzFunction.ownerId` and `LayrzFunction.isEnabled`, both selected by `LayrzFunction.fragment`.
* **Breaking:** `LayrzFunctionInput.maximumTime` and `LayrzFunctionInput.minutesDelta` are now nullable `double?` without a default (they only apply to specific algorithms).
* Added `LayrzFunctionInput.minimumLevel` (`ats.fuel.entry` algorithm).
* Added `CredentialField.seq` and `CredentialField.extensions`, both selected by `CredentialField.fragment`.

### Go

* No changes in this release.

## 4.12.0

### Python

* No changes in this release.

### Dart

* Added `LayrzFunction.fragment`, `LayrzFunction.fetchAll`, `LayrzFunction.fetch`, `LayrzFunction.deleteMultiple` and `LayrzFunction.importIntoApp` to the `function` module.
* Added `LayrzFunctionInput` with `save` to the `function` module.

### Go

* No changes in this release.

## 4.11.0

### Python

* No changes in this release.

### Dart

* Added the `AtsReceptionInput` and `AtsReceptionProductInput` input models to the `ats` module.
* Added `AtsReceptionType` (`PA`, `TERMINAL`, `THIRD_PARTY`, `TRANSFER`, with `UNKNOWN` as read-only fallback) with its converters, and the `receptionType` field in `AtsReceptionInput`.
* Added `AtsFromApp` with `AtsFromAppOrNullConverter` to the `ats` module.

### Go

* No changes in this release.

## 4.10.1

### Python

* `RawBroadcastResult` now accepts `BADREQUEST` as an alias of `BroadcastStatus.BAD_REQUEST`.
* The invalid status error message of `RawBroadcastResult` now lists every valid `BroadcastStatus` value.

### Dart

* No changes in this release.

### Go

* No changes in this release.

## 4.10.0

### Python

* No changes in this release.

### Dart

* Added the `growth` module with the home metrics models `GrowthSummary`, `GrowthItem`, `DailyGrowthItem`, `AccountGrowth` and `TopAccount`, each with its `fragment`.
* Added GraphQL API callers: `GrowthSummary.fetch` (`homeMetrics`), `DailyGrowthItem.fetchAll` (`userGrowth`, by user and date range) and `AccountGrowth.fetchAll` (`growthPerAccount`, by date range; heavy on the server, meant to be called on demand).
* Added `MonthConverter` and `MonthOrNullConverter` for `YYYY-MM` month strings, and the `DateTime.toMonth()` extension.

### Go

* No changes in this release.

## 4.9.0

### Python

* No changes in this release.

### Dart

* Added GraphQL API callers for the i18n models: `Language.fetchAll`, `I18nKey.fetchAll` (optionally filtered by `ids`), `I18nKey.fetch`, `I18nKeyInput.save` (`saveI18nKey`), `I18nKeyInput.saveAll` (`saveI18nKeys`) and `I18nKeyHistory.fetchAll` (`requestI18nKeyHistory`).
* Added `Language.fragment`, `I18nKey.fragment` and `I18nKeyHistory.fragment`. The employee fields of `createdBy`, `updatedBy` and `performedBy` are selected inline instead of through `Employee.reducedFragment`, because the API does not resolve the nested `avatarFragment` for these queries.

### Go

* No changes in this release.

## 4.8.2

### Python

* No changes in this release.

### Dart

* No changes in this release. Version bump only, to retry the release pipeline after `v4.8.0` and `v4.8.1` failed to publish.

### Go

* No changes in this release.

## 4.8.1

### Python

* No changes in this release.

### Dart

* Added the `reports` library (`ReportScheduler`, `ReportSchedulerInput` and the `RelativeChoices` enum), covering the report-scheduling models that previously lived only in `layrz_models`, now moved into `layrz_sdk` and re-exported from `layrz_models` for backwards compatibility.
* The report preview models (`ReportPreview`, `ReportPage`, `ReportRow`, `ReportHeader`, `ReportCell` and `ReportDataType`) that moved to `layrz_sdk` in 4.7.0 are now joined by the rest of the report entities, so the report template feature set no longer needs `layrz_models` at all when used alongside `layrz_sdk`.
* `ReportTemplateSourceConverter`, `ReportTemplateAlgorithmConverter`, `ReportDataTypeConverter` and `ReportDataTypeOrNullConverter` are included for legacy payload compatibility and marked `@Deprecated` in favor of the native `json_serializable` / `@JsonEnum` converters.

### Go

* No changes in this release.

## 4.8.0

### Python

* No changes in this release.

### Dart

* `Asset` gains `assetsInStorageTerminal` and `assetsInStorageTerminalIds`, the inverse relation of `linkedStorageTerminals` / `linkedStorageTerminalsIds`, listing the assets that selected this asset as a storage terminal.

### Go

* No changes in this release.

## 4.7.1

### Python

* `Report.filename` now sanitizes the report name to ensure compatibility with all filesystems, preventing export failures from invalid characters in report names.

### Dart

* No changes in this release.

### Go

* No changes in this release.

## 4.7.0

### Python

* `ReportPage` now supports multi-row (grouped) headers through a new `header_rows` field, which takes the header rows top to bottom and uses the new `ReportHeader.colspan` / `ReportHeader.rowspan` fields to build groups. `headers` keeps its type and its meaning: when `header_rows` is set it is filled with the bottom-most header of each column, so `len(page.headers)` is still the column count and `page.headers[j]` still lines up with `row.content[j]`.
* Added `ReportPage.from_header_matrix`, which builds a grouped page from a column-major matrix of shape `(columns, levels)` — one top-to-bottom label stack per column. Neighbouring labels merge into a shared group only when every label above them merges too, so two unrelated groups that share a leaf label (`[['In', 'Total'], ['Out', 'Total']]`) stay apart.
* Added `ReportPage.resolved_header_rows`, `ReportPage.header_depth` and `ReportPage.column_count`, plus the `HeaderCell`, `layout_header_grid`, `leaf_headers` and `collapse_header_matrix` helpers, for consumers that render headers themselves (including `CustomReportPage` builders).
* An invalid header grid — overlapping headers, a hole, or a `rowspan` deeper than the header block — now raises when the `ReportPage` is constructed, instead of corrupting the workbook part-way through an export.
* The Excel export writes the whole header block, merging grouped cells, and offsets data rows below it. `freeze_header` now freezes every header row rather than exactly one. Reports with a single header row export exactly as before, and a page with no headers still leaves the first sheet row blank.
* The JSON export gains a `header_rows` key carrying each header's `colspan` / `rowspan`, emitted only for pages that use grouping. The existing `headers` key is unchanged: one entry per column, holding the bottom-most header of each.
* `ReportHeader` gains `colspan` and `rowspan`, both defaulting to `1`, so `model_dump()` output includes two new keys.

### Dart

* `ReportHeader` (report preview) gains `colspan` and `rowspan`, both defaulting to `1`, so an existing single-row header parses and renders as before.
* `ReportPage` (report preview) gains `headerRows`, the multi-row header definition, plus the `headerDepth` and `resolvedHeaderRows` getters matching the Python API. `headers` keeps its meaning of one entry per column, and a page with a single header row leaves `headerRows` empty, so existing payloads are unaffected. Note that the Python exporter emits snake_case keys (`header_rows`) while these models read camelCase; translating between the two happens outside this repository.

### Go

* No changes in this release.

## 4.6.4

### Dart

- Added `commandResultAdd` (`COMMAND_RESULT_ADD`) and `commandResultDel` (`COMMAND_RESULT_DEL`) to `AtsHistoryAuthenticationCardOperation`, fixing authentication card history rows falling back to `unknown` for those operations (bug 135).

### Go

* No changes in this release.

### Python

* No changes in this release.

## 4.6.3

### Dart

- Added `atsMergeOperations` (`ATS_MERGE_OPERATIONS`) to `ReferenceCategory`, gating the manual operation merge/revert actions.

### Go

* No changes in this release.

### Python

* No changes in this release.

## 4.6.2

### Dart

- Ported remaining BLE modules (`service`, `characteristic`, and `property`) into the SDK.

### Go

* No changes in this release.

### Python

* No changes in this release.

## 4.6.1

Version-sync release. Republishes the shared version line so pub.dev and PyPI match; no library code changes. Repairs the tag-cleanup CI job. See 4.6.0 for the functional Dart changes (which shipped to pub.dev but not PyPI under 4.6.0).

### Dart

* No changes since 4.6.0 (version bump only, to keep pub.dev in sync with the shared version line).

### Python

* No code changes; version bumped to 4.6.1 so the PyPI release matches the shared version line (the 4.6.0 PyPI publish failed on a stale version).

### Go

* No changes in this release.

## 4.6.0

### Dart

* Add `Tag.fetchAll` and `VisionProfile.fetchAll` static callers (with lightweight `fragment`s), so consumers can list tags and vision profiles.
* `GqlField` now emits a spread fragment together with inline fields in the same selection set (previously inline fields silently dropped the fragment).
* `Tag.fetchAll` now also selects the associated-element ID lists (e.g. `assetsIds`, `devicesIds`, `usersIds`, `functionsIds`, and the rest of the schema-present `*Ids` fields) for per-tag element counts.
* `Device.fetchAll` now selects the device's last-known `telemetry` (via `DeviceTelemetry.fragment`), so list/table connection indicators have data to render without a separate realtime feed.
* `InboundProtocol`'s fetch fragment now selects `models` (via `Model.reducedFragment`), so fetched protocols carry their models inline (used by protocol-to-model selectors).
* `InboundProtocol.fetchAll` now also selects `hasNativeCommands`, `hasSmsCommands`, and `hasModbus` so consumers can gate command UI on protocol capability without a full fragment fetch.

### Python

* No changes in this release.

### Go

* No changes in this release.

## 4.5.5+1

### Dart

* Move `LayrzNotification` into a new `notifications` module (pure-data model; previously in `layrz_models`).

## 4.5.5

### Python

* Fix `OrderCategories.SALE_FROM_THIRD_PARTY_DELIVERY_BY_SELLER` spelling to `SALE_FROM_THIRD_PARTY_DELIVERED_BY_SELLER`.

### Go

* Fix `OrderCategoriesSaleFromThirdPartyDeliveryBySeller` spelling to `OrderCategoriesSaleFromThirdPartyDeliveredBySeller`, keeping parity with the Python entities.

### Dart

* No changes in this release.

## 4.5.4

### Python

* Move ATS entities into an `ats/` subpackage.
* Add `TERMINAL_ENTRY`, `TERMINAL_EXIT`, `REDISPATCHED`, `MDFE_CONSOLIDATED`, and `CTE_OPERATION_MERGED` to `OrderStatus`, and `SALE_FROM_THIRD_PARTY_TANK`, `SALE_FROM_THIRD_PARTY_DELIVERY_BY_SELLER`, and `REMITTANCE_SALE` to `OrderCategories`.

### Go

* Rename ATS-related enum files with an `ats_` prefix (`ats_delivery_categories.go`, `ats_order_categories.go`, `ats_order_status.go`).
* Add `OrderStatusTerminalEntry`, `OrderStatusTerminalExit`, `OrderStatusRedispatched`, `OrderStatusMdfeConsolidated`, and `OrderStatusCteOperationMerged` to `OrderStatus`, and `OrderCategoriesSaleFromThirdPartyTank`, `OrderCategoriesSaleFromThirdPartyDeliveryBySeller`, and `OrderCategoriesRemittanceSale` to `OrderCategories`, keeping parity with the Python entities.

### Dart

* No changes in this release.

## 4.5.3+1

### Dart

* Make `EmployeeInput.customPermissions` nullable (`GenericPermissionInput?`), so building an `EmployeeInput` from an `Employee` that has no custom permissions no longer throws a null-cast error in `EmployeeInput.fromJson`.
* Include `customPermissions` in the `Employee` detail fragment, and switch `Employee.fetchAll` to the reduced fragment so the list query fetches only the minimum and `Employee.fetch` returns the full record.

## 4.5.3

### Dart

* Add API connectors to the `Employee` module: `Employee.fetchAll`/`Employee.fetch` (`goldenmEmployees`), `EmployeeInput.save` (`addGoldenmEmployee`/`editGoldenmEmployee`, input type `GoldenmEmployeeInput`), `Employee.deleteMany` (`deleteGoldenmEmployees`), and `Employee.resetPassword` (`resetGoldenmEmployeePassword`), so employees can be listed and saved through the SDK. Authentication is header-only.

## 4.5.2+2

### Dart

* Corrected issues with `Department` and `DepartmentInput` api connector

### Python

* No changes in this release.

### Go

* No changes in this release.

## 4.5.2+1

### Dart

* Fixed `AccessInput.save`/`delete`, the `Token` queries/mutations (`tokens`, `expireToken`, `createToken`), and `ChartInput.save` to stop sending `apiToken` as a GraphQL variable/argument; authentication is carried solely via the connector's `Authorization` header.

## 4.5.2

> Note: `4.5.1` was skipped. Its Dart package published to pub.dev, but the release run failed before the Python package was uploaded, so this version supersedes it across all three languages.

### Dart

* Restore the `deprecateInstance`, `migrateInstance`, and `requestInstance` static methods on `AppInstance`, which were dropped during the `layrz_models` migration; each performs its GraphQL mutation and returns `true` on `ApiStatus.ok`.
* Add an optional `second` field to `TimeOfDay` (defaults to `0`); `TimeOfDay.fromDateTime` now preserves `dateTime.second`, and the JSON serialization round-trips it.
* Select `planId` in the remaining `User` fragment variant that was still missing it.
* Restore the pre-migration `Action` surface for backwards compatibility with `layrz_models`: `Action.fetch` is an instance method again (with `withDetails`), `ActionInput.save` returns `Future<ApiResponse<Action, Map<String, dynamic>>?>`, `ActionVariant` regains its public `queryName`/`addMutationName`/`editMutationName`/`deleteMutationName` getters, and `Action.gqlFragment` is restored.
* Restore the pre-migration `MapLayer` surface: `MapLayerInput.save` returns `Future<ApiResponse<MapLayer, Map<String, dynamic>>?>` again, and `MapLayer.gqlFragment` is restored as an alias of `fragment`.
* Restore the `SensorTypeConverter`, `SensorTypeOrNullConverter`, `SensorSubTypeConverter`, and `SensorSubTypeOrNullConverter` classes, which were dropped during the `layrz_models` migration.

### Python

* No changes in this release.

### Go

* No changes in this release.

## 4.5.0+9

### Dart

* Add `MapLayerInput` with a `save` method (`addMapLayer`/`editMapLayer`) to the map module, so map layers can be created and edited through the SDK.
* Add the `BleDevice`, `BleManufacturerData`, and `BleServiceData` models to a new `ble` module (moved from `layrz_models`).
* Add `fetch`, `fetchAll`, and `save` methods to `Department`/`DepartmentInput` (`addDepartment`/`editDepartment`), so departments can be listed and saved through the SDK.
* Select `mfaEnabled`, `hasPaymentWarning`, `isLocked`, `isSuspended`, `planId`, and `billingPlan` in the full `User` fragment so `User.fetch` returns the account-state fields (previously only `fetchAll` did).

### Python

* No changes in this release.

### Go

* No changes in this release.

## 4.5.0+8

### Dart

* Make `internalIdentifier` optional on `AvailableApp.fetchAll`/`fetch` when `isGoldenm` is true (the `internalAvailableApps` query does not require it); it is now an optional filter rather than a required argument.

### Python

* No changes in this release.

### Go

* No changes in this release.

## 4.5.0+7

### Dart
* Add an `isGoldenm` flag to `AvailableApp.fetchAll`/`fetch` that queries `internalAvailableApps` (with a caller-supplied `internalIdentifier`) and populates `versions` and `implementations`.
* Add the `InternalRegisteredApp` and `InternalAppInstance` models and an `AppVersion` fragment; retype `AvailableApp.implementations` to `List<InternalRegisteredApp>`.

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.5.0+6

### Dart
* Fix the `ModelInput` create and edit mutations to pass the required `data` argument (`addModel`/`editModel` were missing `args: {'data': 'data'}`, so saving a `Model` failed with a GraphQL "argument data is required" error).

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.5.0+5

### Dart
* Fetch the nested `protocol` object in the `Model` fragment so `model.protocol` is populated on `fetchAll` (id, name, color, isEnabled, operationMode, confiotCapable, dynamicIcon).

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.5.0+4

### Dart
* Removed the `mqttTopic` and `isAsync` fields from `OutboundProtocol` and its GraphQL fragment; these fields are not exported by the API and caused "Cannot query field" errors on `OutboundProtocol.fetch`/`fetchAll`.

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.5.0+3

### Dart
* Added the `flespi` module (`FlespiProtocol`, `FlespiChannel`, `FlespiModel`) with `fetchAll`/`fromFlespi` GraphQL callers, moved from `layrz_models`.
* Added `ModelInput` and `ZigbeeParameterInput` to the `model` module, moved from `layrz_models`.
* Added `CommandDefinitionInput` and `CommandPayloadDefinitionInput` to the `commands` module, moved from `layrz_models`.
* Added `ConfigGroupingInput` and `ConfigDefinitionInput` to the `inbound` module, moved from `layrz_models`.
* Added `ConfIoTFile` and `ConfIoTNamespace` (with supporting converters) to the `inbound` module, moved from `layrz_models`.
* Added the report preview types (`ReportPreview`, `ReportPage`, `ReportRow`, `ReportHeader`, `ReportCell`, `ReportDataType`) to the `report_template` module, moved from `layrz_models`.
* All moved types were relocated so Flutter components can drop their `layrz_models` dependency.

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.5.0+2

### Dart
* Added the `VisionProtocol` write path: `VisionProtocolInput.save` (with `addVisionProtocol`/`editVisionProtocol` GraphQL callers) plus `VisionProtocol.fragment`, `VisionProtocol.fetchAll` and `VisionProtocol.fetch`.
* Added the `account_launcher` module with `GeneratorTemplateInput` and `BusTemplateInput`.

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.5.0+1

### Dart
* Added `ExchangeProtocolInput.save` for the exchange protocol module, with `addExchangeProtocol`/`editExchangeProtocol` GraphQL callers.
* Added `OutboundProtocolInput.save` for the outbound protocol module, with `addOutboundProtocol`/`editOutboundProtocol` GraphQL callers.
* Added `AlgorithmInput.save` for the function module, with `addAlgorithm`/`editAlgorithm` GraphQL callers.
* Added `SimulationCycleInput.save` for the simulation module, with `addSimulationCycle`/`editSimulationCycle` GraphQL callers.
* Added `InboundProtocolInput.save` for the inbound module, with `addInboundProtocol`/`editInboundProtocol` GraphQL callers.
* Added `AvailableApp.fetch` and `AvailableAppInput.save` GraphQL callers alongside the existing `AvailableApp.fetchAll`.
* All added callers preserve the established `onResponse` callback conventions of their module, and none of the new input types introduce a Material or Cupertino dependency.

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.5.0

### Dart
* Moved the `RegisteredApp`, `Tag`, and `CustomReport` model graphs from `layrz_models` into `layrz_sdk`, including their transitive closure: `User`, `Asset`, `Device`, `Workspace`, `Trigger`, `Action`, `Operation`, `Sensor`, `Geofence`, `Checkpoint`, `CareProtocol`, `CareTask`, `InboundService`, `OutboundService`, `MapLayer`, `Access`, `Reference`, `CustomField`, `ExternalAccount`, `ReportTemplate`, `Preset`, `LayrzFunction`, `ExchangeService`, and their supporting models, enums, inputs, and GraphQL callers.
* Added `LinkShortcut` model and `LinkShortcutInput` with GraphQL callers (`fetchAll`, `fetch`, `LinkShortcutInput.save`, `delete`) for managing link shortcuts (short redirecting URLs), moved from `layrz_models`.
* Added the `latlong2` dependency and bumped `flutter_mdi_remap` to `^1.0.1`, required by the moved models.
* All moved code preserves its existing API surface and `onResponse` callback signatures; no Material or Cupertino imports were introduced.

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.4.8+3

### Dart
* Moved the `Model` / `HwModel` / `InboundProtocol` type graph (`Model`, `HwModel`, `HwModelInput`, `InboundProtocol`, and their supporting command/config/credential-field/flespi/webhook/simulation/zigbee/firmware types) from `layrz_models` into `layrz_sdk`, all exported from `package:layrz_sdk/layrz_sdk.dart`.
* Added `HwModel.fetch` and `HwModelInput.save` API callers, alongside the existing `HwModel.fetchAll`.
* `HwModel.fragment` now fetches nested models: `HwModel.models` is `List<Model>` (the full device model type), and the fragment selects each model's reduced field set.

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.4.8+2

### Dart
* Category caller `onResponse` callbacks (`fetchAll`, `fetch`, `CategoryInput.save`) now receive an `ApiStatus` value directly instead of a JSON string.

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.4.8+1

### Dart
* Category callers (`fetchAll`, `fetch`, `CategoryInput.save`) no longer send `apiToken` as a GraphQL argument, the token is carried only via the connector's `Authorization` header.

### Python
* No changes in this release.

### Go
* No changes in this release.

## 4.4.8

### Dart
* Fixed freezed code generation to emit valid collection constructor parameters (disabled make_collections_unmodifiable), so generated code compiles under a real build.

### Python
* Added a `validated_at` field to `AtsOperation` and `AtsPurchaseOrder`.

### Go
* No changes in this release.

## 4.4.7

### Dart
* Added the `category` module: the `Category` model (`id`, `name`, `kind`, `assetKind`), the `CategoryKind` and `AssetKind` enums, and the mutable `CategoryInput` DTO, all exported from `package:layrz_sdk/layrz_sdk.dart`.
* `Category` exposes `fetchAll`/`fetch` API callers and `CategoryInput` exposes a `save` method for creating or updating categories against the Layrz GraphQL API.
* Added the RealtimeMessage model (moved from layrz_models): a plain data envelope for realtime/websocket messages, with `topic` and `payload` fields, exported from `package:layrz_sdk/layrz_sdk.dart`.

### Python
* No changes made to the Python module in this release.

### Go
* No changes made to the Go module in this release.

## 4.4.6

### Dart
* Replaced the remap icon registry with a new `flutter_mdi_remap` package, which is now a dependency of this package.

### Python
* No changes made to the Python module in this release.

### Go
* No changes made to the Go module in this release.

## 4.4.5

### Dart
* Added `iconData` as a getter to `MdiRemapIcon`.

### Python
* No changes made to the Python module in this release.

### Go
* No changes made to the Go module in this release.

## 4.4.4
### Dart
* Removed the `layrz_icons` dependency; icons are now generated directly from `flutter_material_design_icons`.
* Added `MdiRemapIcon`, exposing each icon's `name`, searchable `tags` and `data`.
* Added the `MdiRemapIconsClasses` registry and the `iconMapping` name lookup, covering 7447 Material Design Icons.
* Icon `tags` are now available for search and categorisation, which `layrz_icons` did not provide.
* **Breaking:** `LayrzIcon`, `LayrzIcons` and `LayrzIconsClasses` are replaced by `MdiRemapIcon` and `MdiRemapIconsClasses`.
* **Breaking:** `solar-*` and `fa-*` icon names no longer resolve. Unknown names now fall back to `mdi-help-circle-outline`, previously `solar-outline-question-square`.
* Apps consuming this package must build with `--no-tree-shake-icons`.

### Python
* No changes made to the Python module in this release.

### Go
* No changes made to the Go module in this release.

## 4.4.3

- Fixes on CI that prevented the rollout

## 4.4.2

### Dart

* Ported 13 modules from `layrz_models`: `a11y`, `api`, `app`, `avatar`, `converters`, `department`, `employee`, `i18n`, `mfa`, `permissions`, `time_of_day`, `token`, `utils` — all exported from `package:layrz_sdk/layrz_sdk.dart`.
* Includes key types: `LayrzConnector`, `ApiResponse`, `ApiStatus`, GraphQL builders (`Gql`, `GqlQuery`, `GqlMutation`, `GqlSubscription`, `GqlField`, `GqlFragment`, `GqlUnion`, `GqlVariable`), `UserPreferences`, `ColorblindMode`, `Employee`, `Token`, and more.
* Framework-independent `TimeOfDay` class — JSON-serializable and intentionally shadows Flutter's `TimeOfDay`.
* Full dartdoc documentation across all public declarations.
* Added comprehensive test suite: 797 tests with 99.73% line coverage; new `make test` and `make coverage` targets in `dart/Makefile`.

### Python

* No changes made to the Python module in this release.

### Go

* No changes made to the Go module in this release.

## 4.4.1

- Fixed `BroadcastStatus.BAD_REQUEST` (Go and Python) value to `BAD_REQUEST`, matching the platform's actual API response (was incorrectly `BADREQUEST`).
- Added validation to `BroadcastResult.status` (Python) that accepts the legacy `BADREQUEST` string and coerces it to `BAD_REQUEST`.
- Initial version on Dart implementation

## 4.4.0

- Added `PUSH_NOTIFICATION` value to `OperationType` for Layrz Push (Firebase) operations.
- Added `push_service_account` (`pushServiceAccount`), `push_devices` (`pushDevices`), and `push_app_id` (`pushAppId`) fields to `OperationPayload` carrying decrypted FCM credentials, bound device UUIDs, and the owning RegisteredApp ID.
- Go module now provides the shared `OperationPayload` and `OperationType` Kafka wire-contract entities used across Python and Go consumers.

## 4.3.16

- Fixed `BroadcastStatus.INTERNAL_ERROR` (Go and Python) value to `INTERNALERROR`, matching the platform's actual API response.
- Added validation to `BroadcastResult.status` and `RawBroadcastResult.status` (Python) that accepts the legacy `INTERNAL_ERROR` string and coerces it to `INTERNALERROR`.

## 4.3.15

- Added `ActionKind.ZIGBEE_CHANGE` (Python) for actions that send a command to a Zigbee device.
- Added `zigbee_device_id` and `zigbee_settings` fields to the `Action` entity (Python), carrying the bound connectivity Device ID and the `{device_id, settings: [{key, value}]}` payload for ZIGBEE_CHANGE actions.

## 4.3.14

- Added `AuthenticatedAsset` entity (Python and Go) with `pk`/`id` and `name` fields.
- Added `authenticated_users` (list of `User`) and `authenticated_assets` (list of `AuthenticatedAsset`) fields to the `Asset` entity in both Python and Go, defaulting to an empty list.

## 4.3.11

- Fixed `types.UnixTime` JSON unmarshaling to also accept ISO 8601 datetime strings (e.g. `"2026-05-06T03:24:51.099415Z"`); `MarshalJSON` always emits a float regardless of input format.

## 4.3.10

- Fixed `types.UnixTime` JSON unmarshaling to accept string-encoded timestamps (e.g. `"1746518400.123"`) in addition to bare numbers, preventing message drops in Go consumers when producers emit quoted floats.

## 4.3.9

- Fixed `DeviceMessage.Id` JSON tag: removed `omitempty` so null id serializes as `"id": null` matching Python.
- Fixed `DeviceMessage` and `AssetMessage` nil maps/slices to serialize as `{}`/`[]` instead of `null` (matching Python `default_factory=dict/list`).
- Fixed `DeviceMessageFromMap` to read `"timestamp"` key for received-at (was incorrectly reading `"received_at"`), with fallback to current time when missing.
- Added `RejectedKeys` filtering in `DeviceMessageFromMap` — keys like `ident`, `protocol.id`, `device.id`, `server.timestamp` are now excluded from payload, matching Python's `REJECTED_KEYS` constant.
- Fixed `position.*` values in `DeviceMessageFromMap` to only accept numeric types (matching Python's `isinstance(value, (float, int))` guard).
- Fixed `AssetMessageFromDeviceMessage` to derive position from `asset.OperationMode`: `DISCONNECTED` → empty, `STATIC` → static position, `ZONE` → centroid of points, default → device position.
- Fixed `AssetMessageFromDeviceMessage` to prefix all payload keys with `"{ident}."` matching Python's `f'{device_message.ident}.{key}'`.
- Replaced haversine distance formula with Vincenty inverse on WGS-84 in `AssetMessage.ComputeDistanceTraveled`, matching `geopy.distance.geodesic` output.
- Added UUIDv7 validation on `DeviceMessage.Id` and `AssetMessage.Id` via custom `UnmarshalJSON`, matching Python's `pk` field validator.

## 4.3.8

- Fixed `BroadcastPayload.asset` to be required (non-optional) to match Python parity.
- Fixed `BroadcastPayload.message_id` type from `*int64` to `types.Uuid` to match Python `UUID` field.
- Fixed `BroadcastPayload.received_at` to be required (non-optional) to match Python parity.
- Fixed `BroadcastPayload.position`, `payload`, and `sensors` fields to always serialize (no `omitempty`) to match Python `default_factory=dict` behavior.
- Fixed `types.Uuid.MarshalJSON` to return a properly quoted JSON string instead of raw unquoted text bytes.

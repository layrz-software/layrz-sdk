.PHONY: lcl-lib
lcl-lib:
	$(MAKE) -C ../go cabi OUT=$(CURDIR)/layrz_sdk/_lib/liblayrz_lcl.$(shell uname -s | sed 's/Darwin/dylib/;s/Linux/so/;s/MINGW.*/dll/;s/MSYS.*/dll/')

.PHONY: static-checks
static-checks:
	uv run ruff check

.PHONY: type-checks
type-checks:
	uv run ty check

.PHONY: tests
tests: lcl-lib
	uv run pytest ./tests/ --cov=layrz_sdk --disable-warnings

.PHONY: checks
checks: lcl-lib static-checks type-checks tests

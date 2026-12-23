# ccall development tasks.
#
#	make              # the gate: run before every commit
#	make abi          # the tests with cgo and without, on darwin, native and Rosetta, and on linux in docker
#	make align        # the linux/amd64 tests without cgo where a misaligned stack is a fault

.DEFAULT_GOAL := check

# Pinned and built with the repo's Go, since an older build cannot read its
# export data; STATICCHECK=staticcheck uses the one on PATH.
STATICCHECK ?= go run honnef.co/go/tools/cmd/staticcheck@v0.8.2

.PHONY: check fmt tidy-check vet cross staticcheck test debug race bench asmprobe abi align

## check: format, tidiness, vet, cross-OS vet, staticcheck, and the tests with cgo on and off, as a debugger builds them and under the race detector
check: fmt tidy-check vet cross staticcheck test debug race

## fmt: fail on files that are not gofmt-clean, by the go.mod toolchain's gofmt
fmt:
	@out="$$($$(go env GOROOT)/bin/gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

## tidy-check: fail if go.mod/go.sum is not tidy
tidy-check:
	go mod tidy -diff

## vet: go vet, plus the asmcgocall comparison behind its tag
vet:
	go vet ./... && go vet -tags ccall_asmprobe .

## cross: vet linux, darwin and windows on amd64 and arm64 with no cgo
cross:
	@set -e; for os in linux darwin windows; do for arch in amd64 arm64; do \
		echo "  $$os/$$arch"; GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go vet ./...; \
	done; done

## staticcheck: staticcheck on the host platform, tests included
staticcheck:
	$(STATICCHECK) ./...

## test: every test, with cgo and without
test:
	go test ./... && CGO_ENABLED=0 go test ./...

## debug: the tests without optimization, as a debugger builds them, and that every platform links so
debug:
	go test -gcflags='all=-N -l' .
	@set -e; for os in linux darwin windows; do for arch in amd64 arm64; do \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go test -c -o /dev/null -gcflags='all=-N -l' .; \
	done; done

## race: the tests under the race detector
race:
	go test -race .

## bench: the call benchmarks, ten runs each
bench:
	go test -run '^$$' -bench . -count 10 .

## asmprobe: the asmcgocall comparison, which needs the linker's linkname check off
asmprobe:
	go test -tags ccall_asmprobe -ldflags=-checklinkname=0 -run TestAsm -bench BenchmarkCall -benchtime 200x .

# The tests that call C built by the platform's compiler. They need cgo, and a
# run that quietly builds without it leaves them out by build tag and still
# passes, so abi reads each cgo run's -v output for their PASS lines.
ABI_TESTS := TestArgsMatchCompiledC TestCStackAligned TestNarrowResults

# The test that calls a variadic C function, which skips on darwin/arm64, so
# abi reads its PASS line from every other cgo run.
VARIADIC_TESTS := TestVariadicArgsMatchCompiledC

# The test that calls C from many threads, which a cgo-off run starts through
# internal/clib. It skips when it finds no C library, which still passes,
# so abi reads each cgo-off run's -v output for its PASS line too.
NOCGO_TESTS := TestCallsFromManyThreads TestCallbackFromCThreads

# abi_run runs $(2), a go test -v command, under the label $(1). It prints the
# package results and the PASS lines of the tests $(3), and fails if the
# command fails or one of those PASS lines is missing.
define abi_run
	@echo "  $(1)"; \
	out=$$($(2) 2>&1) || { printf '%s\n' "$$out"; exit 1; }; \
	printf '%s\n' "$$out" | grep -E '^(ok|FAIL) '; \
	for test in $(3); do \
		printf '%s\n' "$$out" | grep "^--- PASS: $$test (" || \
			{ echo "abi: $(1): no '--- PASS: $$test', so it skipped or did not run"; exit 1; }; \
	done
endef

# docker_test runs go test -v in golang:1.27 on linux/$(1) with CGO_ENABLED=$(2),
# keeping a module cache and a build cache volume per architecture.
docker_test = docker run --rm --platform linux/$(1) -e CGO_ENABLED=$(2) -v $(CURDIR):/src \
	-v ccall-gomod-$(1):/go/pkg/mod -v ccall-gocache-$(1):/root/.cache/go-build -w /src golang:1.27 go test -v ./...

## abi: the tests with cgo and without, on darwin/arm64, darwin/amd64 (Rosetta), linux/arm64 and linux/amd64 (docker); fails unless each cgo run ran the compiled-C tests, the variadic one outside darwin/arm64, and each cgo-off run the threads test
abi:
	$(call abi_run,darwin/arm64 cgo,go test -v ./...,$(ABI_TESTS))
	$(call abi_run,darwin/arm64 nocgo,CGO_ENABLED=0 go test -v ./...,$(NOCGO_TESTS))
	$(call abi_run,darwin/amd64 cgo,GOARCH=amd64 CGO_ENABLED=1 go test -v ./...,$(ABI_TESTS) $(VARIADIC_TESTS))
	$(call abi_run,darwin/amd64 nocgo,GOARCH=amd64 CGO_ENABLED=0 go test -v ./...,$(NOCGO_TESTS))
	$(call abi_run,linux/arm64 cgo,$(call docker_test,arm64,1),$(ABI_TESTS) $(VARIADIC_TESTS))
	$(call abi_run,linux/arm64 nocgo,$(call docker_test,arm64,0),$(NOCGO_TESTS))
	$(call abi_run,linux/amd64 cgo,$(call docker_test,amd64,1),$(ABI_TESTS) $(VARIADIC_TESTS))
	$(call abi_run,linux/amd64 nocgo,$(call docker_test,amd64,0),$(NOCGO_TESTS))

# The start-up tests that start no program of their own, since qemu runs one.
ALIGN_SKIP := TestImportAloneCalls|TestBesidePurego|TestCallbackLimit

## align: the linux/amd64 tests without cgo under qemu-user (docker), which faults on a misaligned stack as an x86 processor does and Rosetta does not
align:
	@d=$$(mktemp -d) && trap 'rm -rf "$$d"' EXIT && \
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c -o "$$d/t" . && \
	docker create --platform linux/amd64 --name ccall-align-root debian:trixie-slim >/dev/null && \
	docker export ccall-align-root -o "$$d/root.tar"; docker rm ccall-align-root >/dev/null && \
	docker run --rm --platform linux/arm64 -v "$$d":/w debian:trixie-slim sh -c \
		'apt-get update -qq && apt-get install -y -qq qemu-user >/dev/null && mkdir /r && tar xf /w/root.tar -C /r && qemu-x86_64 -L /r /w/t -test.skip "$(ALIGN_SKIP)"'

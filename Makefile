.PHONY: build run clean help

build:
	mkdir -p build
	go build -o build/gg ./cmd/gg

run: build
	./build/gg help

clean:
	rm -rf build

help:
	@echo "gg - git repo manager"
	@echo ""
	@echo "make build   - build binary to build/gg"
	@echo "make run     - build and show help"
	@echo "make clean   - remove build directory"
	@echo "make help    - show this help"
	@echo ""
	@echo "usage:"
	@echo "  ./build/gg register <path>  - register directory"
	@echo "  ./build/gg list             - list all repos"
	@echo "  ./build/gg find             - open finder UI"

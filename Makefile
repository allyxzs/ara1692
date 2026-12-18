.PHONY: build test demo grafico serve assets check clean
export PATH := $(HOME)/go-toolchain/bin:$(PATH)
build:
	go build -o bin/.ara1692-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1692 demo
grafico:
	./bin/ara1692 grafico assets/grafico.svg
serve:
	./bin/ara1692 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1692 grafico .grafico-check.svg && diff assets/grafico.svg .grafico-check.svg && rm -f .grafico-check.svg
	./bin/ara1692 demo > /dev/null
	./bin/ara1692 analyze exemplo/exemplo.json > /dev/null
clean:
	rm -f bin/.ara1692-bin .grafico-check.svg

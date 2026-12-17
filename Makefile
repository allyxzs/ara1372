.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1372-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1372 demo
grafico:
	./bin/ara1372 grafico assets/grafico.svg
serve:
	./bin/ara1372 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1372 grafico /tmp/ara1372-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1372-grafico-check.svg
	./bin/ara1372 demo > /dev/null
	./bin/ara1372 audit exemplo/registros.json > /dev/null
clean:
	rm -f bin/.ara1372-bin

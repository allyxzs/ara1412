.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1412-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1412 demo
grafico:
	./bin/ara1412 grafico assets/grafico.svg
serve:
	./bin/ara1412 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1412 grafico /tmp/ara1412-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1412-grafico-check.svg
	./bin/ara1412 demo > /dev/null
	./bin/ara1412 explore exemplo/filtros.json > /dev/null
clean:
	rm -f bin/.ara1412-bin

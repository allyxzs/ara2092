.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2092-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2092 demo
grafico:
	./bin/ara2092 grafico assets/grafico.svg
serve:
	./bin/ara2092 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2092 grafico /tmp/ara2092-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2092-grafico-check.svg
	./bin/ara2092 demo > /dev/null
	./bin/ara2092 analyze exemplo/projeto.json > /dev/null
clean:
	rm -f bin/.ara2092-bin

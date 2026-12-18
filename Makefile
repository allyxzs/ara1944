.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1944-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1944 demo
grafico:
	./bin/ara1944 grafico assets/grafico.svg
serve:
	./bin/ara1944 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1944 grafico /tmp/ara1944-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1944-grafico-check.svg
	./bin/ara1944 demo > /dev/null
	./bin/ara1944 atlas exemplo/atlas.json > /dev/null
clean:
	rm -f bin/.ara1944-bin

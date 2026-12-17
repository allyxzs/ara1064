.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1064-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1064 demo
grafico:
	./bin/ara1064 grafico assets/grafico.svg
serve:
	./bin/ara1064 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1064 grafico /tmp/ara1064-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1064-grafico-check.svg
	./bin/ara1064 demo > /dev/null
	./bin/ara1064 simulate exemplo/cenario.json > /dev/null
clean:
	rm -f bin/.ara1064-bin

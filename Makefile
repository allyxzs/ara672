.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara672-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara672 demo

grafico:
	./bin/ara672 grafico assets/grafico.svg

serve:
	./bin/ara672 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara672 grafico /tmp/ara672-grafico-check.svg
	diff assets/grafico.svg /tmp/ara672-grafico-check.svg
	./bin/ara672 demo > /dev/null
	./bin/ara672 montar exemplo/fontes-exemplo.json > /dev/null
	./bin/ara672 --version > /dev/null

clean:
	rm -f bin/.ara672-bin

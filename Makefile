.PHONY: build test demo grafico serve assets check clean

build:
	./bin/ara1038 --version

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1038 demo

grafico:
	./bin/ara1038 grafico assets/grafico.svg

serve:
	./bin/ara1038 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1038 grafico /tmp/ara1038-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1038-grafico-check.svg
	./bin/ara1038 demo > /dev/null
	./bin/ara1038 assess exemplo/exemplo.json > /dev/null

clean:
	rm -f bin/.ara1038-bin

.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara828-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara828 demo

grafico:
	./bin/ara828 grafico assets/grafico.svg

serve:
	./bin/ara828 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara828 grafico /tmp/ara828-grafico-check.svg
	diff assets/grafico.svg /tmp/ara828-grafico-check.svg
	./bin/ara828 demo > /dev/null

clean:
	rm -f bin/.ara828-bin

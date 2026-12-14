.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara460-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara460 demo

grafico:
	./bin/ara460 grafico assets/grafico.svg

serve:
	./bin/ara460 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara460 grafico /tmp/ara460-grafico-check.svg
	diff assets/grafico.svg /tmp/ara460-grafico-check.svg
	./bin/ara460 demo > /dev/null

clean:
	rm -f bin/.ara460-bin

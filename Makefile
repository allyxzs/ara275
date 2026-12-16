.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara275-bin .

test:
	go vet ./...
	go test ./... -count=1 -v

demo:
	./bin/ara275 demo

grafico:
	./bin/ara275 grafico assets/grafico.svg

serve:
	./bin/ara275 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara275 grafico /tmp/grafico-275.svg
	diff assets/grafico.svg /tmp/grafico-275.svg
	./bin/ara275 demo > /dev/null
	./bin/ara275 rede exemplo/profissionais.json > /dev/null

clean:
	rm -f bin/.ara275-bin

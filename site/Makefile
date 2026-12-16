.PHONY: clean-generated generate test run build

clean-generated:
	find . -path ./.git -prune -o -type f \( -name '*_gothic.go' -o -name '*_gothic.js' \) -exec rm -f {} +

generate: clean-generated
	go generate ./...

test: generate
	go test ./...

run: generate
	go run .

build: generate
	go build -o gothic.run .

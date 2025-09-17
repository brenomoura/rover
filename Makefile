build:
	go build -o bin/cli ./cmd/cli

run:
	./rover-cli -f testdata/input.txt

test.all:
	go test -v ./...

docker.build:
	docker buildx build --load -t rover-project .

docker.test:
	docker run -it --rm -v $(PWD)/testdata:/app/testdata rover-project -f testdata/input.txt
APP_NAME=my-linux-shell

run:
	go run main.go

build:
	go build -o $(APP_NAME)
	chmod +x $(APP_NAME)

cleanup:
	-rm $(APP_NAME)
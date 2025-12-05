COMMANDS= $(shell cd cmd && ls)

ifeq ($(V), 1)
	GOTESTFLAGS=-v
endif

%: cmd/%/main.go
	go build -o $@ $<

all: $(COMMANDS)

test:
	go test $(GOTESTFLAGS) ./...

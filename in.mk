build: $(BIN) $(BIN).service

$(BIN): $(GO_FILES)
	go build

run: build
	./$(BIN)

$(BIN).service: in.service Makefile
	sed 's,@PREFIX,$(PREFIX),g; s,@BIN,$(BIN),g' in.service > $(BIN).service

install: build
	mkdir -p $(PREFIX)/lib/systemd/system/
	cp $(BIN) $(PREFIX)/bin/$(BIN)
	mkdir -p $(PREFIX)/lib/systemd/system/
	cp $(BIN).service $(PREFIX)/lib/systemd/system/$(BIN).service

restart:
	systemctl daemon-reload
	systemctl restart $(BIN)

clean:
	go clean

nuke:
	go clean
	rm -f Makefile $(BIN).service

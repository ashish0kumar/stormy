BINARY := foggy
BUILD_DIR := bin
INSTALL_DIR := $(HOME)/.local/bin

RUN_ARGS := $(filter-out run,$(MAKECMDGOALS))

.PHONE: build run install uninstall

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) .

run: build
	./$(BUILD_DIR)/$(BINARY) $(ARGS) $(RUN_ARGS)

install: build
	@install -Dm755 $(BUILD_DIR)/$(BINARY) $(INSTALL_DIR)/$(BINARY)
	@echo "Installed to $(INSTALL_DIR)/$(BINARY)"
	@echo "$$PATH" | tr ':' '\n' | grep -qx "$(INSTALL_DIR)" || \
		echo "Warning: $(INSTALL_DIR) is not in your PATH"

uninstall:
	@rm -f $(INSTALL_DIR)/$(BINARY) || echo "Removed: $(INSTALL_DIR)/$(BINARY)"
	@rm -rf $(HOME)/.config/foggy

%:
	@:
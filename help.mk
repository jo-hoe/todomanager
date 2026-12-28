# Helper file for Makefile to generate documentation for make targets

MAKEFILE_DIR := $(dir $(realpath $(lastword $(MAKEFILE_LIST))))
ABSOLUT_MAKEFILE_PATH := $(MAKEFILE_DIR)Makefile

# Determine the operating system
ifeq ($(OS),Windows_NT)
    DETECT_OS := Windows
else
    DETECT_OS := $(shell uname -s 2>/dev/null || echo Unknown)
endif

.PHONY: help
help:
ifeq ($(DETECT_OS),Windows)
	@grep -E '^[a-zA-Z0-9_-]+:.*##' $(ABSOLUT_MAKEFILE_PATH) | awk -F':.*## ' '{printf "%-25s %s\n", $$1, $$2}'
else
	@grep -E '^[a-zA-Z0-9_-]+:.*##' $(ABSOLUT_MAKEFILE_PATH) | awk -F':.*## ' '{printf "%-25s %s\n", $$1, $$2}'
endif

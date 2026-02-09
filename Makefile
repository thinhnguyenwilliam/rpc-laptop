PROTO_DIR := proto
OUT_DIR := .
GO := go
PROTO_FILES := $(PROTO_DIR)/*.proto
COVER_PROFILE := coverage.out

.PHONY: proto clean test test-service cover cover-html server client

# ------------------------
# Run gRPC server
# ------------------------
server:
	$(GO) run ./cmd/server

# ------------------------
# Run gRPC client
# ------------------------
client:
	$(GO) run ./cmd/client

# -------------------------
# Run all tests (no cache) + coverage
# -------------------------
test:
	$(GO) test ./... -v -count=1 -cover

# -------------------------
# Run service tests only (no cache) + coverage
# -------------------------
test-service:
	$(GO) test ./service -v -count=1 -cover


# -------------------------
# Coverage (all packages)
# -------------------------
cover:
	$(GO) test ./... -count=1 -coverprofile=$(COVER_PROFILE)
	$(GO) tool cover -func=$(COVER_PROFILE)

# -------------------------
# Coverage HTML report
# -------------------------
cover-html:
	$(GO) tool cover -html=$(COVER_PROFILE)


# -------------------------
# Protobuf generation
# -------------------------
proto:
	protoc \
		--proto_path=$(PROTO_DIR) \
		--go_out=$(OUT_DIR) \
		--go-grpc_out=$(OUT_DIR) \
		$(PROTO_FILES)

# -------------------------
# Clean generated files
# -------------------------
clean:
	rm -f $(OUT_DIR)/pb/*.pb.go

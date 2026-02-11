PROTO_DIR := proto
OUT_DIR := .
GO := go
PROTO_FILES := $(PROTO_DIR)/*.proto
COVER_PROFILE := coverage.out
OPENSSL=openssl
DAYS=3650
CERT_DIR := cert

CA_KEY := $(CERT_DIR)/ca-key.pem
CA_CERT := $(CERT_DIR)/ca.pem
SERVER_KEY := $(CERT_DIR)/server-key.pem
SERVER_CSR := $(CERT_DIR)/server-req.pem
SERVER_CERT := $(CERT_DIR)/server-cert.pem
SERVER_EXT  := $(CERT_DIR)/server.ext


.PHONY: proto clean test test-service cover cover-html server client ca show cert-server sign

sign:
	$(OPENSSL) x509 -req \
		-in $(SERVER_CSR) \
		-CA $(CA_CERT) \
		-CAkey $(CA_KEY) \
		-CAcreateserial \
		-out $(SERVER_CERT) \
		-days $(DAYS) \
		-sha256 \
		-extfile $(SERVER_EXT)


# Server certificate signing request (CSR)
cert-server:
	$(OPENSSL) req -newkey rsa:4096 \
		-nodes \
		-keyout $(SERVER_KEY) \
		-out $(SERVER_CSR) \
		-subj "/CN=localhost"

# Show CA cert details
show:
	$(OPENSSL) x509 -in $(CA_CERT) -noout -text

# Root CA
ca:
	$(OPENSSL) req -x509 -newkey rsa:4096 \
		-days $(DAYS) \
		-nodes \
		-keyout $(CA_KEY) \
		-out $(CA_CERT) \
		-subj "/C=VN/ST=HCM/L=HCM/O=Dev CA/OU=IT/CN=Dev Root CA" \
		-addext "basicConstraints=critical,CA:TRUE" \
		-addext "keyUsage=critical,keyCertSign,cRLSign"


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

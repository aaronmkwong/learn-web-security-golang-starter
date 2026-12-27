
# Build stage
FROM golang:1.27.0-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o bearly-secure ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o bearly-attacker-lab ./cmd/attackerlab

# Runtime stage
FROM alpine:3.22

RUN apk add --no-cache ca-certificates

RUN addgroup -S bearly && adduser -S bearly -G bearly

WORKDIR /app

COPY --from=build /app/bearly-secure ./bearly-secure
COPY --from=build /app/bearly-attacker-lab ./bearly-attacker-lab
COPY --from=build /app/attacker-lab/ ./attacker-lab/
COPY --from=build /app/web/ ./web/
COPY --from=build /app/data/uploads/mystery-shack-tax-exemption.pdf ./data/uploads/mystery-shack-tax-exemption.pdf

RUN mkdir -p /app/data && chown -R bearly:bearly /app/data

USER bearly

EXPOSE 3030 4040

CMD ["./bearly-secure"]

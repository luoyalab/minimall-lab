FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
ARG TARGET
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app ./cmd/${TARGET}

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/app /app/app
COPY configs /app/configs
EXPOSE 8080
ENTRYPOINT ["/app/app"]

FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /bin/node ./cmd/node
RUN CGO_ENABLED=0 go build -o /bin/router ./cmd/router

FROM gcr.io/distroless/static-debian12
COPY --from=build /bin/node /bin/node
COPY --from=build /bin/router /bin/router
COPY configs /configs

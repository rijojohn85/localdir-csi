# Stage 1: compile the binary. This image has the full Go toolchain and 
# nothing about it ends up in the final image except for whatever we 
# explicitily COPY out of it below
FROM golang:1.25 AS build
WORKDIR /src 
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/localdir-csi ./cmd/localdir-csi

# Stage 2: the image that actually ships.
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/localdir-csi /localdir-csi
ENTRYPOINT ["/localdir-csi"]

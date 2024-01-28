FROM golang:1.21 as base

FROM base as dev
WORKDIR /src/
COPY . .
RUN curl -sSfL https://raw.githubusercontent.com/cosmtrek/air/master/install.sh | sh -s -- -b $(go env GOPATH)/bin
# Copy the Go application source code into the container

# Build the Go application
RUN go build -o bin/cmd/restaurants cmd/restaurants/main.go

ENV GOOGLE_APPLICATION_CREDENTIALS=/src/google_service_account.json
# Expose on Port 9003
EXPOSE 9003
CMD ["air","./bin/cmd/restaurants"]
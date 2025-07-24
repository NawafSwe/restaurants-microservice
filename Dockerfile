FROM golang:1.25rc2 as base

FROM base as dev
WORKDIR /src/
# Copy source code into working dir
COPY . .

# Install air for hot reloading
RUN curl -sSfL https://raw.githubusercontent.com/cosmtrek/air/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

# Build the Go application
RUN go build -o bin/cmd/restaurants cmd/restaurants/main.go

# Set Google cloud credentials
ENV GOOGLE_APPLICATION_CREDENTIALS=/src/google_service_account.json

# Expose on Port 9003
EXPOSE 9003

# Run CMD
CMD ["air","./bin/cmd/restaurants"]